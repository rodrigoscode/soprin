package grok

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"soprinho/internal/core/agent"
)

func fake(t *testing.T) (*Client, string) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("FAKE_DIR", dir)
	t.Setenv("XAI_API_KEY", "")
	bin, err := filepath.Abs("testdata/fake-grok")
	if err != nil {
		t.Fatal(err)
	}
	c := New("grok-4")
	c.Bin = bin
	c.Home = filepath.Join(dir, "home")
	return c, dir
}

func TestAskReplacesTheSystemPromptAndTurnsToolsOff(t *testing.T) {
	c, dir := fake(t)
	got, err := c.Ask(context.Background(), agent.Prompt{System: "seja breve", User: "Pergunta: qual?"})
	if err != nil || got != "- cite o **rollback**" {
		t.Fatalf("got %q err=%v", got, err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "args"))
	joined := strings.Join(strings.Split(strings.TrimSpace(string(b)), "\n"), "|")
	for _, want := range []string{"-p|Pergunta: qual?", "--system-prompt-override|seja breve", "--output-format|plain", "--disable-web-search", "--max-turns|1", "--model|grok-4"} {
		if !strings.Contains(joined, want) {
			t.Errorf("faltou %q em %q", want, joined)
		}
	}
}

func TestAskErrorCarriesStderr(t *testing.T) {
	c, dir := fake(t)
	_ = os.WriteFile(filepath.Join(dir, "fail"), nil, 0o644)
	if _, err := c.Ask(context.Background(), agent.Prompt{User: "x"}); err == nil || !strings.Contains(err.Error(), "grok login") {
		t.Fatalf("err=%v", err)
	}
}

func TestStatusReadsTheSavedSignIn(t *testing.T) {
	c, _ := fake(t)
	if st, err := c.Status(context.Background()); err != nil || st.LoggedIn {
		t.Fatalf("sem auth.json: st=%+v err=%v", st, err)
	}
	_ = os.MkdirAll(c.Home, 0o755)
	_ = os.WriteFile(filepath.Join(c.Home, "auth.json"), []byte(`{"xai":{"key":"tok","refresh_token":"r","email":"ana@exemplo.com"}}`), 0o600)
	st, err := c.Status(context.Background())
	if err != nil || !st.LoggedIn || st.Detail != "ana@exemplo.com" {
		t.Fatalf("st=%+v err=%v", st, err)
	}
	t.Setenv("XAI_API_KEY", "xai-1")
	_ = os.Remove(filepath.Join(c.Home, "auth.json"))
	if st, _ := c.Status(context.Background()); !st.LoggedIn {
		t.Fatal("XAI_API_KEY também vale como login")
	}
}

func TestLogoutAndMissingCLI(t *testing.T) {
	c, dir := fake(t)
	if err := c.Logout(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "logged_out")); err != nil {
		t.Fatal("não chamou grok logout")
	}
	c.Bin = "grok-que-nao-existe"
	if _, err := c.Status(context.Background()); !errors.Is(err, agent.ErrNotInstalled) {
		t.Fatalf("err=%v, quero ErrNotInstalled", err)
	}
}
