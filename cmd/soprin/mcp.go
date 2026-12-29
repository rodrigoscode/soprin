package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"soprin/internal/adapters/store"
	"soprin/internal/core/api"
	"soprin/internal/core/mcp"
)

func mcpServe([]string) error {
	base, err := baseDir()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return mcpServer(base).Serve(ctx, os.Stdin, os.Stdout)
}

func mcpServer(base string) mcp.Server {
	return mcp.Server{Name: "soprin", Version: fmt.Sprint(api.Version), Tools: []mcp.Tool{
		{
			Name:        "listar_reunioes",
			Description: "Lista as reuniões gravadas pelo Soprin, mais recentes primeiro: pasta, título, data, duração e se já tem notas.",
			Schema:      mcp.Object(map[string]any{"limite": map[string]any{"type": "integer", "description": "quantas no máximo (padrão 30)"}}),
			Call: func(_ context.Context, a map[string]any) (string, error) {
				limit := 30
				if n, ok := a["limite"].(float64); ok && n > 0 {
					limit = int(n)
				}
				return listMeetings(base, limit)
			},
		},
		{
			Name:        "ler_reuniao",
			Description: "Lê uma reunião: o contexto dado antes, as notas e a transcrição completa. Use a pasta que listar_reunioes devolve.",
			Schema:      mcp.Object(map[string]any{"pasta": mcp.String("pasta da reunião")}, "pasta"),
			Call: func(_ context.Context, a map[string]any) (string, error) {
				dir, _ := a["pasta"].(string)
				return readMeeting(base, dir)
			},
		},
		{
			Name:        "buscar",
			Description: "Procura um texto nas transcrições e notas de todas as reuniões (sem diferenciar maiúsculas) e devolve os trechos com a reunião de cada um.",
			Schema:      mcp.Object(map[string]any{"texto": mcp.String("o que procurar")}, "texto"),
			Call: func(_ context.Context, a map[string]any) (string, error) {
				q, _ := a["texto"].(string)
				return searchMeetings(base, q)
			},
		},
		{
			Name:        "reuniao_atual",
			Description: "Diz se há uma reunião gravando agora e devolve a transcrição dela até o momento.",
			Schema:      mcp.Object(nil),
			Call: func(context.Context, map[string]any) (string, error) {
				r, err := call(api.Request{Cmd: api.CmdStatus}, 5*time.Second)
				if err != nil || r.Status == nil || !r.Status.Recording {
					return "Nenhuma reunião gravando agora.", nil
				}
				return fmt.Sprintf("Gravando: %s (%.0f min)\n\n%s", r.Status.Title, r.Status.Elapsed/60, readText(r.Status.Dir, "transcript.md")), nil
			},
		},
	}}
}

func listMeetings(base string, limit int) (string, error) {
	ms, err := store.List(base)
	if err != nil {
		return "", err
	}
	if len(ms) == 0 {
		return "Nenhuma reunião gravada.", nil
	}
	var b strings.Builder
	for i, m := range ms {
		if i == limit {
			break
		}
		notes := "sem notas"
		if readText(m.Dir, notesFile) != "" {
			notes = "com notas"
		}
		fmt.Fprintf(&b, "- %s · %s · %.0f min · %d falas · %s\n  pasta: %s\n", m.Title, m.Start.Local().Format("02/01/2006 15:04"), m.Duration/60, m.Lines, notes, m.Dir)
	}
	return b.String(), nil
}

func readMeeting(base, dir string) (string, error) {
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(base, dir)
	}
	if !store.Inside(base, dir) {
		return "", fmt.Errorf("%s não é uma reunião de %s", dir, base)
	}
	transcript := readText(dir, "transcript.md")
	if transcript == "" {
		return "", errors.New("reunião sem transcrição")
	}
	var b strings.Builder
	if c := readText(dir, contextFile); c != "" {
		fmt.Fprintf(&b, "## Contexto dado antes\n%s\n\n", c)
	}
	if n := readText(dir, notesFile); n != "" {
		fmt.Fprintf(&b, "## Notas\n%s\n\n", n)
	}
	fmt.Fprintf(&b, "## Transcrição\n")
	if note := namesNote(dir); note != "" {
		fmt.Fprintln(&b, note)
	}
	fmt.Fprintf(&b, "%s\n", transcript)
	return b.String(), nil
}

const maxHits = 60

func searchMeetings(base, query string) (string, error) {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return "", errors.New("diga o que procurar")
	}
	ms, err := store.List(base)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	hits := 0
	for _, m := range ms {
		for _, name := range []string{notesFile, "transcript.md"} {
			for _, line := range strings.Split(readText(m.Dir, name), "\n") {
				if !strings.Contains(strings.ToLower(line), q) {
					continue
				}
				if hits == maxHits {
					fmt.Fprintf(&b, "… mais resultados; refine a busca.\n")
					return b.String(), nil
				}
				hits++
				fmt.Fprintf(&b, "- %s (%s, %s): %s\n", m.Title, m.Start.Local().Format("02/01/2006"), name, strings.TrimSpace(line))
			}
		}
	}
	if hits == 0 {
		return fmt.Sprintf("Nada encontrado para %q.", query), nil
	}
	return b.String(), nil
}
