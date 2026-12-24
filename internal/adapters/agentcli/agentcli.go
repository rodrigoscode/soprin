package agentcli

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"soprinho/internal/core/agent"
)

func Require(bin string) error {
	if _, err := exec.LookPath(bin); err != nil {
		return fmt.Errorf("%s %w", bin, agent.ErrNotInstalled)
	}
	return nil
}

func Interactive(ctx context.Context, bin string, term agent.Terminal, args ...string) error {
	if err := Require(bin); err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = term.In, term.Out, term.Out
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s %s: %w", bin, strings.Join(args, " "), err)
	}
	return nil
}

func Tail(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 500 {
		s = "…" + s[len(s)-500:]
	}
	return s
}
