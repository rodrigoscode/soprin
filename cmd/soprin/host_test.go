package main

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadProfileExpandsHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	if err := os.WriteFile(filepath.Join(home, "cv.md"), []byte("Dev Go"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := readProfile([]string{" ~/cv.md ", ""})
	if err != nil || !strings.Contains(got, "## cv.md\nDev Go") {
		t.Fatalf("got %q err=%v", got, err)
	}
	if _, err := readProfile([]string{"~/nao-existe.md"}); err == nil || !strings.Contains(err.Error(), "perfil") {
		t.Fatalf("err=%v", err)
	}
}

func TestSaveContextKeepsItWithTheMeeting(t *testing.T) {
	dir := t.TempDir()
	if err := saveContext(dir, "  "); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "contexto.md")); !os.IsNotExist(err) {
		t.Fatalf("contexto vazio criou arquivo: %v", err)
	}
	if err := saveContext(dir, " Pauta: orçamento \n"); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "contexto.md"))
	if err != nil || string(got) != "Pauta: orçamento\n" {
		t.Fatalf("got %q err=%v", got, err)
	}
}

func TestContextFlagsJoinTextAndFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pauta.md")
	if err := os.WriteFile(path, []byte("- orçamento\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	fs := flag.NewFlagSet("start", flag.ContinueOnError)
	opts := startFlags(fs)
	if err := fs.Parse([]string{"-context", "Com a Ana", "-context-file", path}); err != nil {
		t.Fatal(err)
	}
	o, err := opts()
	if err != nil || o.Context != "Com a Ana\n\n- orçamento" {
		t.Fatalf("got %q err=%v", o.Context, err)
	}

	fs = flag.NewFlagSet("start", flag.ContinueOnError)
	opts = startFlags(fs)
	if err := fs.Parse([]string{"-context-file", path + ".nao"}); err != nil {
		t.Fatal(err)
	}
	if _, err := opts(); err == nil || !strings.Contains(err.Error(), "contexto") {
		t.Fatalf("err=%v", err)
	}
}
