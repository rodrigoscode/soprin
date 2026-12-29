package assist

import (
	"context"
	"strings"
	"testing"
	"time"

	"soprin/internal/clock"
	"soprin/internal/core/agent"
)

func TestTheGateLetsEveryQuestionOfTheEvalSetThrough(t *testing.T) {
	cases, err := EvalSet()
	if err != nil {
		t.Fatal(err)
	}
	if len(cases) < 20 {
		t.Fatalf("o conjunto de avaliação encolheu para %d casos", len(cases))
	}
	for _, c := range cases {
		if _, ok := Candidate(c.Utterance); c.Want == WantAnswer && !ok {
			t.Errorf("o filtro barrou %q (%s). O filtro só pode ser largo: quem decide é o agente. "+
				"Afrouxe Candidate em gate.go em vez de tirar o caso de eval/perguntas.jsonl.", c.Utterance, c.Why)
		}
	}
}

type scripted map[string]string

func (s scripted) Name() string { return "roteiro" }

func (s scripted) Ask(_ context.Context, p agent.Prompt) (string, error) {
	for utterance, reply := range s {
		if strings.Contains(p.User, "Última fala de Outros: \""+utterance) {
			return reply, nil
		}
	}
	return "SEM PERGUNTA", nil
}

func TestEvaluateScoresTheAgentsVerdicts(t *testing.T) {
	cases := []EvalCase{
		{Utterance: "Qual o prazo?", Want: WantAnswer},
		{Utterance: "nesse fluxo?", Want: WantAnswer},
		{Utterance: "Como?", Want: WantIgnore},
		{Utterance: "Tá me ouvindo?", Want: WantIgnore},
		{Utterance: "Hoje está calor.", Want: WantIgnore},
	}
	ag := scripted{"Qual o prazo?": "PERGUNTA: Qual o prazo do projeto?\n- sexta", "Tá me ouvindo?": "- sim"}
	r := Evaluate(context.Background(), clock.NewFake(time.Unix(0, 0)), ag, Meeting, cases, 3)
	if r.Recall() != 0.5 || r.Precision() != 0.5 {
		t.Fatalf("recall=%v precisão=%v", r.Recall(), r.Precision())
	}
	if !r.Outcomes[0].Right() || r.Outcomes[0].Question != "Qual o prazo do projeto?" || r.Outcomes[4].Gate {
		t.Fatalf("outcomes=%+v", r.Outcomes)
	}
}
