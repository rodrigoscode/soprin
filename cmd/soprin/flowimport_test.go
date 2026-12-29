package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"soprin/internal/adapters/store"
	"soprin/internal/adapters/wisprflow"
	"soprin/internal/core/events"
)

type fakeFlowResults struct {
	res   wisprflow.Results
	err   error
	title string
	since time.Time
}

func (f *fakeFlowResults) Results(_ context.Context, title string, since time.Time) (wisprflow.Results, error) {
	f.title, f.since = title, since
	return f.res, f.err
}

func flowMeeting(t *testing.T) (string, string, time.Time) {
	t.Helper()
	base := t.TempDir()
	at := time.Date(2026, 12, 28, 17, 0, 0, 0, time.UTC)
	st, err := store.Create(base, "Daily", at, filepath.Join(t.TempDir(), "status.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range []events.Event{
		events.MeetingStart(at, "Daily", st.Dir),
		events.NewUtterance(at, time.Second, events.Others, 0, time.Second, "ao vivo", "", 0),
		events.MeetingStop(at.Add(time.Minute), time.Minute, "Daily", st.Dir),
	} {
		if err := st.Emit(e); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}
	return base, st.Dir, at
}

func TestNotasETranscricaoVemDoFlow(t *testing.T) {
	base, dir, at := flowMeeting(t)
	src := &fakeFlowResults{res: wisprflow.Results{Summary: "## Resumo\n- Ana manda o plano", Lines: []wisprflow.Line{
		{Voice: 3, Name: "Ana Lima", Start: time.Second, Text: "Oi"},
		{Voice: 1, Me: true, Start: 2 * time.Second, Text: "Olá"},
		{Voice: 4, Start: 3 * time.Second, Text: "E aí"},
	}}}
	text, err := importFlow(context.Background(), src, dir)
	if err != nil {
		t.Fatal(err)
	}
	if src.title != "Daily" || !src.since.Equal(at) || !strings.HasPrefix(text, "## Resumo") {
		t.Fatalf("pediu %q desde %s, notas %q", src.title, src.since, text)
	}
	d, err := newHost(base).Meeting(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !d.Refined || d.Notes != "## Resumo\n- Ana manda o plano" {
		t.Fatalf("detalhe %+v", d)
	}
	var got []string
	for _, e := range d.Events {
		if u := e.Utterance; u != nil {
			got = append(got, u.Person+":"+u.Label+":"+u.Text)
		}
	}
	if g := strings.Join(got, "|"); g != "f3:Ana Lima:Oi|:Você:Olá|f4:Pessoa 4:E aí" {
		t.Fatalf("falas %s: a revisada do Flow substitui a ao vivo", g)
	}
	if last := d.Events[len(d.Events)-1]; last.Type != events.TypeMeetingStop {
		t.Fatalf("o fim da reunião sumiu: %s", last.Type)
	}
}

func TestSemResumoDoFlowNaoMexeNaReuniao(t *testing.T) {
	_, dir, _ := flowMeeting(t)
	if _, err := importFlow(context.Background(), &fakeFlowResults{err: wisprflow.ErrNoSummary}, dir); !errors.Is(err, wisprflow.ErrNoSummary) {
		t.Fatal(err)
	}
	for _, f := range []string{notesFile, refinedFile} {
		if _, err := os.Stat(filepath.Join(dir, f)); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s não devia existir: o agente escreve as notas quando o Flow não faz", f)
		}
	}
}
