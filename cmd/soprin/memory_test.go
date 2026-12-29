package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"soprin/internal/adapters/store"
	"soprin/internal/core/agent"
	"soprin/internal/core/events"
)

type stubAgent struct{ got agent.Prompt }

func (s *stubAgent) Name() string { return "stub" }
func (s *stubAgent) Ask(_ context.Context, p agent.Prompt) (string, error) {
	s.got = p
	return "  ## Resumo\nDeploy feito  ", nil
}

func meetingAt(t *testing.T, base, title string, at time.Time, lines ...string) string {
	t.Helper()
	st, err := store.Create(base, title, at, filepath.Join(t.TempDir(), "status.json"))
	if err != nil {
		t.Fatal(err)
	}
	start := events.MeetingStart(at, title, st.Dir)
	start.Meeting.Mode = "reuniao"
	if err := st.Emit(start); err != nil {
		t.Fatal(err)
	}
	for _, l := range lines {
		if err := st.Emit(events.NewUtterance(at, time.Second, events.Others, 0, time.Second, l, "c.wav", 0)); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}
	return st.Dir
}

func TestWriteNotesSavesThemWithTheMeeting(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	base := t.TempDir()
	dir := meetingAt(t, base, "Daily", time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC), "fiz o deploy")
	if err := saveContext(dir, "Time de pagamentos"); err != nil {
		t.Fatal(err)
	}
	ag := &stubAgent{}
	text, err := writeNotes(context.Background(), notesJob{dir: dir, template: "daily", ag: ag})
	if err != nil || text != "## Resumo\nDeploy feito" {
		t.Fatalf("got %q err=%v", text, err)
	}
	if readText(dir, notesFile) != text {
		t.Error("as notas não ficaram em notas.md")
	}
	if !strings.Contains(ag.got.User, "## Bloqueios") || !strings.Contains(ag.got.System, "Time de pagamentos") {
		t.Errorf("faltou o modelo daily ou o contexto:\n%s\n%s", ag.got.System, ag.got.User)
	}
}

func TestYourTemplatesAddToAndReplaceTheBuiltInOnes(t *testing.T) {
	cfg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", cfg)
	dir := filepath.Join(cfg, "soprin", "modelos")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{"retro.md": "## O que foi bem", "daily.md": "## Só bloqueios", "vazio.md": "  "} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got := map[string]string{}
	for _, tpl := range loadTemplates() {
		got[tpl.Name] = tpl.Body
	}
	if got["retro"] != "## O que foi bem" || got["daily"] != "## Só bloqueios" || got["geral"] == "" {
		t.Errorf("modelos: %v", got)
	}
	if _, ok := got["vazio"]; ok {
		t.Error("um arquivo vazio não é modelo")
	}
}

func TestTheLastMeetingOnTheSameTopicIsRemembered(t *testing.T) {
	base := t.TempDir()
	day := func(d int) time.Time { return time.Date(2026, 12, d, 9, 0, 0, 0, time.UTC) }
	old := meetingAt(t, base, "Revisão da sprint 40", day(6), "a")
	last := meetingAt(t, base, "Revisão da Sprint 41", day(13), "b")
	meetingAt(t, base, "Revisão da sprint 41", day(14))
	other := meetingAt(t, base, "Planejamento", day(15), "c")
	for dir, notes := range map[string]string{old: "velha", last: "combinamos migrar", other: "outra"} {
		if err := os.WriteFile(filepath.Join(dir, notesFile), []byte(notes), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	p := previousMeeting(base, "Revisão da sprint 42", "")
	if p.notes != "combinamos migrar" || !strings.HasPrefix(p.label, "Revisão da Sprint 41 · ") {
		t.Fatalf("queria a mais recente do mesmo tema com notas: %+v", p)
	}
	if p := previousMeeting(base, "42", ""); p.notes != "" {
		t.Errorf("título só com número não é tema: %+v", p)
	}
}

func TestMCPToolsReadTheMeetings(t *testing.T) {
	base := t.TempDir()
	dir := meetingAt(t, base, "Daily", time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC), "o Deploy do PIX saiu")
	s := mcpServer(base)
	tool := func(name string) func(map[string]any) (string, error) {
		for _, tl := range s.Tools {
			if tl.Name == name {
				return func(a map[string]any) (string, error) { return tl.Call(context.Background(), a) }
			}
		}
		t.Fatalf("sem ferramenta %s", name)
		return nil
	}
	if out, err := tool("listar_reunioes")(map[string]any{}); err != nil || !strings.Contains(out, dir) {
		t.Errorf("listar: %q %v", out, err)
	}
	if out, err := tool("buscar")(map[string]any{"texto": "deploy do pix"}); err != nil || !strings.Contains(out, "Daily (20/12/2026, transcript.md)") {
		t.Errorf("buscar: %q %v", out, err)
	}
	if out, err := tool("ler_reuniao")(map[string]any{"pasta": filepath.Base(dir)}); err != nil || !strings.Contains(out, "PIX") {
		t.Errorf("ler: %q %v", out, err)
	}
	if _, err := tool("ler_reuniao")(map[string]any{"pasta": "/etc"}); err == nil {
		t.Error("ler_reuniao não pode ler fora da pasta de reuniões")
	}
}
