package meeting

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"soprin/internal/clock"
	"soprin/internal/core/events"
	"soprin/internal/core/live"
)

type fakeLive struct {
	title   string
	batches []live.Batch
	err     error
}

func (f *fakeLive) Run(ctx context.Context, title string, out chan<- live.Batch) error {
	f.title = title
	for _, b := range f.batches {
		select {
		case out <- b:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return f.err
}

type typeLog struct {
	listener
	partials []string
}

func (l *typeLog) OnEvent(e events.Event) {
	if e.Type == events.TypePartial {
		l.mu.Lock()
		l.partials = append(l.partials, e.Utterance.Person+":"+e.Utterance.Text)
		l.mu.Unlock()
	}
	l.listener.OnEvent(e)
}

func TestMotorAoVivoMandaPalavrasEFalasProntas(t *testing.T) {
	fl := &fakeLive{batches: []live.Batch{
		{Speaker: events.Others, Tokens: []live.Token{{Text: "Qual", Voice: 1001}}},
		{Speaker: events.Others, Tokens: []live.Token{{Text: "Qual", Final: true, Voice: 1001}, {Text: " o prazo?", Final: true, End: true, Voice: 1001}}},
		{Speaker: events.Me, Tokens: []live.Token{{Text: "Sexta.", Final: true, End: true, Voice: 1}}},
		{Speaker: events.Others, Tokens: []live.Token{{Text: "Ok", Final: true, Voice: 1002}}},
	}}
	st := &memStore{chunks: map[string]int{}}
	l := &typeLog{}
	s := New(Config{Title: "Daily", Dir: "/x", Live: fl, Listeners: []Listener{l}}, clock.NewFake(time.Unix(0, 0)), st, nil, nil)
	if err := s.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	if fl.title != "Daily" {
		t.Fatalf("o motor recebeu o título %q", fl.title)
	}
	var said []string
	for _, e := range st.events {
		if e.Type == events.TypePartial {
			t.Fatal("linha parcial não vai para o events.jsonl")
		}
		if e.Type == events.TypeUtterance {
			said = append(said, e.Utterance.Label+": "+e.Utterance.Text)
		}
	}
	want := "Pessoa 1: Qual o prazo?|Você: Sexta.|Pessoa 2: Ok"
	if got := strings.Join(said, "|"); got != want {
		t.Fatalf("falas %q, quero %q", got, want)
	}
	if got := strings.Join(l.partials, "|"); got != "p1:Qual|p2:Ok" {
		t.Fatalf("parciais %q", got)
	}
	if last := st.status[len(st.status)-1]; last.Lines != 3 || last.Recording {
		t.Fatalf("status final errado: %+v", last)
	}
}

func TestErroDoMotorAoVivoApareceNaReuniao(t *testing.T) {
	st := &memStore{chunks: map[string]int{}}
	s := New(Config{Title: "t", Dir: "/x", Live: &fakeLive{err: errors.New("o Flow fechou")}}, clock.NewFake(time.Unix(0, 0)), st, nil, nil)
	if err := s.Run(context.Background()); err == nil || !strings.Contains(err.Error(), "o Flow fechou") {
		t.Fatalf("erro %v", err)
	}
	var chunkErr bool
	for _, e := range st.events {
		chunkErr = chunkErr || e.Type == events.TypeChunkError
	}
	if !chunkErr {
		t.Fatal("o erro tem que aparecer como chunk.error para a janela mostrar")
	}
}
