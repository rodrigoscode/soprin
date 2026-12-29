package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"slices"
)

type Tool struct {
	Name        string
	Description string
	Schema      map[string]any
	Call        func(ctx context.Context, args map[string]any) (string, error)
}

type Server struct {
	Name    string
	Version string
	Tools   []Tool
}

var supported = []string{"2025-06-18", "2025-03-26", "2024-11-05"}

type message struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type reply struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type text struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// WHY: the stdio transport is one JSON-RPC message per line; requests are answered in order, which every MCP client accepts.
func (s Server) Serve(ctx context.Context, r io.Reader, w io.Writer) error {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64<<10), 16<<20)
	enc := json.NewEncoder(w)
	for sc.Scan() {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		var m message
		if err := json.Unmarshal(sc.Bytes(), &m); err != nil {
			if err := enc.Encode(reply{JSONRPC: "2.0", ID: json.RawMessage("null"), Error: &rpcError{Code: -32700, Message: "JSON inválido"}}); err != nil {
				return err
			}
			continue
		}
		if len(m.ID) == 0 {
			continue
		}
		result, rerr := s.handle(ctx, m)
		if err := enc.Encode(reply{JSONRPC: "2.0", ID: m.ID, Result: result, Error: rerr}); err != nil {
			return err
		}
	}
	return sc.Err()
}

func (s Server) handle(ctx context.Context, m message) (any, *rpcError) {
	switch m.Method {
	case "initialize":
		var p struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		_ = json.Unmarshal(m.Params, &p)
		version := supported[0]
		if slices.Contains(supported, p.ProtocolVersion) {
			version = p.ProtocolVersion
		}
		return map[string]any{
			"protocolVersion": version,
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]any{"name": s.Name, "version": s.Version},
		}, nil
	case "ping":
		return map[string]any{}, nil
	case "tools/list":
		tools := make([]map[string]any, 0, len(s.Tools))
		for _, t := range s.Tools {
			tools = append(tools, map[string]any{"name": t.Name, "description": t.Description, "inputSchema": t.Schema})
		}
		return map[string]any{"tools": tools}, nil
	case "tools/call":
		var p struct {
			Name      string         `json:"name"`
			Arguments map[string]any `json:"arguments"`
		}
		if err := json.Unmarshal(m.Params, &p); err != nil {
			return nil, &rpcError{Code: -32602, Message: "parâmetros inválidos"}
		}
		for _, t := range s.Tools {
			if t.Name != p.Name {
				continue
			}
			out, err := t.Call(ctx, p.Arguments)
			if err != nil {
				return map[string]any{"content": []text{{Type: "text", Text: err.Error()}}, "isError": true}, nil
			}
			return map[string]any{"content": []text{{Type: "text", Text: out}}}, nil
		}
		return nil, &rpcError{Code: -32602, Message: fmt.Sprintf("ferramenta %q não existe", p.Name)}
	}
	return nil, &rpcError{Code: -32601, Message: fmt.Sprintf("método %q não existe", m.Method)}
}

func Object(props map[string]any, required ...string) map[string]any {
	if props == nil {
		props = map[string]any{}
	}
	s := map[string]any{"type": "object", "properties": props}
	if len(required) > 0 {
		s["required"] = required
	}
	return s
}

func String(desc string) map[string]any { return map[string]any{"type": "string", "description": desc} }
