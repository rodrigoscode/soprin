package unixsock

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"soprinho/internal/core/api"
	"soprinho/internal/core/events"
	"soprinho/internal/core/hub"
)

func TestRoundTripAndSingleInstance(t *testing.T) {
	path := filepath.Join(t.TempDir(), "soprinho.sock")
	l, err := Listen(path)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error)
	go func() {
		done <- Serve(ctx, l, func(_ context.Context, r api.Request) api.Response {
			if r.Cmd == api.CmdStatus {
				return api.Response{OK: true, Status: &events.Status{Title: "daily"}}
			}
			return api.Fail(errors.New("nope"))
		}, nil)
	}()

	r, err := Call(context.Background(), path, api.Request{Cmd: api.CmdStatus})
	if err != nil || r.Status.Title != "daily" {
		t.Fatalf("r=%+v err=%v", r, err)
	}
	if _, err := Call(context.Background(), path, api.Request{Cmd: "x"}); err == nil || err.Error() != "nope" {
		t.Fatalf("erro do servidor tem que virar erro no cliente: %v", err)
	}
	if _, err := Listen(path); !errors.Is(err, ErrRunning) {
		t.Fatalf("segundo soprinho devia receber ErrRunning, veio %v", err)
	}

	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if _, err := Call(context.Background(), path, api.Request{Cmd: api.CmdStatus}); !errors.Is(err, ErrNotRunning) {
		t.Fatalf("depois de parar: %v", err)
	}
}

func TestStaleSocketIsReplaced(t *testing.T) {
	path := filepath.Join(t.TempDir(), "soprinho.sock")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	l, err := Listen(path)
	if err != nil {
		t.Fatal(err)
	}
	_ = l.Close()
}

func TestSubscribeStreamsEvents(t *testing.T) {
	path := filepath.Join(t.TempDir(), "soprinho.sock")
	l, err := Listen(path)
	if err != nil {
		t.Fatal(err)
	}
	h := hub.New()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error)
	go func() {
		done <- Serve(ctx, l, func(context.Context, api.Request) api.Response { return api.Response{OK: true} },
			func() (<-chan events.Event, func()) { return h.Subscribe(16) })
	}()

	cctx, ccancel := context.WithCancel(context.Background())
	ch, err := Subscribe(cctx, path)
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.After(2 * time.Second)
	for got := false; !got; {
		h.Publish(events.MeetingStart(time.Unix(0, 0), "daily", "/d"))
		select {
		case e := <-ch:
			got = e.Type == events.TypeMeetingStart && e.Meeting.Title == "daily"
		case <-time.After(20 * time.Millisecond):
		case <-deadline:
			t.Fatal("o evento não chegou pelo socket")
		}
	}
	ccancel()
	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}
