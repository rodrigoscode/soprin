package assist

import (
	"context"
	"strings"
	"testing"
	"time"

	"soprin/internal/core/events"
)

func sayAs(a *Assistant, person, label, text string) {
	e := events.NewUtterance(time.Unix(0, 0), 0, events.Others, 0, 0, text, "x.wav", 0)
	e.Utterance.Person, e.Utterance.Label = person, label
	a.OnEvent(e)
}

func TestTheAgentSeesWhoSaidEachLineByName(t *testing.T) {
	ag := &fakeAgent{}
	a, out := newTest(Config{Auto: true}, ag)
	sayAs(a, "p1", "Pessoa 1", "Fechamos a migração ontem.")
	a.Rename("p1", "Ana")
	sayAs(a, "p2", "Pessoa 2", "Quanto tempo vai levar o deploy?")
	if err := a.Flush(context.Background()); err != nil {
		t.Fatal(err)
	}
	user := ag.prompts[0].User
	if !strings.Contains(user, "[Ana] Fechamos a migração") || !strings.Contains(user, "[Pessoa 2] Quanto tempo") {
		t.Fatalf("o prompt devia ter os nomes:\n%s", user)
	}
	if q := out.of(events.TypeAnswer); len(q) != 1 {
		t.Fatalf("respostas: %+v", q)
	}
	a.Rename("p1", "")
	a.mu.Lock()
	label := a.history[0].Label
	a.mu.Unlock()
	if label != "Pessoa 1" {
		t.Fatalf("sem nome volta a Pessoa 1, veio %q", label)
	}
}

func TestNamedKeepsLinesWithoutAPerson(t *testing.T) {
	lines := Named([]Line{{Speaker: events.Me, Text: "a"}, {Speaker: events.Others, Person: "p1", Label: "Pessoa 1", Text: "b"}}, map[string]string{"p1": "Ana"})
	if lines[0].Who() != "Você" || lines[1].Who() != "Ana" {
		t.Fatalf("%s / %s", lines[0].Who(), lines[1].Who())
	}
}
