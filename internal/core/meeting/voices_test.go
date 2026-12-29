package meeting

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"soprin/internal/clock"
	"soprin/internal/core/events"
	"soprin/internal/core/transcriber"
	"soprin/internal/core/vad"
	"soprin/internal/core/voice"
)

type fakeVoices func(ctx context.Context) (voice.Person, error)

func (f fakeVoices) Identify(ctx context.Context, _ []int16) (voice.Person, error) { return f(ctx) }

type othersWaitTr struct{ ready <-chan struct{} }

func (w othersWaitTr) Transcribe(_ context.Context, p string) (transcriber.Result, error) {
	if w.ready != nil && strings.Contains(p, "outros") {
		<-w.ready
	}
	return transcriber.Result{Text: "oi"}, nil
}

func runWithVoices(t *testing.T, v Voices, waitForVoice bool) []events.Event {
	t.Helper()
	st := &memStore{chunks: map[string]int{}}
	others := scripted{{5000, 2 * time.Second}, {10, time.Second}, {5000, 2 * time.Second}, {10, time.Second}}
	me := scripted{{5000, 2 * time.Second}, {10, time.Second}}
	tr := othersWaitTr{}
	s := New(Config{Title: "t", Dir: "/x", VAD: vad.DefaultConfig(), Voices: v},
		clock.NewFake(time.Unix(0, 0)), st, tr, []Track{{events.Others, others}, {events.Me, me}})
	if waitForVoice {
		ready := make(chan struct{}, 8)
		s.tr = othersWaitTr{ready: ready}
		s.identified = func() { ready <- struct{}{} }
	}
	if err := s.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	return st.events
}

func utterances(evs []events.Event) (me, others []events.Utterance) {
	for _, e := range evs {
		if u := e.Utterance; u != nil {
			if u.Speaker == events.Me {
				me = append(me, *u)
			} else {
				others = append(others, *u)
			}
		}
	}
	return me, others
}

func TestTheVoiceTellsWhoSaidTheLine(t *testing.T) {
	evs := runWithVoices(t, fakeVoices(func(context.Context) (voice.Person, error) {
		return voice.Person{ID: "p1", Name: "Ana"}, nil
	}), true)
	me, others := utterances(evs)
	if len(others) != 2 || len(me) != 1 {
		t.Fatalf("%d de Outros e %d minhas, quero 2 e 1", len(others), len(me))
	}
	for _, u := range others {
		if u.Person != "p1" || u.Label != "Ana" {
			t.Errorf("fala de Outros sem a pessoa: %+v", u)
		}
	}
	if me[0].Person != "" || me[0].Label != "Você" {
		t.Errorf("a voz só separa Outros: %+v", me[0])
	}
}

func TestALineNeverWaitsForTheVoice(t *testing.T) {
	evs := runWithVoices(t, fakeVoices(func(ctx context.Context) (voice.Person, error) {
		<-ctx.Done()
		return voice.Person{}, ctx.Err()
	}), false)
	for _, e := range evs {
		if e.Type == events.TypeChunkError {
			t.Fatalf("voz que não chegou a tempo não é erro: %+v", e.Error)
		}
	}
	_, others := utterances(evs)
	if len(others) != 2 {
		t.Fatalf("%d falas de Outros, quero 2", len(others))
	}
	for _, u := range others {
		if u.Person != "" || u.Label != "Outros" {
			t.Errorf("sem a voz, a fala fica como Outros: %+v", u)
		}
	}
}

func TestAFailingVoiceModelIsReportedOnce(t *testing.T) {
	evs := runWithVoices(t, fakeVoices(func(context.Context) (voice.Person, error) {
		return voice.Person{}, errors.New("modelo quebrado")
	}), true)
	var errs int
	for _, e := range evs {
		if e.Type == events.TypeChunkError {
			errs++
			if !strings.Contains(e.Error.Message, "modelo quebrado") {
				t.Errorf("erro sem a causa: %s", e.Error.Message)
			}
		}
	}
	if _, others := utterances(evs); errs != 1 || len(others) != 2 {
		t.Fatalf("%d erros e %d falas, quero 1 erro e as 2 falas", errs, len(others))
	}
}
