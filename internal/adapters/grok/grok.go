package grok

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"soprin/internal/adapters/agentcli"
	"soprin/internal/core/agent"
)

type Client struct {
	Bin   string
	Model string
	Home  string
}

func New(model string) *Client { return &Client{Bin: "grok", Model: model} }

var _ agent.Provider = (*Client)(nil)

func (c *Client) Name() string { return "grok" }

// WHY: xAI describes grok-4.20-non-reasoning as its speed model; grok-4.7 reasons
// (default effort high) before answering. "grok models" lists what the account can use.
func (c *Client) Models() []agent.Model {
	return []agent.Model{
		{ID: "grok-4.20-non-reasoning", Label: "Grok 4.20 (sem raciocínio)", Speed: agent.SpeedFast, Recommended: true, Note: "responde direto, sem pensar antes"},
		{ID: "grok-4.7", Label: "Grok 4.7", Speed: agent.SpeedSlow, Note: "o mais capaz, pensa antes de responder"},
	}
}

func (c *Client) Ask(ctx context.Context, p agent.Prompt) (string, error) {
	// WHY: grok headless mode only documents the prompt as the -p argument.
	args := []string{"-p", p.User, "--system-prompt-override", p.System, "--output-format", "plain",
		"--no-auto-update", "--no-alt-screen", "--no-subagents", "--no-plan", "--no-memory",
		"--disable-web-search", "--max-turns", "1"}
	if c.Model != "" {
		args = append(args, "--model", c.Model)
	}
	cmd := exec.CommandContext(ctx, c.Bin, args...)
	// WHY: run outside any project so the CLI does not load that project's AGENTS.md.
	cmd.Dir = os.TempDir()
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("grok: %w: %s", err, agentcli.Tail(stderr.String()))
	}
	text := strings.TrimSpace(string(out))
	if text == "" {
		return "", errors.New("grok não respondeu nada")
	}
	return text, nil
}

func (c *Client) home() string {
	if c.Home != "" {
		return c.Home
	}
	if h := os.Getenv("GROK_HOME"); h != "" {
		return h
	}
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".grok")
}

// WHY: grok has no status command; "grok login" keeps the sign-in in auth.json,
// and XAI_API_KEY replaces it.
func (c *Client) Status(context.Context) (agent.AuthStatus, error) {
	if err := agentcli.Require(c.Bin); err != nil {
		return agent.AuthStatus{}, err
	}
	if os.Getenv("XAI_API_KEY") != "" {
		return agent.AuthStatus{LoggedIn: true, Detail: "chave em XAI_API_KEY"}, nil
	}
	b, err := os.ReadFile(filepath.Join(c.home(), "auth.json"))
	if err != nil {
		return agent.AuthStatus{}, nil
	}
	var entries map[string]json.RawMessage
	if json.Unmarshal(b, &entries) != nil {
		return agent.AuthStatus{}, nil
	}
	for _, raw := range entries {
		var e struct {
			Key          string `json:"key"`
			RefreshToken string `json:"refresh_token"`
			Email        string `json:"email"`
		}
		if json.Unmarshal(raw, &e) != nil || (e.Key == "" && e.RefreshToken == "") {
			continue
		}
		return agent.AuthStatus{LoggedIn: true, Detail: e.Email}, nil
	}
	return agent.AuthStatus{}, nil
}

func (c *Client) Login(ctx context.Context, term agent.Terminal) error {
	return agentcli.Interactive(ctx, c.Bin, term, "login")
}

func (c *Client) Logout(ctx context.Context) error {
	return agentcli.Interactive(ctx, c.Bin, agent.Terminal{}, "logout")
}
