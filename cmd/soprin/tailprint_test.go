package main

import (
	"strings"
	"testing"
	"time"

	"soprin/internal/core/events"
)

var at = time.Unix(0, 0)

func utt(sp events.Speaker, start time.Duration, text string) events.Event {
	return events.NewUtterance(at, start, sp, start, start+time.Second, text, "x.wav", 0)
}

func TestQuestionIsPrintedOnceAndMarked(t *testing.T) {
	var b strings.Builder
	p := &tailPrinter{w: &b}
	p.Event(utt(events.Others, 250*time.Second, "Primeiro, você tá mutada, tá?"))
	p.Event(events.QuestionDetected(at, 251*time.Second, events.Question{ID: 2, Speaker: events.Others, Text: "Primeiro, você tá mutada, tá?"}))
	p.Event(events.NewAnswer(at, 254*time.Second, events.Answer{QuestionID: 2, Question: "Primeiro, você tá mutada, tá?",
		Text: "- **Opa, já desmutei.**\n- Pode falar.", Agent: "claude", LatencyMS: 3100}))

	want := "[4m10s] ? Outros: Primeiro, você tá mutada, tá?\n" +
		"  ╭─ claude · 3.1s · \"Primeiro, você tá mutada, tá?\"\n" +
		"  │ - Opa, já desmutei.\n" +
		"  │ - Pode falar.\n" +
		"  ╰─\n"
	if b.String() != want {
		t.Fatalf("saiu:\n%s\nquero:\n%s", b.String(), want)
	}
}

func TestHeldUtteranceIsFlushedWhenNoQuestionComes(t *testing.T) {
	var b strings.Builder
	p := &tailPrinter{w: &b}
	p.Event(utt(events.Others, 10*time.Second, "Hoje acordei com calor."))
	p.Idle()
	if b.Len() != 0 {
		t.Fatal("soltou cedo demais: a pergunta pode estar vindo")
	}
	p.Idle()
	if !strings.Contains(b.String(), "Outros: Hoje acordei com calor.") {
		t.Fatalf("fala presa: %q", b.String())
	}

	b.Reset()
	p.Event(utt(events.Others, 20*time.Second, "Primeira."))
	p.Event(utt(events.Me, 21*time.Second, "Segunda."))
	if b.String() != "[20s] Outros: Primeira.\n[21s] Você: Segunda.\n" {
		t.Fatalf("ordem errada: %q", b.String())
	}
}

func TestAQuestionConfirmedLateOrDismissedPrintsNoExtraLine(t *testing.T) {
	var b strings.Builder
	p := &tailPrinter{w: &b}
	q := events.Question{ID: 1, Speaker: events.Others, Text: "Como?"}
	p.Event(utt(events.Others, 5*time.Second, "Como?"))
	p.Idle()
	p.Idle()
	p.Event(events.AssistStart(at, 6*time.Second, q))
	p.Event(events.AssistDismissed(at, 8*time.Second, q))
	p.Event(events.QuestionDetected(at, 8*time.Second, q))
	if b.String() != "[5s] Outros: Como?\n" {
		t.Fatalf("saiu %q", b.String())
	}
}

func TestBoldAndColor(t *testing.T) {
	var b strings.Builder
	p := &tailPrinter{w: &b, color: true}
	p.Event(events.NewAnswer(at, 0, events.Answer{Question: "resume", Text: "use **id único**", Agent: "claude"}))
	out := b.String()
	if !strings.Contains(out, "\x1b[1mid único\x1b[0m") || strings.Contains(out, "**") {
		t.Fatalf("negrito não renderizado: %q", out)
	}
	if !strings.Contains(out, "você perguntou \"resume\"") {
		t.Fatalf("pergunta livre sem título: %q", out)
	}
}

func TestTailPrintsAQuestionOnceEvenWhenTheAssistantStarts(t *testing.T) {
	var out strings.Builder
	p := &tailPrinter{w: &out}
	at := time.Unix(0, 0)
	q := events.Question{ID: 1, Speaker: events.Others, Text: "Qual o prazo?"}
	p.Event(events.NewUtterance(at, 0, events.Others, 0, time.Second, "Qual o prazo?", "c", 0))
	p.Event(events.QuestionDetected(at, time.Second, q))
	p.Event(events.AssistStart(at, time.Second, q))
	p.flush()
	if n := strings.Count(out.String(), "Qual o prazo?"); n != 1 {
		t.Fatalf("a pergunta saiu %d vezes:\n%s", n, out.String())
	}
}
