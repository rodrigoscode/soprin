package main

import (
	"bufio"
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	root := "."
	if len(os.Args) > 1 {
		root = os.Args[1]
	}
	var bad []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != root && (strings.HasPrefix(d.Name(), ".") && d.Name() != ".githooks" || d.Name() == "build" || d.Name() == "__pycache__") {
				return filepath.SkipDir
			}
			return nil
		}
		if rel, err := filepath.Rel(root, path); err == nil && vendored[filepath.ToSlash(rel)] {
			return nil
		}
		found, err := checkFile(path)
		bad = append(bad, found...)
		return err
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if len(bad) > 0 {
		fmt.Fprintln(os.Stderr, "Comentários são proibidos por padrão: ficam desatualizados e viram desculpa para não resolver a causa.\n"+
			"Deixe o código dizer (nomes, tipos, funções menores, um teste). Se o porquê não dá para deduzir do código, escreva em inglês:\n"+
			"  // WHY: ...   // SAFETY: ...   // TODO(#issue): ...\n"+
			"Instrução para quem mexer num contrato vai na mensagem de falha do teste, não em comentário.")
		for _, b := range bad {
			fmt.Fprintln(os.Stderr, "  "+b)
		}
		os.Exit(1)
	}
}

// WHY: these files are copied byte for byte from the Omarchy app template, so a
// fix made there reaches every app; they keep the template's own comments.
var vendored = map[string]bool{
	"src/theme.cpp": true, "src/theme.h": true, "src/translator.cpp": true, "src/translator.h": true,
	"bin/build": true, "bin/test": true,
}

var cLike = map[string]bool{".c": true, ".h": true, ".cpp": true, ".qml": true, ".js": true}

func checkFile(path string) ([]string, error) {
	if strings.HasSuffix(path, ".go") {
		return checkGo(path)
	}
	src, err := os.ReadFile(path)
	if err == nil && cLike[filepath.Ext(path)] {
		return checkCLike(path, src), nil
	}
	if err != nil || !bytes.HasPrefix(src, []byte("#!")) {
		return nil, err
	}
	return checkScript(path, src), nil
}

func checkGo(path string) ([]string, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
	if err != nil {
		return nil, err
	}
	preamble := map[*ast.CommentGroup]bool{}
	for _, imp := range f.Imports {
		if imp.Path.Value == `"C"` {
			preamble[imp.Doc] = true
			for _, d := range f.Decls {
				if gd, ok := d.(*ast.GenDecl); ok && gd.Tok == token.IMPORT && gd.Lparen == token.NoPos && gd.Specs[0] == imp {
					preamble[gd.Doc] = true
				}
			}
		}
	}
	var bad []string
	for _, g := range f.Comments {
		if preamble[g] {
			continue
		}
		var block []string
		for _, c := range g.List {
			if !strings.HasPrefix(c.Text, "//go:") && !strings.HasPrefix(c.Text, "//export ") {
				block = append(block, strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(c.Text, "//"), "/*"), "*/"))
			}
		}
		if len(block) == 0 {
			continue
		}
		if problem := Problem(strings.Join(block, "\n")); problem != "" {
			bad = append(bad, fmt.Sprintf("%s: %s: %s", fset.Position(g.Pos()), problem, g.List[0].Text))
		}
	}
	return bad, nil
}

func checkScript(path string, src []byte) []string {
	var bad []string
	var block []string
	start := 0
	flush := func() {
		if len(block) > 0 {
			if problem := Problem(strings.Join(block, "\n")); problem != "" {
				bad = append(bad, fmt.Sprintf("%s:%d: %s: #%s", path, start, problem, block[0]))
			}
		}
		block = nil
	}
	sc := bufio.NewScanner(bytes.NewReader(src))
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if n == 1 || !strings.HasPrefix(line, "#") {
			flush()
			continue
		}
		if len(block) == 0 {
			start = n
		}
		block = append(block, strings.TrimLeft(line, "#"))
	}
	flush()
	return bad
}
