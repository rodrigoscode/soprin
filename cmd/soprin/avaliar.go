package main

import (
	"context"
	"flag"
	"fmt"
	"strings"
	"time"

	"soprin/internal/clock"
	"soprin/internal/core/assist"
)

func avaliar(args []string) error {
	fs := flag.NewFlagSet("avaliar", flag.ExitOnError)
	name := fs.String("agent", "claude", "agente de IA: "+strings.Join(agentNames, ", "))
	model := fs.String("model", "", "modelo do agente; vazio = o recomendado para tempo real")
	mode := fs.String("mode", string(assist.Meeting), "reuniao ou entrevista")
	parallel := fs.Int("j", 4, "quantas perguntas avaliar ao mesmo tempo")
	if err := fs.Parse(args); err != nil {
		return err
	}
	m, err := assist.ParseMode(*mode)
	if err != nil {
		return err
	}
	p, err := readyProvider(*name, *model)
	if err != nil {
		return err
	}
	cases, err := assist.EvalSet()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	r := assist.Evaluate(ctx, clock.Real{}, p, m, cases, *parallel)
	wrong := 0
	for _, o := range r.Outcomes {
		mark := "✓"
		if !o.Right() {
			mark, wrong = "✗", wrong+1
		}
		detail := "filtro barrou"
		switch {
		case o.Err != nil:
			detail = "erro: " + o.Err.Error()
		case o.Gate && o.Got == assist.WantAnswer:
			detail = fmt.Sprintf("%.1fs · %q", o.Latency.Seconds(), o.Question)
		case o.Gate:
			detail = fmt.Sprintf("%.1fs · dispensada", o.Latency.Seconds())
		}
		fmt.Printf("%s %-7s %-55q %s\n", mark, o.Case.Want, shorten(o.Case.Utterance, 53), detail)
	}
	fmt.Printf("\n%d casos, %d errados · precisão %.0f%% · recall %.0f%% · %.1fs em média por chamada (%s)\n",
		len(r.Outcomes), wrong, r.Precision()*100, r.Recall()*100, r.MeanLatency().Seconds(), p.Name())
	return nil
}
