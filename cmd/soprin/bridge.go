package main

/*
#include <stdlib.h>
typedef void (*soprin_event_fn)(void *ctx, const char *json);
static inline void soprin_emit(soprin_event_fn fn, void *ctx, const char *json) { fn(ctx, json); }
*/
import "C"

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"time"
	"unsafe"

	"soprin/internal/adapters/unixsock"
	"soprin/internal/clock"
	"soprin/internal/core/api"
)

var embedded struct {
	mu     sync.Mutex
	h      *host
	serve  server
	cancel context.CancelFunc
}

//export soprin_cli
func soprin_cli(argc C.int, argv **C.char) C.int {
	n := int(argc)
	raw := unsafe.Slice(argv, n)
	args := make([]string, 0, n)
	for _, a := range raw[1:] {
		args = append(args, C.GoString(a))
	}
	return C.int(cli(args))
}

//export soprin_host_ensure
func soprin_host_ensure() C.int {
	embedded.mu.Lock()
	defer embedded.mu.Unlock()
	if embedded.h != nil {
		return 1
	}
	h, s, err := listen()
	switch {
	case errors.Is(err, unixsock.ErrRunning):
		return 0
	case err != nil:
		return -1
	}
	embedded.h, embedded.serve = h, s
	return 1
}

//export soprin_request
func soprin_request(reqJSON *C.char) *C.char {
	var req api.Request
	resp := api.Fail(errors.New("pedido inválido"))
	if json.Unmarshal([]byte(C.GoString(reqJSON)), &req) == nil {
		timeout := 10 * time.Second
		switch req.Cmd {
		case api.CmdAsk, api.CmdStart:
			timeout = 2 * time.Minute
		case api.CmdNotes:
			timeout = notesTimeout + 10*time.Second
		}
		r, err := call(req, timeout)
		resp = r
		if err != nil {
			resp = api.Fail(err)
		}
	}
	b, _ := json.Marshal(resp)
	return C.CString(string(b))
}

//export soprin_free
func soprin_free(p *C.char) { C.free(unsafe.Pointer(p)) }

// SAFETY: fn and ctx come from C++ and stay valid until soprin_shutdown; the
// callback runs on a Go thread, so the receiver must hand the text to its own thread.
//
//export soprin_subscribe
func soprin_subscribe(fn C.soprin_event_fn, ctx unsafe.Pointer) {
	embedded.mu.Lock()
	if embedded.cancel != nil {
		embedded.cancel()
	}
	sctx, cancel := context.WithCancel(context.Background())
	embedded.cancel = cancel
	embedded.mu.Unlock()

	go func() {
		clk := clock.Real{}
		for sctx.Err() == nil {
			ch, err := unixsock.Subscribe(sctx, sockPath())
			if err == nil {
				emitRaw(fn, ctx, `{"type":"soprin.connected"}`)
				for e := range ch {
					b, _ := json.Marshal(e)
					emitRaw(fn, ctx, string(b))
				}
				emitRaw(fn, ctx, `{"type":"soprin.disconnected"}`)
			}
			if clk.Sleep(sctx, time.Second) != nil {
				return
			}
		}
	}()
}

func emitRaw(fn C.soprin_event_fn, ctx unsafe.Pointer, s string) {
	cs := C.CString(s)
	C.soprin_emit(fn, ctx, cs)
	C.free(unsafe.Pointer(cs))
}

//export soprin_shutdown
func soprin_shutdown() C.int {
	embedded.mu.Lock()
	defer embedded.mu.Unlock()
	if embedded.cancel != nil {
		embedded.cancel()
		embedded.cancel = nil
	}
	if embedded.h == nil {
		return 0
	}
	var err error
	if rec := embedded.h.current(); rec != nil {
		embedded.h.Stop()
		err = <-rec.done
	}
	err = errors.Join(err, embedded.serve.stop())
	embedded.h = nil
	if err != nil {
		return 1
	}
	return 0
}
