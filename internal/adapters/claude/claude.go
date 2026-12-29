package claude

import (
	"bytes"
	"context"
	"encoding/json"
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

func New(model string) *Client { return &Client{Bin: "claude", Model: model} }

var _ agent.Provider = (*Client)(nil)

func (c *Client) Name() string { return "claude" }

// WHY: aliases always point at the newest model of each family. Speeds were measured with
// a short meeting question through "claude -p" (Dec 2026): haiku ~2.8 s, sonnet ~3.5 s, opus ~5.4 s.
func (c *Client) Models() []agent.Model {
	return []agent.Model{
		{ID: "haiku", Label: "Haiku", Speed: agent.SpeedFast, Recommended: true, Note: "o mais rápido; respostas curtas e boas em tempo real"},
		{ID: "sonnet", Label: "Sonnet", Speed: agent.SpeedBalanced, Note: "um pouco mais lento, respostas mais elaboradas"},
		{ID: "fable", Label: "Fable", Speed: agent.SpeedSlow, Note: "o mais capaz, para raciocínio difícil"},
		{ID: "opus", Label: "Opus", Speed: agent.SpeedSlow, Note: "muito capaz, porém o mais lento"},
	}
}

func (c *Client) Ask(ctx context.Context, p agent.Prompt) (string, error) {
	args := []string{"-p", "--output-format", "text", "--tools", "", "--strict-mcp-config",
		"--no-session-persistence", "--system-prompt", p.System}
	if c.Model != "" {
		args = append(args, "--model", c.Model)
	}
	cmd := exec.CommandContext(ctx, c.Bin, args...)
	// WHY: run outside any project so the CLI does not load that project's CLAUDE.md.
	cmd.Dir = os.TempDir()
	cmd.Stdin = strings.NewReader(p.User)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("claude: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	text := strings.TrimSpace(string(out))
	if text == "" {
		return "", errors.New("claude não respondeu nada")
	}
	return text, nil
}

func (c *Client) Status(ctx context.Context) (agent.AuthStatus, error) {
	if err := agentcli.Require(c.Bin); err != nil {
		return agent.AuthStatus{}, err
	}
	out, runErr := exec.CommandContext(ctx, c.Bin, "auth", "status", "--json").Output()
	var s struct {
		LoggedIn         bool   `json:"loggedIn"`
		AuthMethod       string `json:"authMethod"`
		SubscriptionType string `json:"subscriptionType"`
	}
	if err := json.Unmarshal(out, &s); err != nil {
		return agent.AuthStatus{}, fmt.Errorf("claude auth status: %w", errors.Join(runErr, err))
	}
	detail := s.AuthMethod
	if s.SubscriptionType != "" {
		detail = "assinatura " + s.SubscriptionType
	}
	return agent.AuthStatus{LoggedIn: s.LoggedIn, Detail: detail}, nil
}

func (c *Client) Login(ctx context.Context, term agent.Terminal) error {
	return agentcli.Interactive(ctx, c.Bin, term, "auth", "login")
}

func (c *Client) Logout(ctx context.Context) error {
	return agentcli.Interactive(ctx, c.Bin, agent.Terminal{}, "auth", "logout")
}
