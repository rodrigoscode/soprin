package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"soprin/internal/adapters/claude"
	"soprin/internal/adapters/codex"
	"soprin/internal/adapters/copilot"
	"soprin/internal/adapters/grok"
	"soprin/internal/adapters/omarchy"
	"soprin/internal/core/agent"
	"soprin/internal/core/api"
)

var agentNames = []string{"claude", "codex", "copilot", "grok"}

var agentLabels = map[string]string{"claude": "Claude", "codex": "Codex", "copilot": "GitHub Copilot", "grok": "Grok"}

type agentProvider = agent.Provider

func provider(name, model string) (agent.Provider, error) {
	switch name {
	case "claude":
		return claude.New(model), nil
	case "codex":
		return codex.New(model), nil
	case "copilot":
		return copilot.New(model), nil
	case "grok":
		return grok.New(model), nil
	}
	return nil, fmt.Errorf("agente %q não existe: use %s", name, strings.Join(agentNames, ", "))
}

func readyProvider(name, model string) (agent.Provider, error) {
	p, err := provider(name, model)
	if err != nil {
		return nil, err
	}
	if model == "" {
		p, _ = provider(name, agent.Recommended(p.Models()))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	st, err := p.Status(ctx)
	if errors.Is(err, agent.ErrNotInstalled) {
		return nil, fmt.Errorf("%w: instale com soprin agents install %s", err, name)
	}
	if err != nil {
		return nil, err
	}
	if !st.LoggedIn {
		return nil, fmt.Errorf("%s sem login: entre pelas Configurações da janela ou rode soprin agents login %s", agentLabels[name], name)
	}
	return p, nil
}

func installable() bool { return omarchy.New().Available() }

func agentInfos(ctx context.Context) []api.AgentInfo {
	out := make([]api.AgentInfo, len(agentNames))
	can := installable()
	var wg sync.WaitGroup
	for i, name := range agentNames {
		wg.Add(1)
		go func() {
			defer wg.Done()
			p, _ := provider(name, "")
			info := api.AgentInfo{Name: name, Label: agentLabels[name], Installable: can, CanLogout: name != "copilot", Models: modelInfos(p.Models())}
			sctx, cancel := context.WithTimeout(ctx, 15*time.Second)
			defer cancel()
			st, err := p.Status(sctx)
			switch {
			case errors.Is(err, agent.ErrNotInstalled):
			case err != nil:
				info.Installed, info.Error = true, err.Error()
			default:
				info.Installed, info.LoggedIn, info.Detail = true, st.LoggedIn, st.Detail
			}
			out[i] = info
		}()
	}
	wg.Wait()
	return out
}

func modelInfos(ms []agent.Model) []api.ModelInfo {
	out := make([]api.ModelInfo, len(ms))
	for i, m := range ms {
		out[i] = api.ModelInfo{ID: m.ID, Label: m.Label, Speed: string(m.Speed), Note: m.Note, Recommended: m.Recommended}
	}
	return out
}

var speedLabels = map[agent.Speed]string{agent.SpeedFast: "rápido", agent.SpeedBalanced: "equilibrado", agent.SpeedSlow: "lento"}

func printModels(w io.Writer, names []string) error {
	var b strings.Builder
	for i, name := range names {
		p, err := provider(name, "")
		if err != nil {
			return err
		}
		if i > 0 {
			b.WriteString("\n")
		}
		fmt.Fprintf(&b, "%s (-agent %s)\n", agentLabels[name], name)
		for _, m := range p.Models() {
			star := " "
			if m.Recommended {
				star = "★"
			}
			fmt.Fprintf(&b, "  %s %-24s %-12s %s\n", star, m.ID, speedLabels[m.Speed], m.Note)
		}
	}
	_, err := io.WriteString(w, b.String())
	return err
}

func logoutAgent(ctx context.Context, name string) error {
	p, err := provider(name, "")
	if err != nil {
		return err
	}
	return p.Logout(ctx)
}

func agents(args []string) error {
	ctx := context.Background()
	if len(args) > 0 && args[0] == "models" {
		names := agentNames
		if len(args) > 1 {
			names = args[1:]
		}
		if err := printModels(os.Stdout, names); err != nil {
			return err
		}
		fmt.Println("\n★ recomendado para tempo real; é o usado quando -model fica vazio")
		return nil
	}
	if len(args) == 0 || args[0] == "status" {
		for _, a := range agentInfos(ctx) {
			switch {
			case !a.Installed:
				fmt.Printf("%-8s ✕ não instalado: soprin agents install %s\n", a.Name, a.Name)
			case a.Error != "":
				fmt.Printf("%-8s ? %s\n", a.Name, a.Error)
			case a.LoggedIn:
				fmt.Printf("%-8s ● conectado (%s)\n", a.Name, a.Detail)
			default:
				fmt.Printf("%-8s ○ desconectado: soprin agents login %s\n", a.Name, a.Name)
			}
		}
		return nil
	}
	fs := flag.NewFlagSet("agents "+args[0], flag.ContinueOnError)
	wait := fs.Bool("wait", false, "espera um Enter antes de sair (para a janela de terminal aberta pelo app)")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return errors.New("uso: soprin agents [status | models [NOME] | login|logout|install [-wait] NOME]")
	}
	name := fs.Arg(0)
	p, err := provider(name, "")
	if err != nil {
		return err
	}
	var run func() error
	switch args[0] {
	case "login":
		run = func() error { return p.Login(ctx, agent.Terminal{In: os.Stdin, Out: os.Stdout}) }
	case "logout":
		run = func() error { return p.Logout(ctx) }
	case "install":
		run = func() error { return install(ctx, name) }
	default:
		return fmt.Errorf("agents %q não existe: use status, models, login, logout ou install", args[0])
	}
	err = run()
	if *wait {
		pause(err)
	}
	return err
}

func install(ctx context.Context, name string) error {
	if !installable() {
		return fmt.Errorf("instale a CLI do %s pelo site oficial e rode soprin agents login %s", agentLabels[name], name)
	}
	return omarchy.New().Install(ctx, name, agent.Terminal{In: os.Stdin, Out: os.Stdout})
}

func pause(err error) {
	if err != nil {
		fmt.Println("\nNão deu certo:", err)
	} else {
		fmt.Println("\nPronto. Pode voltar para o soprin.")
	}
	fmt.Print("Aperte Enter para fechar esta janela.")
	_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
}
