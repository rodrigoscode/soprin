package hub

import (
	"testing"
	"time"

	"soprinho/internal/core/events"
)

func ev(t events.Type) events.Event { return events.Event{Type: t, At: time.Unix(0, 0)} }

func TestFanOutAndCancel(t *testing.T) {
	h := New()
	a, cancelA := h.Subscribe(4)
	b, cancelB := h.Subscribe(4)
	h.Publish(ev(events.TypeMeetingStart))
	if (<-a).Type != events.TypeMeetingStart || (<-b).Type != events.TypeMeetingStart {
		t.Fatal("os dois inscritos tinham que receber")
	}
	cancelA()
	cancelA()
	if _, open := <-a; open {
		t.Fatal("cancelar tem que fechar o canal")
	}
	h.Publish(ev(events.TypeUtterance))
	if (<-b).Type != events.TypeUtterance {
		t.Fatal("o outro inscrito continua recebendo")
	}
	cancelB()
}

func TestSlowSubscriberNeverBlocks(t *testing.T) {
	h := New()
	_, cancel := h.Subscribe(1)
	defer cancel()
	done := make(chan struct{})
	go func() {
		for range 100 {
			h.Publish(ev(events.TypeLevel))
		}
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Publish travou num inscrito lento")
	}
}
