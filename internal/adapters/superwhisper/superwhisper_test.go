package superwhisper

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"soprinho/internal/clock"
)

func fake(t *testing.T, sid int, reads ...string) *Client {
	t.Helper()
	dir := t.TempDir()
	for i, r := range reads {
		if err := os.WriteFile(filepath.Join(dir, "read_"+strconv.Itoa(i+1)), []byte(r), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "read_last"), []byte(reads[len(reads)-1]), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "sid"), []byte(strconv.Itoa(sid)), 0o644); err != nil {
		t.Fatal(err)
	}
	bin, err := filepath.Abs("testdata/fake-superwhisper")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("FAKE_SW_DIR", dir)
	c := New(clock.NewFake(time.Unix(0, 0)))
	c.Bin = bin
	return c
}

func TestTranscribeReturnsText(t *testing.T) {
	c := fake(t, 7, `{"session_id":6,"text":"antigo"}`, `{"session_id":7,"text":" olá mundo "}`)
	r, err := c.Transcribe(context.Background(), "x.wav")
	if err != nil || r.Text != "olá mundo" || r.NoSpeech {
		t.Fatalf("r=%+v err=%v", r, err)
	}
}

func TestReadNullIsRetried(t *testing.T) {
	c := fake(t, 1, "null", "", `{"session_id":1,"text":"ok"}`)
	r, err := c.Transcribe(context.Background(), "x.wav")
	if err != nil || r.Text != "ok" {
		t.Fatalf("r=%+v err=%v", r, err)
	}
}

func TestNoSpeech(t *testing.T) {
	c := fake(t, 3, `{"session_id":3,"text":"","raw":"","warning":"No speech detected"}`)
	r, err := c.Transcribe(context.Background(), "x.wav")
	if err != nil || !r.NoSpeech {
		t.Fatalf("r=%+v err=%v", r, err)
	}
}

func TestOverwrittenByNewerDictation(t *testing.T) {
	c := fake(t, 3, `{"session_id":4,"text":"ditado do usuário"}`)
	if _, err := c.Transcribe(context.Background(), "x.wav"); !errors.Is(err, ErrOverwritten) {
		t.Fatalf("err=%v, quero ErrOverwritten", err)
	}
}

func TestTimeout(t *testing.T) {
	c := fake(t, 3, `{"session_id":2,"text":"velho"}`)
	c.Timeout = time.Second
	if _, err := c.Transcribe(context.Background(), "x.wav"); !errors.Is(err, ErrTimeout) {
		t.Fatalf("err=%v, quero ErrTimeout", err)
	}
}
