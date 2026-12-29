package assist

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"soprin/internal/core/events"
)

func TestOldLinesAreFoldedIntoASummaryTheAgentKeepsSeeing(t *testing.T) {
	ag := &fakeAgent{}
	a, out := newTest(Config{History: 4, SummaryEvery: 3}, ag)
	for i := 1; i <= 7; i++ {
		say(a, events.Me, fmt.Sprintf("fala %d", i))
	}
	if err := a.Flush(context.Background()); err != nil {
		t.Fatal(err)
	}
	ups := out.of(events.TypeSummary)
	if len(ups) != 1 || ups[0].Summary.Lines != 3 || a.Summary() == "" {
		t.Fatalf("queria um resumo das 3 falas que saíram da janela: %+v", ups)
	}
	if !strings.Contains(ag.prompts[0].User, "fala 1") || strings.Contains(ag.prompts[0].User, "fala 4") {
		t.Errorf("o resumo devia levar só as falas que saíram da janela:\n%s", ag.prompts[0].User)
	}
	if _, err := a.Ask(context.Background(), "do que falamos?"); err != nil {
		t.Fatal(err)
	}
	last := ag.prompts[len(ag.prompts)-1].User
	if !strings.Contains(last, "Resumo do começo da reunião") || !strings.Contains(last, a.Summary()) {
		t.Errorf("a resposta não viu o resumo:\n%s", last)
	}
}

func TestAFailedSummaryKeepsTheLinesForTheNextTry(t *testing.T) {
	ag := &fakeAgent{err: errors.New("fora do ar")}
	a, out := newTest(Config{History: 2, SummaryEvery: 2}, ag)
	for i := 1; i <= 4; i++ {
		say(a, events.Me, fmt.Sprintf("fala %d", i))
	}
	_ = a.Flush(context.Background())
	ag.mu.Lock()
	ag.err = nil
	ag.mu.Unlock()
	say(a, events.Me, "fala 5")
	_ = a.Flush(context.Background())
	ups := out.of(events.TypeSummary)
	if len(ups) != 1 || ups[0].Summary.Lines != 3 {
		t.Fatalf("as falas 1 e 2 sumiram depois da falha: %+v", ups)
	}
	last := ag.prompts[len(ag.prompts)-1].User
	if !strings.Contains(last, "fala 1") || !strings.Contains(last, "fala 3") {
		t.Errorf("o novo resumo devia levar as falas da tentativa que falhou:\n%s", last)
	}
}

func TestNotesFollowTheTemplateAndTheMeetingContext(t *testing.T) {
	tpl, err := FindTemplate(BuiltinTemplates(), "daily")
	if err != nil {
		t.Fatal(err)
	}
	p := NotesPrompt(Meeting, tpl, About{Meeting: "Time de pagamentos"}, "Daily", []Line{{Speaker: events.Others, Text: "fiz o deploy"}})
	for _, want := range []string{"## Bloqueios", "[Outros] fiz o deploy", "Reunião: Daily"} {
		if !strings.Contains(p.User, want) {
			t.Errorf("o pedido de notas não tem %q", want)
		}
	}
	if !strings.Contains(p.System, "Time de pagamentos") {
		t.Errorf("o contexto da reunião não chegou às notas: %s", p.System)
	}
	if _, err := FindTemplate(BuiltinTemplates(), "nao-existe"); err == nil || !strings.Contains(err.Error(), "geral") {
		t.Errorf("o erro devia listar os modelos: %v", err)
	}
	if _, err := WriteNotes(context.Background(), &fakeAgent{}, Meeting, tpl, About{}, "x", nil); err == nil {
		t.Error("sem falas não há o que anotar")
	}
	if DefaultTemplateFor(Interview) != "entrevista" || DefaultTemplateFor(Meeting) != DefaultTemplate {
		t.Error("o modelo padrão devia seguir o modo")
	}
}

func TestHistoryPromptLeavesTheOldestOutWhenItIsTooLong(t *testing.T) {
	big := strings.Repeat("x", historyBudget-5)
	p := HistoryPrompt("quando?", []Record{{Title: "Nova", When: "27/12", Text: big}, {Title: "Velha", When: "01/12", Text: "combinamos"}})
	if !strings.Contains(p.User, "### Nova (27/12)") || strings.Contains(p.User, "Velha") || !strings.HasSuffix(p.User, "Pergunta: quando?") {
		t.Errorf("queria só a mais recente e a pergunta no fim")
	}
}
