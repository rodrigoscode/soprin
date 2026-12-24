package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProblem(t *testing.T) {
	cases := map[string]string{
		" WHY: rename is atomic, so readers never see half a file.": "",
		" SAFETY: receivers keep the slice.":                        "",
		" TODO(#12): support Windows loopback capture.":             "",
		" Flush runs before meeting.stop.":                          "fora do padrão",
		"nolint:errcheck":                                           "fora do padrão",
		" TODO: sem referência":                                     "fora do padrão",
		" WHY:":                                                     "fora do padrão",
		" WHY: o núcleo não toca disco":                             "em português",
		" WHY: fala mais curta que isso para cada pedaço":           "em português",
	}
	for in, want := range cases {
		if got := Problem(in); got != want {
			t.Errorf("Problem(%q) = %q, quero %q", in, got, want)
		}
	}
}

func TestCheckFileCatchesTrailingAndScriptComments(t *testing.T) {
	dir := t.TempDir()
	cgo := "package x\n\n/*\n#include <stdlib.h>\n*/\nimport \"C\"\n\n//export f\nfunc f() {}\n"
	cgoPath := filepath.Join(dir, "cgo.go")
	if err := os.WriteFile(cgoPath, []byte(cgo), 0o644); err != nil {
		t.Fatal(err)
	}
	if bad, err := checkFile(cgoPath); err != nil || len(bad) != 0 {
		t.Fatalf("preâmbulo do cgo e //export são diretivas: %v %v", bad, err)
	}
	goSrc := "package x\n\n// WHY: allowed because the reason is external\n// and continues on a second line.\nvar A = 1 // trailing restates the code\n\n//go:generate true\nvar B = 2\n"
	sh := "#!/usr/bin/env bash\n# explains what the next line does\n# WHY: CLI exits 1 when logged out,\n# even with valid JSON output.\necho hi # not a comment line\n"
	goPath, shPath := filepath.Join(dir, "x.go"), filepath.Join(dir, "fake")
	if err := os.WriteFile(goPath, []byte(goSrc), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(shPath, []byte(sh), 0o755); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{goPath: "trailing restates", shPath: "explains what"} {
		bad, err := checkFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if len(bad) != 1 || !strings.Contains(bad[0], want) {
			t.Errorf("%s: %v, quero só a linha com %q", path, bad, want)
		}
	}
}

func TestCLikeComments(t *testing.T) {
	src := "#include <x>\n" +
		"// WHY: the platform needs it\n" +
		"// and this continues the same block.\n" +
		"int a = 1; // counts things\n" +
		"auto s = \"http://not-a-comment\";\n" +
		"auto r = R\"({\"//\": 1})\";\n" +
		"/* SAFETY: held by the caller */\n" +
		"/* cache it\n   for later */\n" +
		"var t = `// still a string`\n"
	bad := checkCLike("x.cpp", []byte(src))
	if len(bad) != 2 || !strings.Contains(bad[0], "x.cpp:4:") || !strings.Contains(bad[1], "x.cpp:8:") {
		t.Fatalf("esperava só as linhas 4 e 8: %q", bad)
	}
}
