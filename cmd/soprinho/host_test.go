package main

import (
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
