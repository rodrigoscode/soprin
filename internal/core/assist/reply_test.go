package assist

import (
	"strings"
	"testing"
)

func TestReadReply(t *testing.T) {
	cases := []struct {
		name string
		t    Trigger
		raw  string
		want Reply
	}{
		{"ignorada", Heard, "SEM PERGUNTA", Reply{}},
		{"ignorada com markdown e ponto", Heard, " **Sem pergunta.** ", Reply{}},
		{"confirmada e reescrita", Heard, "PERGUNTA: Como garantir idempotência no fluxo de pagamento?\n- use **id único**",
			Reply{Relevant: true, Question: "Como garantir idempotência no fluxo de pagamento?", Answer: "- use **id único**"}},
		{"marca sem texto fica com a original", Heard, "pergunta:\n- sim", Reply{Relevant: true, Question: "nesse fluxo?", Answer: "- sim"}},
		{"fora do formato não perde a resposta", Heard, "- sexta", Reply{Relevant: true, Question: "nesse fluxo?", Answer: "- sexta"}},
		{"confirmada sem resposta", Heard, "PERGUNTA: Qual?", Reply{Relevant: true, Question: "Qual?"}},
		{"escolhida pelo usuário nunca é ignorada", Picked, "SEM PERGUNTA", Reply{Relevant: true, Question: "nesse fluxo?", Answer: "SEM PERGUNTA"}},
		{"pergunta livre", Asked, " ok ", Reply{Relevant: true, Question: "nesse fluxo?", Answer: "ok"}},
	}
	for _, c := range cases {
		if got := ReadReply(c.t, c.raw, "nesse fluxo?"); got != c.want {
			t.Errorf("%s: got %+v, quero %+v", c.name, got, c.want)
		}
	}
}

func TestTheTriagePromptAsksForTheMarksReadReplyUnderstands(t *testing.T) {
	p := BuildPrompt(Meeting, About{}, nil, Request{Trigger: Heard, Question: "Qual?", Utterance: "Qual?"})
	for _, mark := range []string{markQuestion, markNone} {
		if !strings.Contains(p.User, mark) {
			t.Errorf("o prompt não pede %q, mas ReadReply depende dela", mark)
		}
	}
	for _, tr := range []Trigger{Picked, Asked} {
		p := BuildPrompt(Meeting, About{}, nil, Request{Trigger: tr, Question: "Qual?"})
		if strings.Contains(p.User, markNone) {
			t.Errorf("trigger %d: quem pediu a resposta foi o usuário; o agente não pode recusar", tr)
		}
	}
}
