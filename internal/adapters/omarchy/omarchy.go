package omarchy

import (
	"context"
	"fmt"
	"os/exec"

	"soprinho/internal/core/agent"
)

type Installer struct{ Bin string }

func New() Installer { return Installer{Bin: "omarchy"} }

func (i Installer) Available() bool {
	_, err := exec.LookPath(i.Bin)
	return err == nil
}

func (i Installer) Install(ctx context.Context, name string, term agent.Terminal) error {
	cmd := exec.CommandContext(ctx, i.Bin, "install", "ai", "cli", name)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = term.In, term.Out, term.Out
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("omarchy install ai cli %s: %w", name, err)
	}
	return nil
}
