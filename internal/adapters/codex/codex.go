package codex

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"soprin/internal/adapters/agentcli"
	"soprin/internal/core/agent"
)

type Client struct {
	Bin   string
	Model string
}

func New(model string) *Client { return &Client{Bin: "codex", Model: model} }

var _ agent.Provider = (*Client)(nil)

func (c *Client) Name() string { return "codex" }

// WHY: IDs come from codex's models_cache.json. Speeds were measured with a short meeting
// question through "codex exec" (Dec 2026): luna ~4 s, 6.2-sol ~5 s, 6.3-astra ~7.6 s.
func (c *Client) Models() []agent.Model {
	return []agent.Model{
		{ID: "gpt-6-luna", Label: "GPT-6 Luna", Speed: agent.SpeedFast, Recommended: true, Note: "rápido e barato; bom para respostas curtas"},
		{ID: "gpt-6.2-sol", Label: "GPT-6.2 Sol", Speed: agent.SpeedBalanced, Note: "o do dia a dia do Codex, um pouco mais lento"},
		{ID: "gpt-6.3-astra", Label: "GPT-6.3 Astra", Speed: agent.SpeedSlow, Note: "o mais capaz, quase o dobro do tempo"},
	}
}

func (c *Client) Ask(ctx context.Context, p agent.Prompt) (string, error) {
	f, err := os.CreateTemp("", "soprin-codex-*.txt")
	if err != nil {
		return "", err
	}
	outPath := f.Name()
	_ = f.Close()
	defer func() { _ = os.Remove(outPath) }()

	args := []string{"exec", "--skip-git-repo-check", "--ephemeral", "--sandbox", "read-only",
		"--color", "never", "-o", outPath}
	if c.Model != "" {
		args = append(args, "-m", c.Model)
	}
	args = append(args, "-")
	cmd := exec.CommandContext(ctx, c.Bin, args...)
	// WHY: run outside any project so the CLI does not load that project's AGENTS.md.
	cmd.Dir = os.TempDir()
	// WHY: codex exec has no system prompt flag.
	cmd.Stdin = strings.NewReader(p.System + "\n\n" + p.User)
	var logs bytes.Buffer
	cmd.Stdout, cmd.Stderr = &logs, &logs
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("codex: %w: %s", err, agentcli.Tail(logs.String()))
	}
	b, err := os.ReadFile(outPath)
	if err != nil {
		return "", err
	}
	text := strings.TrimSpace(string(b))
	if text == "" {
		return "", fmt.Errorf("codex não respondeu nada: %s", agentcli.Tail(logs.String()))
	}
	return text, nil
}

func (c *Client) Status(ctx context.Context) (agent.AuthStatus, error) {
	if err := agentcli.Require(c.Bin); err != nil {
		return agent.AuthStatus{}, err
	}
	out, err := exec.CommandContext(ctx, c.Bin, "login", "status").CombinedOutput()
	detail := strings.TrimSpace(string(out))
	var exitErr *exec.ExitError
	switch {
	case err == nil:
		return agent.AuthStatus{LoggedIn: true, Detail: detail}, nil
	// WHY: "codex login status" exits non-zero when logged out.
	case errors.As(err, &exitErr):
		return agent.AuthStatus{LoggedIn: false, Detail: detail}, nil
	}
	return agent.AuthStatus{}, fmt.Errorf("codex login status: %w", err)
}

func (c *Client) Login(ctx context.Context, term agent.Terminal) error {
	return agentcli.Interactive(ctx, c.Bin, term, "login")
}

func (c *Client) Logout(ctx context.Context) error {
	return agentcli.Interactive(ctx, c.Bin, agent.Terminal{}, "logout")
}
