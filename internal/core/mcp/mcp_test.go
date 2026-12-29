package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestServeSpeaksMCP(t *testing.T) {
	s := Server{Name: "soprin", Version: "1", Tools: []Tool{
		{Name: "eco", Description: "repete", Schema: Object(map[string]any{"texto": String("o texto")}, "texto"),
			Call: func(_ context.Context, a map[string]any) (string, error) { return a["texto"].(string), nil }},
		{Name: "falha", Schema: Object(nil), Call: func(context.Context, map[string]any) (string, error) { return "", errors.New("sem reuniões") }},
	}}
	in := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","capabilities":{},"clientInfo":{"name":"t","version":"1"}}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"eco","arguments":{"texto":"oi"}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"falha","arguments":{}}}`,
		`{"jsonrpc":"2.0","id":"x","method":"resources/list"}`,
		`não é json`,
	}, "\n")
	var out bytes.Buffer
	if err := s.Serve(context.Background(), strings.NewReader(in), &out); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 6 {
		t.Fatalf("a notificação não tem resposta; o resto tem uma cada. Veio %d:\n%s", len(lines), out.String())
	}
	want := []string{
		`"protocolVersion":"2025-03-26"`,
		`"properties":{}`,
		`"text":"oi"`,
		`"isError":true`,
		`"code":-32601`,
		`"code":-32700`,
	}
	for i, w := range want {
		if !strings.Contains(lines[i], w) {
			t.Errorf("resposta %d sem %s: %s", i, w, lines[i])
		}
		var r map[string]any
		if err := json.Unmarshal([]byte(lines[i]), &r); err != nil || r["jsonrpc"] != "2.0" {
			t.Errorf("resposta %d não é JSON-RPC: %s", i, lines[i])
		}
	}
}
