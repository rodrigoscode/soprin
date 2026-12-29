package store

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"soprin/internal/core/events"
)

func TestSocketOnlyEventsNeverReachTheFile(t *testing.T) {
	base := t.TempDir()
	at := time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)
	s, err := Create(base, "Daily", at, filepath.Join(base, "run", "status.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range []events.Event{
		events.AudioLevel(at, 0, events.Me, 900),
		events.PartialUtterance(at, 0, events.Me, 0, time.Second, "olá"),
		events.NotesStart(at, "Daily", s.Dir, "geral"),
		events.NotesReady(at, "Daily", s.Dir, "geral", "## Resumo"),
		events.NotesError(at, "Daily", s.Dir, errors.New("x")),
		events.Mini(at),
	} {
		if err := s.Emit(e); err == nil || !strings.Contains(err.Error(), "hub.Publish") {
			t.Errorf("%s: o store devia recusar e dizer o que fazer, veio %v", e.Type, err)
		}
	}
	if err := s.Emit(events.SummaryUpdated(at, time.Minute, "- ok", 20)); err != nil {
		t.Fatalf("o resumo faz parte da reunião e vai para o arquivo: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(s.Dir, "events.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(string(b), "\n"); got != 1 || !strings.Contains(string(b), "summary.updated") {
		t.Errorf("events.jsonl devia ter só o resumo:\n%s", b)
	}
}
