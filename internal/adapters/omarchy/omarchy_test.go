package omarchy

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	"soprinho/internal/core/agent"
)

func TestInstallAsksOmarchyForTheAgentsCLI(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "omarchy")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\necho \"$@\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	i := Installer{Bin: bin}
	if !i.Available() {
		t.Fatal("o binário existe")
	}
	var out bytes.Buffer
	if err := i.Install(context.Background(), "grok", agent.Terminal{Out: &out}); err != nil {
		t.Fatal(err)
	}
	if out.String() != "install ai cli grok\n" {
		t.Fatalf("chamou %q", out.String())
	}
	if (Installer{Bin: "omarchy-que-nao-existe"}).Available() {
		t.Fatal("sem o binário não está disponível")
	}
}
