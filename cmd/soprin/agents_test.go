package main

import (
	"bytes"
	"strings"
	"testing"

	"soprin/internal/core/agent"
)

func TestEveryAgentRecommendsAFastModel(t *testing.T) {
	for _, name := range agentNames {
		p, err := provider(name, "")
		if err != nil {
			t.Fatal(err)
		}
		ms := p.Models()
		rec := 0
		for _, m := range ms {
			if m.ID == "" || m.Label == "" || speedLabels[m.Speed] == "" {
				t.Errorf("%s: modelo incompleto %+v", name, m)
			}
			if m.Recommended {
				rec++
				if m.Speed != agent.SpeedFast {
					t.Errorf("%s: o recomendado para tempo real tem que ser rápido: %+v", name, m)
				}
			}
		}
		if rec != 1 {
			t.Errorf("%s: precisa de exatamente um modelo recomendado, tem %d", name, rec)
		}
	}
}

func TestPrintModelsMarksTheRecommended(t *testing.T) {
	var out bytes.Buffer
	if err := printModels(&out, []string{"claude"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "★ haiku") || !strings.Contains(out.String(), "rápido") {
		t.Fatalf("saída: %q", out.String())
	}
	if err := printModels(&out, []string{"gemini"}); err == nil {
		t.Fatal("agente desconhecido devia falhar")
	}
}
