package superwhisper

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"time"

	"soprinho/internal/clock"
	"soprinho/internal/core/transcriber"
)

var (
	ErrOverwritten = errors.New("outro ditado do Superwhisper sobrescreveu o resultado antes da leitura")
	ErrTimeout     = errors.New("superwhisper não devolveu o resultado a tempo")
)

const noSpeech = "No speech detected"

type Client struct {
	Bin       string
	Clock     clock.Clock
	PollEvery time.Duration
	Timeout   time.Duration

	mu sync.Mutex
}

func New(clk clock.Clock) *Client {
	return &Client{Bin: "superwhisper", Clock: clk, PollEvery: 150 * time.Millisecond, Timeout: 90 * time.Second}
}

type submitResp struct {
	OK        bool   `json:"ok"`
	SessionID *int64 `json:"session_id"`
	Error     string `json:"error"`
}

type readResp struct {
	SessionID int64  `json:"session_id"`
	Text      string `json:"text"`
	Raw       string `json:"raw"`
	Warning   string `json:"warning"`
}

var _ transcriber.Transcriber = (*Client)(nil)

func (c *Client) Transcribe(ctx context.Context, wavPath string) (transcriber.Result, error) {
	// WHY: observed, undocumented CLI behavior: "transcribe" only enqueues and returns a
	// session_id; the text appears later in "read", which shows only the latest dictation
	// (or null). So calls are serialized and read is polled until the session_id matches.
	c.mu.Lock()
	defer c.mu.Unlock()

	out, err := exec.CommandContext(ctx, c.Bin, "transcribe", wavPath).Output()
	if err != nil {
		return transcriber.Result{}, fmt.Errorf("superwhisper transcribe: %w", err)
	}
	var sub submitResp
	if err := json.Unmarshal(out, &sub); err != nil || !sub.OK || sub.SessionID == nil {
		return transcriber.Result{}, fmt.Errorf("superwhisper transcribe respondeu %q", strings.TrimSpace(string(out)))
	}
	sid := *sub.SessionID

	deadline := c.Clock.Now().Add(c.Timeout)
	for {
		if err := c.Clock.Sleep(ctx, c.PollEvery); err != nil {
			return transcriber.Result{}, err
		}
		if c.Clock.Now().After(deadline) {
			return transcriber.Result{}, ErrTimeout
		}
		r, ok := c.read(ctx)
		if !ok {
			continue
		}
		switch {
		case r.SessionID == sid:
			text := strings.TrimSpace(r.Text)
			if text == "" {
				text = strings.TrimSpace(r.Raw)
			}
			return transcriber.Result{Text: text, NoSpeech: text == "" || r.Warning == noSpeech}, nil
		case r.SessionID > sid:
			return transcriber.Result{}, ErrOverwritten
		}
	}
}

func (c *Client) read(ctx context.Context) (*readResp, bool) {
	out, err := exec.CommandContext(ctx, c.Bin, "read").Output()
	if err != nil {
		return nil, false
	}
	var r *readResp
	if err := json.Unmarshal(out, &r); err != nil || r == nil {
		return nil, false
	}
	return r, true
}
