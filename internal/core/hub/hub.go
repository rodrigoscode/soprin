package hub

import (
	"context"
	"sync"

	"soprinho/internal/core/events"
)

type Hub struct {
	mu   sync.Mutex
	next int
	subs map[int]chan events.Event
}

func New() *Hub { return &Hub{subs: map[int]chan events.Event{}} }

func (h *Hub) Subscribe(buffer int) (<-chan events.Event, func()) {
	h.mu.Lock()
	defer h.mu.Unlock()
	id := h.next
	h.next++
	ch := make(chan events.Event, buffer)
	h.subs[id] = ch
	var once sync.Once
	return ch, func() {
		once.Do(func() {
			h.mu.Lock()
			defer h.mu.Unlock()
			delete(h.subs, id)
			close(ch)
		})
	}
}

// WHY: a slow subscriber (a frozen GUI) must never stall recording, so a full
// channel drops the event; subscribers resync with a status request.
func (h *Hub) Publish(e events.Event) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, ch := range h.subs {
		select {
		case ch <- e:
		default:
		}
	}
}

func (h *Hub) OnEvent(e events.Event)      { h.Publish(e) }
func (h *Hub) Flush(context.Context) error { return nil }
func (h *Hub) Emit(e events.Event) error   { h.Publish(e); return nil }
