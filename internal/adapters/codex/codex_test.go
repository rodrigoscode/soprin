package codex

import (
	"context"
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
	bin, err := filepath.Abs("testdata/fake-codex")
	if err != nil {
		t.Fatal(err)
	}
	c := New("")
	c.Bin = bin
	return c, dir
}

func TestAskReadsLastMessageNotLogs(t *testing.T) {
	c, dir := fake(t)
	got, err := c.Ask(context.Background(), agent.Prompt{System: "SYS", User: "USER"})
	if err != nil || got != "resposta do codex" {
		t.Fatalf("got %q err=%v", got, err)
	}
	stdin, _ := os.ReadFile(filepath.Join(dir, "stdin"))
	if string(stdin) != "SYS\n\nUSER" {
		t.Fatalf("stdin=%q", stdin)
	}
	args, _ := os.ReadFile(filepath.Join(dir, "args"))
	if !strings.Contains(string(args), "read-only") || !strings.Contains(string(args), "--ephemeral") {
		t.Fatalf("codex tem que rodar sem escrever nada: %s", args)
	}
}

func TestAskErrorShowsLogs(t *testing.T) {
	c, dir := fake(t)
	_ = os.WriteFile(filepath.Join(dir, "fail"), nil, 0o644)
	if _, err := c.Ask(context.Background(), agent.Prompt{}); err == nil || !strings.Contains(err.Error(), "unauthorized") {
		t.Fatalf("err=%v", err)
	}
}

func TestStatus(t *testing.T) {
	c, dir := fake(t)
	st, err := c.Status(context.Background())
	if err != nil || st.LoggedIn {
		t.Fatalf("deslogado: st=%+v err=%v", st, err)
	}
	_ = os.WriteFile(filepath.Join(dir, "logged"), nil, 0o644)
	st, err = c.Status(context.Background())
	if err != nil || !st.LoggedIn || st.Detail != "Logged in using ChatGPT" {
		t.Fatalf("logado: st=%+v err=%v", st, err)
	}
}
