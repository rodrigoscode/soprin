package agentcli

import (
	"context"
	"errors"
	"strings"
	"testing"

	"soprinho/internal/core/agent"
)

func TestMissingBinaryIsNotInstalled(t *testing.T) {
	err := Require("soprinho-agente-que-nao-existe")
	if !errors.Is(err, agent.ErrNotInstalled) || !strings.Contains(err.Error(), "soprinho-agente-que-nao-existe") {
		t.Fatalf("err=%v, quero ErrNotInstalled com o nome do binário", err)
	}
	if err := Interactive(context.Background(), "soprinho-agente-que-nao-existe", agent.Terminal{}, "login"); !errors.Is(err, agent.ErrNotInstalled) {
		t.Fatalf("login sem binário: err=%v", err)
	}
}

func TestTailKeepsTheEnd(t *testing.T) {
	long := strings.Repeat("a", 600) + "fim"
	got := Tail(long)
	if !strings.HasSuffix(got, "fim") || len([]rune(got)) != 501 {
		t.Fatalf("tail=%q", got)
	}
}
