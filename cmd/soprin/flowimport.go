package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"soprin/internal/adapters/store"
	"soprin/internal/adapters/wisprflow"
	"soprin/internal/clock"
	"soprin/internal/core/events"
)

const (
	refinedFile   = "transcricao-flow.jsonl"
	flowTemplate  = "flow"
	importTimeout = 20 * time.Minute
)

type flowResults interface {
	Results(ctx context.Context, title string, since time.Time) (wisprflow.Results, error)
}

func meetingStart(dir string) (events.Event, error) {
	evs, err := store.ReadEvents(dir)
	if err != nil {
		return events.Event{}, err
	}
	if len(evs) == 0 || evs[0].Meeting == nil {
		return events.Event{}, fmt.Errorf("%s não é uma reunião", dir)
	}
	return evs[0], nil
}

// WHY: people keep Flow's voice numbers, the same ones its summary uses ("Pessoa 3" in both).
func refinedEvents(at time.Time, lines []wisprflow.Line) []events.Event {
	out := make([]events.Event, 0, len(lines))
	for _, l := range lines {
		sp := events.Others
		if l.Me {
			sp = events.Me
		}
		e := events.NewUtterance(at.Add(l.Start), l.Start, sp, l.Start, l.Start, l.Text, "", 0)
		if !l.Me {
			n := strconv.Itoa(l.Voice)
			e.Utterance.Person = "f" + n
			e.Utterance.Label = "Pessoa " + n
		}
		if l.Name != "" {
			e.Utterance.Label = l.Name
		}
		out = append(out, e)
	}
	return out
}

// WHY: Flow already summarizes and refines the transcript in its cloud; Soprin keeps them beside its own files
// instead of writing notes of its own.
func importFlow(ctx context.Context, src flowResults, dir string) (string, error) {
	start, err := meetingStart(dir)
	if err != nil {
		return "", err
	}
	res, err := src.Results(ctx, start.Meeting.Title, start.At)
	if err != nil {
		return "", err
	}
	if len(res.Lines) > 0 {
		var b strings.Builder
		for _, e := range refinedEvents(start.At, res.Lines) {
			line, err := json.Marshal(e)
			if err != nil {
				return "", err
			}
			b.Write(line)
			b.WriteByte('\n')
		}
		if err := os.WriteFile(filepath.Join(dir, refinedFile), []byte(b.String()), 0o600); err != nil {
			return "", err
		}
	}
	if res.Summary != "" {
		if err := os.WriteFile(filepath.Join(dir, notesFile), []byte(res.Summary+"\n"), 0o600); err != nil {
			return "", err
		}
	}
	return res.Summary, nil
}

func readRefined(dir string) []events.Event {
	b, err := os.ReadFile(filepath.Join(dir, refinedFile))
	if err != nil {
		return nil
	}
	var out []events.Event
	for _, line := range strings.Split(string(b), "\n") {
		var e events.Event
		if json.Unmarshal([]byte(line), &e) == nil && e.Utterance != nil {
			out = append(out, e)
		}
	}
	return out
}

func withRefined(evs, refined []events.Event) []events.Event {
	out := make([]events.Event, 0, len(evs)+len(refined))
	placed := false
	for _, e := range evs {
		if e.Type == events.TypeUtterance {
			if !placed {
				out, placed = append(out, refined...), true
			}
			continue
		}
		out = append(out, e)
	}
	if !placed {
		out = append(out, refined...)
	}
	return out
}

func flowCmd(args []string) error {
	if len(args) == 0 || args[0] != "importar" {
		return errors.New("uso: soprin flow importar [PASTA]")
	}
	base, err := baseDir()
	if err != nil {
		return err
	}
	dir := ""
	if len(args) > 1 {
		dir = args[1]
	}
	if dir == "" {
		ms, err := newHost(base).Meetings()
		if err != nil {
			return err
		}
		if len(ms) == 0 {
			return errors.New("nenhuma reunião gravada ainda")
		}
		dir = ms[0].Dir
	}
	ctx, cancel := context.WithTimeout(context.Background(), importTimeout)
	defer cancel()
	fmt.Fprintln(os.Stderr, "esperando o resumo do Wispr Flow…")
	text, err := importFlow(ctx, wisprflow.New(clock.Real{}), dir)
	if err != nil {
		return err
	}
	fmt.Println(text)
	return nil
}
