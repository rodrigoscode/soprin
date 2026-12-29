package meeting

import (
	"context"
	"errors"
	"strconv"

	"soprin/internal/core/events"
	"soprin/internal/core/live"
)

func (s *Session) runLive(ctx context.Context) {
	batches := make(chan live.Batch, 256)
	runErr := make(chan error, 1)
	go func() {
		runErr <- s.cfg.Live.Run(ctx, s.cfg.Title, batches)
		close(batches)
	}()
	asm := live.NewAssembler()
	people := map[int]string{}
	for b := range batches {
		for _, l := range asm.Push(b) {
			s.liveLine(l, people)
		}
	}
	for _, l := range asm.Flush() {
		s.liveLine(l, people)
	}
	if err := <-runErr; err != nil && !errors.Is(err, context.Canceled) {
		s.fail(err)
		s.emit(events.ChunkError(s.clk.Now(), s.since(), "", err))
	}
}

func (s *Session) liveLine(l live.Line, people map[int]string) {
	person := ""
	if l.Speaker == events.Others {
		person = people[l.Voice]
		if person == "" && l.Text != "" {
			person = "p" + strconv.Itoa(len(people)+1)
			people[l.Voice] = person
		}
	}
	if !l.Final {
		e := events.PartialUtterance(s.clk.Now(), s.since(), l.Speaker, l.Start, l.End, l.Text)
		if person != "" {
			e.Utterance.Person, e.Utterance.Label = person, "Pessoa "+person[1:]
		}
		s.notify(e)
		return
	}
	e := events.NewUtterance(s.clk.Now(), s.since(), l.Speaker, l.Start, l.End, l.Text, "", 0)
	if person != "" {
		e.Utterance.Person, e.Utterance.Label = person, "Pessoa "+person[1:]
	}
	s.mu.Lock()
	s.lines++
	s.last = append(s.last, events.Line{Speaker: l.Speaker, Person: e.Utterance.Person, Label: e.Utterance.Label, Text: l.Text})
	if len(s.last) > 5 {
		s.last = s.last[len(s.last)-5:]
	}
	s.mu.Unlock()
	s.emit(e)
}
