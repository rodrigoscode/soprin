package copilot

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

func New(model string) *Client { return &Client{Bin: "copilot", Model: model} }

var _ agent.Provider = (*Client)(nil)

func (c *Client) Name() string { return "copilot" }

// WHY: GitHub lists Haiku 5.5 and GPT-6 Luna as its "lightweight" (fastest) models. The
// copilot CLI was not installed to confirm these IDs; "copilot help" lists the real ones.
func (c *Client) Models() []agent.Model {
	return []agent.Model{
		{ID: "claude-haiku-5.5", Label: "Claude Haiku 5.5", Speed: agent.SpeedFast, Recommended: true, Note: "leve e rápido; bom para respostas curtas"},
		{ID: "gpt-6-luna", Label: "GPT-6 Luna", Speed: agent.SpeedFast, Note: "leve e rápido"},
		{ID: "claude-sonnet-5.5", Label: "Claude Sonnet 5.5", Speed: agent.SpeedBalanced, Note: "versátil, respostas mais elaboradas"},
		{ID: "gpt-6.2-sol", Label: "GPT-6.2 Sol", Speed: agent.SpeedSlow, Note: "poderoso, mais lento"},
	}
}

func (c *Client) Ask(ctx context.Context, p agent.Prompt) (string, error) {
	// WHY: copilot has no system prompt flag and only documents the prompt as the -p argument.
	args := []string{"-p", p.System + "\n\n" + p.User, "-s", "--no-color", "--no-custom-instructions",
		"--disable-builtin-mcps", "--no-auto-update", "--no-ask-user", "--deny-tool=shell", "--deny-tool=write"}
	if c.Model != "" {
		args = append(args, "--model="+c.Model)
	}
	cmd := exec.CommandContext(ctx, c.Bin, args...)
	// WHY: run outside any project so the CLI does not load that project's AGENTS.md.
	cmd.Dir = os.TempDir()
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("copilot: %w: %s", err, agentcli.Tail(stderr.String()))
	}
	text := strings.TrimSpace(string(out))
	if text == "" {
		return "", errors.New("copilot não respondeu nada")
	}
	return text, nil
}

func (c *Client) home() string {
	if c.Home != "" {
		return c.Home
	}
	if h := os.Getenv("COPILOT_HOME"); h != "" {
		return h
	}
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".copilot")
}

// WHY: the Copilot CLI has no status command; it records who signed in in its config file,
// and a token in these variables (in this order) replaces the sign-in.
var tokenVars = []string{"COPILOT_GITHUB_TOKEN", "GH_TOKEN", "GITHUB_TOKEN"}

func (c *Client) Status(context.Context) (agent.AuthStatus, error) {
	if err := agentcli.Require(c.Bin); err != nil {
		return agent.AuthStatus{}, err
	}
	for _, v := range tokenVars {
		if os.Getenv(v) != "" {
			return agent.AuthStatus{LoggedIn: true, Detail: "token em " + v}, nil
		}
	}
	for _, name := range []string{"config.json", "settings.json"} {
		b, err := os.ReadFile(filepath.Join(c.home(), name))
		if err != nil {
			continue
		}
		var cfg struct {
			Last  *user  `json:"last_logged_in_user"`
			Users []user `json:"logged_in_users"`
		}
		if json.Unmarshal(b, &cfg) != nil {
			continue
		}
		if cfg.Last != nil && cfg.Last.Login != "" {
			return agent.AuthStatus{LoggedIn: true, Detail: "@" + cfg.Last.Login}, nil
		}
		if len(cfg.Users) > 0 && cfg.Users[0].Login != "" {
			return agent.AuthStatus{LoggedIn: true, Detail: "@" + cfg.Users[0].Login}, nil
		}
	}
	return agent.AuthStatus{}, nil
}

type user struct {
	Host  string `json:"host"`
	Login string `json:"login"`
}

func (c *Client) Login(ctx context.Context, term agent.Terminal) error {
	return agentcli.Interactive(ctx, c.Bin, term, "login")
}

func (c *Client) Logout(context.Context) error {
	return fmt.Errorf("copilot %w: abra o copilot e digite /logout", agent.ErrNoLogout)
}
