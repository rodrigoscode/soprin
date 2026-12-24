package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"soprinho/internal/adapters/claude"
	"soprinho/internal/adapters/codex"
	"soprinho/internal/adapters/copilot"
	"soprinho/internal/adapters/grok"
	"soprinho/internal/adapters/omarchy"
	"soprinho/internal/core/agent"
	"soprinho/internal/core/api"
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
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	st, err := p.Status(ctx)
	if errors.Is(err, agent.ErrNotInstalled) {
		return nil, fmt.Errorf("%w: instale com soprinho agents install %s", err, name)
	}
	if err != nil {
		return nil, err
	}
	if !st.LoggedIn {
		return nil, fmt.Errorf("%s sem login: entre pelas Configurações da janela ou rode soprinho agents login %s", agentLabels[name], name)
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
			info := api.AgentInfo{Name: name, Label: agentLabels[name], Installable: can, CanLogout: name != "copilot"}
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

func logoutAgent(ctx context.Context, name string) error {
	p, err := provider(name, "")
	if err != nil {
		return err
	}
	return p.Logout(ctx)
}

func agents(args []string) error {
	ctx := context.Background()
	if len(args) == 0 || args[0] == "status" {
		for _, a := range agentInfos(ctx) {
			switch {
			case !a.Installed:
				fmt.Printf("%-8s ✕ não instalado: soprinho agents install %s\n", a.Name, a.Name)
			case a.Error != "":
				fmt.Printf("%-8s ? %s\n", a.Name, a.Error)
			case a.LoggedIn:
				fmt.Printf("%-8s ● conectado (%s)\n", a.Name, a.Detail)
			default:
				fmt.Printf("%-8s ○ desconectado: soprinho agents login %s\n", a.Name, a.Name)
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
		return errors.New("uso: soprinho agents [login|logout|install] [-wait] NOME")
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
		return fmt.Errorf("agents %q não existe: use status, login, logout ou install", args[0])
	}
	err = run()
	if *wait {
		pause(err)
	}
	return err
}

func install(ctx context.Context, name string) error {
	if !installable() {
		return fmt.Errorf("instale a CLI do %s pelo site oficial e rode soprinho agents login %s", agentLabels[name], name)
	}
	return omarchy.New().Install(ctx, name, agent.Terminal{In: os.Stdin, Out: os.Stdout})
}

func pause(err error) {
	if err != nil {
		fmt.Println("\nNão deu certo:", err)
	} else {
		fmt.Println("\nPronto. Pode voltar para o soprinho.")
	}
	fmt.Print("Aperte Enter para fechar esta janela.")
	_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
}
