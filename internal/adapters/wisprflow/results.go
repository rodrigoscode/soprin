package wisprflow

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var ErrNoSummary = errors.New("o Wispr Flow não fez resumo desta reunião")

type Line struct {
	Voice int
	Name  string
	Me    bool
	Start time.Duration
	Text  string
}

type Results struct {
	Summary string
	Lines   []Line
}

type row struct {
	ID           string `json:"id"`
	RefineStatus string `json:"refineStatus"`
	SummaryReady int    `json:"summaryReady"`
	Summary      string `json:"summary"`
	Assignments  string `json:"speakerAssignments"`
}

func dataDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "Wispr Flow")
}

func sqliteQuery(db string) func(ctx context.Context, sql string) ([]byte, error) {
	return func(ctx context.Context, sql string) ([]byte, error) {
		out, err := exec.CommandContext(ctx, "sqlite3", "-readonly", "-json", db, sql).Output()
		if errors.Is(err, exec.ErrNotFound) {
			return nil, errors.New("para ler o resumo do Wispr Flow, instale o sqlite3")
		}
		return out, err
	}
}

func sqlString(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }

func (f *Flow) meeting(ctx context.Context, title string, since time.Time) (row, bool, error) {
	sql := "select id, coalesce(refineStatus,'') as refineStatus, coalesce(summaryReady,0) as summaryReady, coalesce(summary,'') as summary, coalesce(speakerAssignments,'') as speakerAssignments" +
		" from Meetings where title = " + sqlString(title) + " and createdAt >= " + sqlString(since.UTC().Add(-time.Minute).Format("2006-01-02 15:04:05")) +
		" order by createdAt desc limit 1"
	out, err := f.query(ctx, sql)
	if err != nil {
		return row{}, false, fmt.Errorf("lendo as reuniões do Wispr Flow: %w", err)
	}
	var rows []row
	if len(strings.TrimSpace(string(out))) > 0 {
		if err := json.Unmarshal(out, &rows); err != nil {
			return row{}, false, err
		}
	}
	if len(rows) == 0 {
		return row{}, false, nil
	}
	return rows[0], true, nil
}

// WHY: Flow refines the transcript and writes the summary in its cloud after the stop, which takes a few minutes; a
// meeting too short to summarize never starts that step, so Started bounds how long to wait for it to begin.
func (f *Flow) Results(ctx context.Context, title string, since time.Time) (Results, error) {
	begun := f.clk.Now()
	for {
		r, found, err := f.meeting(ctx, title, since)
		if err != nil {
			return Results{}, err
		}
		switch {
		case found && r.SummaryReady == 1 && r.Summary != "" && r.RefineStatus != "" && r.RefineStatus != "running":
			return f.build(r)
		case found && (r.RefineStatus == "failed" || r.RefineStatus == "abandoned"):
			if r.Summary != "" {
				return f.build(r)
			}
			return Results{}, ErrNoSummary
		case (!found || r.RefineStatus == "") && f.clk.Now().Sub(begun) > f.Started:
			return Results{}, ErrNoSummary
		case f.clk.Now().Sub(begun) > f.Wait:
			return Results{}, fmt.Errorf("%w: passou de %s esperando", ErrNoSummary, f.Wait)
		}
		if err := f.clk.Sleep(ctx, f.Every); err != nil {
			return Results{}, err
		}
	}
}

type assignment struct {
	User, Dom, Mic, LLM *struct {
		Name string `json:"name"`
	}
}

func voices(raw string) (names map[int]string, me map[int]bool) {
	names, me = map[int]string{}, map[int]bool{}
	var as map[string]assignment
	if json.Unmarshal([]byte(raw), &as) != nil {
		return
	}
	for k, a := range as {
		n, err := strconv.Atoi(k)
		if err != nil {
			continue
		}
		me[n] = a.Mic != nil
		for _, who := range []*struct {
			Name string `json:"name"`
		}{a.User, a.Dom, a.Mic, a.LLM} {
			if who != nil && who.Name != "" {
				names[n] = who.Name
				break
			}
		}
	}
	return
}

var mention = regexp.MustCompile(`<@([a-z]+)(\d*)(?::([^>]*))?>`)

func resolveMentions(text string, names map[int]string) string {
	return mention.ReplaceAllStringFunc(text, func(m string) string {
		p := mention.FindStringSubmatch(m)
		if p[1] == "speaker" {
			n, _ := strconv.Atoi(p[3])
			if name := names[n]; name != "" {
				return name
			}
			return "Pessoa " + p[3]
		}
		for _, part := range strings.Split(p[3], ";") {
			if v, ok := strings.CutPrefix(part, "n="); ok {
				if name, err := url.QueryUnescape(v); err == nil {
					return name
				}
			}
		}
		return ""
	})
}

func clockOffset(s string) time.Duration {
	var d time.Duration
	for _, part := range strings.Split(s, ":") {
		n, _ := strconv.Atoi(part)
		d = d*60 + time.Duration(n)*time.Second
	}
	return d
}

func (f *Flow) build(r row) (Results, error) {
	names, me := voices(r.Assignments)
	res := Results{Summary: strings.TrimSpace(resolveMentions(r.Summary, names))}
	file, err := os.Open(filepath.Join(f.data, "meetings", r.ID, "refined.ndjson"))
	if errors.Is(err, os.ErrNotExist) {
		return res, nil
	}
	if err != nil {
		return res, err
	}
	defer func() { _ = file.Close() }()
	sc := bufio.NewScanner(file)
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for sc.Scan() {
		var l struct {
			Timestamp string `json:"timestamp"`
			Text      string `json:"text"`
			Speaker   struct {
				ID int `json:"id"`
			} `json:"speaker"`
		}
		if json.Unmarshal(sc.Bytes(), &l) != nil || strings.TrimSpace(l.Text) == "" {
			continue
		}
		res.Lines = append(res.Lines, Line{Voice: l.Speaker.ID, Name: names[l.Speaker.ID], Me: me[l.Speaker.ID],
			Start: clockOffset(l.Timestamp), Text: strings.TrimSpace(l.Text)})
	}
	return res, sc.Err()
}
