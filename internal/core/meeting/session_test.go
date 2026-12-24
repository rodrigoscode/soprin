package meeting

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"soprinho/internal/clock"
	"soprinho/internal/core/audio"
	"soprinho/internal/core/events"
	"soprinho/internal/core/transcriber"
	"soprinho/internal/core/vad"
)

type scripted []struct {
	amp int16
	d   time.Duration
}

func (s scripted) Stream(ctx context.Context, out chan<- audio.Frame) error {
	for _, seg := range s {
		for n := seg.d / audio.FrameDuration; n > 0; n-- {
			f := make(audio.Frame, audio.FrameSamples)
			for i := range f {
				f[i] = seg.amp
			}
			select {
			case out <- f:
			case <-ctx.Done():
				return ctx.Err()
			}
		}
	}
	return nil
}

type memStore struct {
	mu     sync.Mutex
	events []events.Event
	status []events.Status
	chunks map[string]int
}

func (m *memStore) Emit(e events.Event) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.events = append(m.events, e)
	return nil
}

func (m *memStore) SaveChunk(sp events.Speaker, idx int, s []int16) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	p := fmt.Sprintf("/x/%s-%04d.wav", sp, idx)
	m.chunks[p] = len(s)
	return p, nil
}

func (m *memStore) AppendRaw(events.Speaker, audio.Frame) error { return nil }

func (m *memStore) WriteStatus(st events.Status) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.status = append(m.status, st)
	return nil
}

type fakeTr struct{}

func (fakeTr) Transcribe(_ context.Context, p string) (transcriber.Result, error) {
	if strings.Contains(p, "outros-0002") {
		return transcriber.Result{}, fmt.Errorf("falhou")
	}
	return transcriber.Result{Text: "texto de " + p}, nil
}

type listener struct {
	mu      sync.Mutex
	seen    []events.Type
	flushAt int
	levels  int
}

func (l *listener) OnEvent(e events.Event) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if e.Type == events.TypeLevel {
		l.levels++
		return
	}
	l.seen = append(l.seen, e.Type)
}

func (l *listener) Flush(context.Context) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.flushAt = len(l.seen)
	return nil
}

func TestListenerSeesEventsAndFlushesBeforeStop(t *testing.T) {
	speech := scripted{{5000, 2 * time.Second}, {10, time.Second}}
	l := &listener{}
	s := New(Config{Title: "t", Dir: "/x", VAD: vad.DefaultConfig(), Listeners: []Listener{l}},
		clock.NewFake(time.Unix(0, 0)), &memStore{chunks: map[string]int{}}, fakeTr{},
		[]Track{{events.Others, speech}})
	if err := s.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	want := []events.Type{events.TypeMeetingStart, events.TypeUtterance, events.TypeMeetingStop}
	if fmt.Sprint(l.seen) != fmt.Sprint(want) {
		t.Fatalf("viu %v, quero %v", l.seen, want)
	}
	if l.flushAt != 2 {
		t.Fatalf("Flush depois de %d eventos, quero 2 (antes do meeting.stop)", l.flushAt)
	}
	if l.levels == 0 {
		t.Fatal("o listener tem que receber os níveis de áudio")
	}
	if st := s.Status(); st.Recording {
		t.Fatal("Status() ainda diz gravando depois do Run")
	}
}

func TestSessionTranscribesBothTracks(t *testing.T) {
	silence, speech := int16(10), int16(5000)
	me := scripted{{silence, time.Second}, {speech, 2 * time.Second}, {silence, 2 * time.Second}}
	others := scripted{{speech, 2 * time.Second}, {silence, time.Second}, {speech, 2 * time.Second}, {silence, time.Second}}

	st := &memStore{chunks: map[string]int{}}
	s := New(Config{Title: "t", Dir: "/x", VAD: vad.DefaultConfig()},
		clock.NewFake(time.Unix(0, 0)), st, fakeTr{},
		[]Track{{events.Me, me}, {events.Others, others}})
	if err := s.Run(context.Background()); err != nil {
		t.Fatal(err)
	}

	var utt, chunkErr int
	for _, e := range st.events {
		switch e.Type {
		case events.TypeUtterance:
			utt++
		case events.TypeChunkError:
			chunkErr++
		}
	}
	if utt != 2 || chunkErr != 1 {
		t.Fatalf("utterances=%d erros=%d, quero 2 e 1", utt, chunkErr)
	}
	if st.events[0].Type != events.TypeMeetingStart || st.events[len(st.events)-1].Type != events.TypeMeetingStop {
		t.Fatal("tem que começar com meeting.start e terminar com meeting.stop")
	}
	last := st.status[len(st.status)-1]
	if last.Recording || last.Pending != 0 || last.Lines != 2 {
		t.Fatalf("status final errado: %+v", last)
	}
}
