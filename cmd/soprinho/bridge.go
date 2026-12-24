package main

/*
#include <stdlib.h>
typedef void (*soprinho_event_fn)(void *ctx, const char *json);
static inline void soprinho_emit(soprinho_event_fn fn, void *ctx, const char *json) { fn(ctx, json); }
*/
import "C"

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"time"
	"unsafe"

	"soprinho/internal/adapters/unixsock"
	"soprinho/internal/clock"
	"soprinho/internal/core/api"
)

var embedded struct {
	mu     sync.Mutex
	h      *host
	serve  server
	cancel context.CancelFunc
}

//export soprinho_cli
func soprinho_cli(argc C.int, argv **C.char) C.int {
	n := int(argc)
	raw := unsafe.Slice(argv, n)
	args := make([]string, 0, n)
	for _, a := range raw[1:] {
		args = append(args, C.GoString(a))
	}
	return C.int(cli(args))
}

//export soprinho_host_ensure
func soprinho_host_ensure() C.int {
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

//export soprinho_request
func soprinho_request(reqJSON *C.char) *C.char {
	var req api.Request
	resp := api.Fail(errors.New("pedido inválido"))
	if json.Unmarshal([]byte(C.GoString(reqJSON)), &req) == nil {
		timeout := 10 * time.Second
		if req.Cmd == api.CmdAsk || req.Cmd == api.CmdStart {
			timeout = 2 * time.Minute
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

//export soprinho_free
func soprinho_free(p *C.char) { C.free(unsafe.Pointer(p)) }

// SAFETY: fn and ctx come from C++ and stay valid until soprinho_shutdown; the
// callback runs on a Go thread, so the receiver must hand the text to its own thread.
//
//export soprinho_subscribe
func soprinho_subscribe(fn C.soprinho_event_fn, ctx unsafe.Pointer) {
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
				emitRaw(fn, ctx, `{"type":"soprinho.connected"}`)
				for e := range ch {
					b, _ := json.Marshal(e)
					emitRaw(fn, ctx, string(b))
				}
				emitRaw(fn, ctx, `{"type":"soprinho.disconnected"}`)
			}
			if clk.Sleep(sctx, time.Second) != nil {
				return
			}
		}
	}()
}

func emitRaw(fn C.soprinho_event_fn, ctx unsafe.Pointer, s string) {
	cs := C.CString(s)
	C.soprinho_emit(fn, ctx, cs)
	C.free(unsafe.Pointer(cs))
}

//export soprinho_shutdown
func soprinho_shutdown() C.int {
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
