package copilot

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
	for _, v := range tokenVars {
		t.Setenv(v, "")
	}
	bin, err := filepath.Abs("testdata/fake-copilot")
	if err != nil {
		t.Fatal(err)
	}
	c := New("gpt-5")
	c.Bin = bin
	c.Home = filepath.Join(dir, "home")
	return c, dir
}

func TestAskRunsWithoutToolsOutsideTheProject(t *testing.T) {
	c, dir := fake(t)
	got, err := c.Ask(context.Background(), agent.Prompt{System: "seja breve", User: "Pergunta: qual?"})
	if err != nil || got != "- fale do **prazo**" {
		t.Fatalf("got %q err=%v", got, err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "args"))
	joined := strings.Join(strings.Split(strings.TrimSpace(string(b)), "\n"), "|")
	for _, want := range []string{"-p|seja breve||Pergunta: qual?", "|-s|", "--no-custom-instructions", "--deny-tool=shell", "--deny-tool=write", "--model=gpt-5"} {
		if !strings.Contains(joined, want) {
			t.Errorf("faltou %q em %q", want, joined)
		}
	}
	cwd, _ := os.ReadFile(filepath.Join(dir, "cwd"))
	if strings.TrimSpace(string(cwd)) != filepath.Clean(os.TempDir()) {
		t.Errorf("rodou em %q: fora da pasta temporária ele lê o AGENTS.md do projeto", cwd)
	}
}

func TestAskErrorCarriesStderr(t *testing.T) {
	c, dir := fake(t)
	_ = os.WriteFile(filepath.Join(dir, "fail"), nil, 0o644)
	if _, err := c.Ask(context.Background(), agent.Prompt{User: "x"}); err == nil || !strings.Contains(err.Error(), "No authentication") {
		t.Fatalf("err=%v", err)
	}
}

func TestStatusReadsTheSignedInUser(t *testing.T) {
	c, _ := fake(t)
	st, err := c.Status(context.Background())
	if err != nil || st.LoggedIn {
		t.Fatalf("sem config: st=%+v err=%v", st, err)
	}
	_ = os.MkdirAll(c.Home, 0o755)
	_ = os.WriteFile(filepath.Join(c.Home, "config.json"), []byte(`{"last_logged_in_user":{"host":"https://github.com","login":"ana"},"logged_in_users":[{"host":"https://github.com","login":"ana"}]}`), 0o644)
	st, err = c.Status(context.Background())
	if err != nil || !st.LoggedIn || st.Detail != "@ana" {
		t.Fatalf("st=%+v err=%v", st, err)
	}
}

func TestStatusAcceptsAToken(t *testing.T) {
	c, _ := fake(t)
	t.Setenv("GH_TOKEN", "github_pat_x")
	st, err := c.Status(context.Background())
	if err != nil || !st.LoggedIn || !strings.Contains(st.Detail, "GH_TOKEN") {
		t.Fatalf("st=%+v err=%v", st, err)
	}
}

func TestMissingCLIAndLogout(t *testing.T) {
	c, _ := fake(t)
	c.Bin = "copilot-que-nao-existe"
	if _, err := c.Status(context.Background()); !errors.Is(err, agent.ErrNotInstalled) {
		t.Fatalf("err=%v, quero ErrNotInstalled", err)
	}
	if err := c.Logout(context.Background()); !errors.Is(err, agent.ErrNoLogout) || !strings.Contains(err.Error(), "/logout") {
		t.Fatalf("logout: err=%v", err)
	}
}
