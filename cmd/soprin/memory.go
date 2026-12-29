package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"soprin/internal/adapters/store"
	"soprin/internal/clock"
	"soprin/internal/core/agent"
	"soprin/internal/core/api"
	"soprin/internal/core/assist"
	"soprin/internal/core/events"
)

const (
	notesFile   = "notas.md"
	contextFile = "contexto.md"
)

func configDir() string {
	if d := os.Getenv("XDG_CONFIG_HOME"); d != "" {
		return filepath.Join(d, "soprin")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "soprin")
}

func templatesDir() string { return filepath.Join(configDir(), "modelos") }

func loadTemplates() []assist.Template {
	all := assist.BuiltinTemplates()
	files, _ := filepath.Glob(filepath.Join(templatesDir(), "*.md"))
	sort.Strings(files)
	for _, f := range files {
		body, err := os.ReadFile(f)
		if err != nil || strings.TrimSpace(string(body)) == "" {
			continue
		}
		name := strings.TrimSuffix(filepath.Base(f), ".md")
		t := assist.Template{Name: name, Label: name, Body: string(body)}
		replaced := false
		for i := range all {
			if all[i].Name == name {
				all[i], replaced = t, true
			}
		}
		if !replaced {
			all = append(all, t)
		}
	}
	return all
}

func templateInfos() []api.TemplateInfo {
	var out []api.TemplateInfo
	for _, t := range loadTemplates() {
		out = append(out, api.TemplateInfo{Name: t.Name, Label: t.Label})
	}
	return out
}

func readText(dir, name string) string {
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func linesOf(evs []events.Event) []assist.Line {
	var out []assist.Line
	for _, e := range evs {
		if u := e.Utterance; u != nil {
			l := assist.Line{Speaker: u.Speaker, Person: u.Person, Text: u.Text}
			if u.Person != "" {
				l.Label = u.Label
			}
			out = append(out, l)
		}
	}
	return out
}

type notesJob struct {
	dir, template, profile string
	ag                     agent.Agent
}

func writeNotes(ctx context.Context, j notesJob) (string, error) {
	evs, err := store.ReadEvents(j.dir)
	if err != nil {
		return "", err
	}
	if len(evs) == 0 || evs[0].Meeting == nil {
		return "", fmt.Errorf("%s não é uma reunião", j.dir)
	}
	start := evs[0].Meeting
	mode := assist.Meeting
	if m, err := assist.ParseMode(start.Mode); err == nil {
		mode = m
	}
	name := j.template
	if name == "" {
		name = assist.DefaultTemplateFor(mode)
	}
	t, err := assist.FindTemplate(loadTemplates(), name)
	if err != nil {
		return "", err
	}
	about := assist.About{User: j.profile, Meeting: readText(j.dir, contextFile)}
	text, err := assist.WriteNotes(ctx, j.ag, mode, t, about, start.Title, applyNames(j.dir, linesOf(evs)))
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(j.dir, notesFile), []byte(text+"\n"), 0o600); err != nil {
		return "", err
	}
	return text, nil
}

var digitsAndPunct = regexp.MustCompile(`[^\p{L}]+`)

// WHY: "sprint 41" and "sprint 42" are the same recurring meeting, so numbers and punctuation do not count.
func topicKey(title string) string {
	return strings.TrimSpace(digitsAndPunct.ReplaceAllString(strings.ToLower(title), " "))
}

type previous struct {
	label, notes string
}

func previousMeeting(base, title, exclude string) previous {
	key := topicKey(title)
	if key == "" {
		return previous{}
	}
	ms, err := store.List(base)
	if err != nil {
		return previous{}
	}
	for _, m := range ms {
		if m.Dir == exclude || topicKey(m.Title) != key {
			continue
		}
		if notes := readText(m.Dir, notesFile); notes != "" {
			return previous{label: m.Title + " · " + m.Start.Local().Format("02/01"), notes: notes}
		}
	}
	return previous{}
}

const recordBudget = 8_000

func historyRecords(base string) ([]assist.Record, error) {
	ms, err := store.List(base)
	if err != nil {
		return nil, err
	}
	var out []assist.Record
	for _, m := range ms {
		text := readText(m.Dir, notesFile)
		if text == "" {
			text = readText(m.Dir, "transcript.md")
		}
		if text == "" {
			continue
		}
		if note := namesNote(m.Dir); note != "" {
			text = note + "\n" + text
		}
		if len(text) > recordBudget {
			text = text[:recordBudget] + "\n[…]"
		}
		out = append(out, assist.Record{Title: m.Title, When: m.Start.Local().Format("02/01/2006 15:04"), Text: text})
	}
	return out, nil
}

func askHistory(ctx context.Context, clk clock.Clock, base string, ag agent.Agent, question string) (events.Answer, error) {
	recs, err := historyRecords(base)
	if err != nil {
		return events.Answer{}, err
	}
	if len(recs) == 0 {
		return events.Answer{}, errors.New("nenhuma reunião gravada ainda")
	}
	t0 := clk.Now()
	raw, err := ag.Ask(ctx, assist.HistoryPrompt(question, recs))
	if err != nil {
		return events.Answer{}, err
	}
	text := strings.TrimSpace(raw)
	if text == "" {
		return events.Answer{}, assist.ErrEmptyAnswer
	}
	return events.Answer{Question: question, Text: text, Agent: ag.Name(), LatencyMS: clk.Now().Sub(t0).Milliseconds()}, nil
}
