package main

import (
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"

	"soprinho/internal/core/events"
)

type tailPrinter struct {
	w     io.Writer
	color bool

	held      *events.Utterance
	idleTicks int
	err       error
}

func (p *tailPrinter) printf(format string, args ...any) {
	if p.err == nil {
		_, p.err = fmt.Fprintf(p.w, format, args...)
	}
}

func (p *tailPrinter) Event(e events.Event) {
	if e.Type == events.TypeAssistStart {
		return
	}
	if e.Question != nil && p.held != nil && p.held.Speaker == e.Question.Speaker {
		p.printUtterance(*p.held, true)
		p.held = nil
		return
	}
	p.flush()
	switch {
	case e.Utterance != nil:
		// WHY: question.detected arrives right after its utterance; holding the line
		// lets it be printed once, already marked, instead of twice.
		if e.Utterance.Speaker == events.Others {
			u := *e.Utterance
			p.held, p.idleTicks = &u, 0
			return
		}
		p.printUtterance(*e.Utterance, false)
	case e.Question != nil:
		p.printf("[%s] ? %s: %s\n", stamp(e.T), e.Question.Label, e.Question.Text)
	case e.Answer != nil:
		p.printAnswer(*e.Answer)
	case e.Type == events.TypeAssistError:
		p.printf("  ✗ assistente: %s\n", e.Error.Message)
	}
}

func (p *tailPrinter) Idle() {
	if p.held == nil {
		return
	}
	if p.idleTicks++; p.idleTicks >= 2 {
		p.flush()
	}
}

func (p *tailPrinter) flush() {
	if p.held != nil {
		p.printUtterance(*p.held, false)
		p.held = nil
	}
}

func (p *tailPrinter) printUtterance(u events.Utterance, question bool) {
	mark := ""
	if question {
		mark = p.style("33", "? ")
	}
	p.printf("[%s] %s%s: %s\n", stamp(u.Start), mark, u.Label, u.Text)
}

func (p *tailPrinter) printAnswer(a events.Answer) {
	about := fmt.Sprintf("%q", shorten(a.Question, 60))
	if a.QuestionID == 0 {
		about = "você perguntou " + about
	}
	p.printf("  %s %s · %.1fs · %s\n", p.style("33", "╭─"), a.Agent, float64(a.LatencyMS)/1000, about)
	for _, l := range strings.Split(a.Text, "\n") {
		p.printf("  %s %s\n", p.style("33", "│"), p.markdown(l))
	}
	p.printf("  %s\n", p.style("33", "╰─"))
}

var bold = regexp.MustCompile(`\*\*(.+?)\*\*`)

func (p *tailPrinter) markdown(s string) string {
	if p.color {
		return bold.ReplaceAllString(s, "\x1b[1m$1\x1b[0m")
	}
	return bold.ReplaceAllString(s, "$1")
}

func (p *tailPrinter) style(code, s string) string {
	if !p.color {
		return s
	}
	return "\x1b[" + code + "m" + s + "\x1b[0m"
}

func stamp(sec float64) string {
	return time.Duration(sec * float64(time.Second)).Truncate(time.Second).String()
}

func shorten(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}
