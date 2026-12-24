package unixsock

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"sync"

	"soprinho/internal/core/api"
	"soprinho/internal/core/events"
)

var (
	ErrRunning    = errors.New("já tem uma reunião gravando; use soprinho stop")
	ErrNotRunning = errors.New("nenhuma reunião gravando")
)

type Handler func(context.Context, api.Request) api.Response

type Subscriber func() (<-chan events.Event, func())

func Listen(path string) (net.Listener, error) {
	if c, err := net.Dial("unix", path); err == nil {
		_ = c.Close()
		return nil, ErrRunning
	}
	// WHY: a process that died leaves the socket file behind, and listening on an existing path fails.
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	return net.Listen("unix", path)
}

func Serve(ctx context.Context, l net.Listener, h Handler, sub Subscriber) error {
	go func() {
		<-ctx.Done()
		_ = l.Close()
	}()
	var wg sync.WaitGroup
	defer wg.Wait()
	for {
		conn, err := l.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { _ = conn.Close() }()
			var req api.Request
			var resp api.Response
			if err := json.NewDecoder(conn).Decode(&req); err != nil {
				resp = api.Fail(fmt.Errorf("pedido inválido: %w", err))
			} else if req.Cmd == api.CmdSubscribe && sub != nil {
				stream(ctx, conn, sub)
				return
			} else {
				resp = h(ctx, req)
			}
			_ = json.NewEncoder(conn).Encode(resp)
		}()
	}
}

func Call(ctx context.Context, path string, req api.Request) (api.Response, error) {
	var d net.Dialer
	conn, err := d.DialContext(ctx, "unix", path)
	if err != nil {
		return api.Response{}, ErrNotRunning
	}
	defer func() { _ = conn.Close() }()
	if dl, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(dl)
	}
	req.V = api.Version
	if err := json.NewEncoder(conn).Encode(req); err != nil {
		return api.Response{}, err
	}
	var resp api.Response
	if err := json.NewDecoder(conn).Decode(&resp); err != nil {
		return api.Response{}, fmt.Errorf("resposta do soprinho: %w", err)
	}
	if !resp.OK {
		return resp, errors.New(resp.Error)
	}
	return resp, nil
}

func stream(ctx context.Context, conn net.Conn, sub Subscriber) {
	ch, cancel := sub()
	defer cancel()
	gone := make(chan struct{})
	go func() {
		_, _ = io.Copy(io.Discard, conn)
		close(gone)
	}()
	enc := json.NewEncoder(conn)
	for {
		select {
		case e, open := <-ch:
			if !open || enc.Encode(e) != nil {
				return
			}
		case <-gone:
			return
		case <-ctx.Done():
			return
		}
	}
}

func Subscribe(ctx context.Context, path string) (<-chan events.Event, error) {
	var d net.Dialer
	conn, err := d.DialContext(ctx, "unix", path)
	if err != nil {
		return nil, ErrNotRunning
	}
	if err := json.NewEncoder(conn).Encode(api.Request{V: api.Version, Cmd: api.CmdSubscribe}); err != nil {
		_ = conn.Close()
		return nil, err
	}
	out := make(chan events.Event, 256)
	go func() {
		<-ctx.Done()
		_ = conn.Close()
	}()
	go func() {
		defer close(out)
		defer func() { _ = conn.Close() }()
		dec := json.NewDecoder(conn)
		for {
			var e events.Event
			if dec.Decode(&e) != nil {
				return
			}
			select {
			case out <- e:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out, nil
}
