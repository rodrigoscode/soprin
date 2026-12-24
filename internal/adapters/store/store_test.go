package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"soprinho/internal/core/events"
)

func TestDirName(t *testing.T) {
	now := time.Date(2026, 12, 23, 14, 5, 0, 0, time.UTC)
	cases := map[string]string{
		"":                "2026-12-23_1405",
		"Daily do Time!":  "2026-12-23_1405_daily-do-time",
		"Reunião c/ João": "2026-12-23_1405_reunião-c-joão",
	}
	for in, want := range cases {
		if got := DirName(now, in); got != want {
			t.Errorf("DirName(%q) = %q, quero %q", in, got, want)
		}
	}
}

func TestListAndReadEvents(t *testing.T) {
	base := t.TempDir()
	older := time.Date(2026, 12, 23, 9, 0, 0, 0, time.UTC)
	newer := older.Add(24 * time.Hour)
	for _, m := range []struct {
		at    time.Time
		title string
		lines int
	}{{older, "Daily", 2}, {newer, "Entrevista", 1}} {
		s, err := Create(base, m.title, m.at, filepath.Join(base, "run", "status.json"))
		if err != nil {
			t.Fatal(err)
		}
		_ = s.Emit(events.MeetingStart(m.at, m.title, s.Dir))
		for i := range m.lines {
			_ = s.Emit(events.NewUtterance(m.at, time.Duration(i+1)*time.Second, events.Me, 0, time.Second, "oi", "c.wav", 0))
		}
		_ = s.Emit(events.MeetingStop(m.at, 42*time.Second, m.title, s.Dir))
		_ = s.Close()
	}
	if err := os.MkdirAll(filepath.Join(base, "lixo"), 0o755); err != nil {
		t.Fatal(err)
	}

	ms, err := List(base)
	if err != nil || len(ms) != 2 {
		t.Fatalf("ms=%+v err=%v", ms, err)
	}
	if ms[0].Title != "Entrevista" || ms[1].Title != "Daily" || ms[1].Lines != 2 || ms[1].Duration != 42 {
		t.Fatalf("ordem ou contagem errada: %+v", ms)
	}
	evs, err := ReadEvents(ms[1].Dir)
	if err != nil || len(evs) != 4 {
		t.Fatalf("evs=%d err=%v", len(evs), err)
	}
	if none, err := List(filepath.Join(base, "nao-existe")); err != nil || none != nil {
		t.Fatal("pasta inexistente é histórico vazio, não erro")
	}
	if !Inside(base, ms[0].Dir) || Inside(base, base) || Inside(base, filepath.Join(base, "..", "etc")) || Inside(base, "/etc") {
		t.Fatal("Inside tem que aceitar só pastas dentro da base")
	}
}

func TestEmitWritesJSONLAndMarkdown(t *testing.T) {
	base := t.TempDir()
	now := time.Date(2026, 12, 23, 14, 5, 0, 0, time.UTC)
	s, err := Create(base, "Teste", now, filepath.Join(base, "run", "status.json"))
	if err != nil {
		t.Fatal(err)
	}
	e := events.NewUtterance(now, 65*time.Second, events.Others, 61*time.Second, 64*time.Second, "olá", "outros-0001.wav", 800*time.Millisecond)
	if err := s.Emit(e); err != nil {
		t.Fatal(err)
	}
	if err := s.WriteStatus(events.Status{Recording: true, Lines: 1}); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}

	raw, _ := os.ReadFile(filepath.Join(s.Dir, "events.jsonl"))
	var back events.Event
	if err := json.Unmarshal([]byte(strings.TrimSpace(string(raw))), &back); err != nil {
		t.Fatal(err)
	}
	if back.Utterance == nil || back.Utterance.Text != "olá" || back.V != events.SchemaVersion {
		t.Fatalf("evento voltou errado: %s", raw)
	}
	md, _ := os.ReadFile(filepath.Join(s.Dir, "transcript.md"))
	if !strings.Contains(string(md), "**[00:01:01] Outros:** olá") {
		t.Fatalf("markdown sem a fala:\n%s", md)
	}
}
