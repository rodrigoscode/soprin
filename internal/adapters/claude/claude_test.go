package claude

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
	bin, err := filepath.Abs("testdata/fake-claude")
	if err != nil {
		t.Fatal(err)
	}
	c := New("haiku")
	c.Bin = bin
	return c, dir
}

func read(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestAskSendsSystemAsFlagAndUserOnStdin(t *testing.T) {
	c, dir := fake(t)
	got, err := c.Ask(context.Background(), agent.Prompt{System: "seja breve", User: "Pergunta: qual?"})
	if err != nil || got != "- use **id único**" {
		t.Fatalf("got %q err=%v", got, err)
	}
	args := strings.Split(strings.TrimSpace(read(t, filepath.Join(dir, "args"))), "\n")
	joined := strings.Join(args, "|")
	for _, want := range []string{"--system-prompt|seja breve", "--tools||", "--model|haiku", "--no-session-persistence"} {
		if !strings.Contains(joined, want) {
			t.Errorf("faltou %q em %q", want, joined)
		}
	}
	if read(t, filepath.Join(dir, "stdin")) != "Pergunta: qual?" {
		t.Error("o pedido tem que ir pelo stdin (não aparece em ps)")
	}
}

func TestAskErrorCarriesStderr(t *testing.T) {
	c, dir := fake(t)
	_ = os.WriteFile(filepath.Join(dir, "fail"), nil, 0o644)
	_, err := c.Ask(context.Background(), agent.Prompt{User: "x"})
	if err == nil || !strings.Contains(err.Error(), "Not logged in") {
		t.Fatalf("err=%v", err)
	}
}

func TestStatus(t *testing.T) {
	c, dir := fake(t)
	_ = os.WriteFile(filepath.Join(dir, "status"), []byte(`{"loggedIn":true,"authMethod":"claude.ai","subscriptionType":"max"}`), 0o644)
	st, err := c.Status(context.Background())
	if err != nil || !st.LoggedIn || st.Detail != "assinatura max" {
		t.Fatalf("st=%+v err=%v", st, err)
	}
	_ = os.WriteFile(filepath.Join(dir, "status"), []byte(`{"loggedIn":false}`), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "status_exit"), nil, 0o644)
	st, err = c.Status(context.Background())
	if err != nil || st.LoggedIn {
		t.Fatalf("st=%+v err=%v", st, err)
	}
}

func TestLogout(t *testing.T) {
	c, dir := fake(t)
	if err := c.Logout(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "logged_out")); err != nil {
		t.Fatal("não chamou claude auth logout")
	}
}
