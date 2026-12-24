package vad

import (
	"testing"
	"testing/quick"
	"time"

	"soprinho/internal/core/audio"
)

func frame(amp int16) audio.Frame {
	f := make(audio.Frame, audio.FrameSamples)
	for i := range f {
		if i%2 == 0 {
			f[i] = amp
		} else {
			f[i] = -amp
		}
	}
	return f
}

func feed(c *Chunker, amp int16, d time.Duration) []Chunk {
	var out []Chunk
	for n := d / audio.FrameDuration; n > 0; n-- {
		if ch, ok := c.Push(frame(amp)); ok {
			out = append(out, ch)
		}
	}
	return out
}

func TestSilenceGivesNothing(t *testing.T) {
	c := New(DefaultConfig())
	if got := feed(c, 20, 10*time.Second); len(got) != 0 {
		t.Fatalf("silêncio gerou %d pedaços", len(got))
	}
	if _, ok := c.Flush(); ok {
		t.Fatal("flush de silêncio gerou pedaço")
	}
}

func TestSpeechThenPause(t *testing.T) {
	cfg := DefaultConfig()
	c := New(cfg)
	speechAt := 990 * time.Millisecond
	feed(c, 20, speechAt)
	feed(c, 5000, 2*time.Second)
	got := feed(c, 20, time.Second)
	if len(got) != 1 {
		t.Fatalf("quero 1 pedaço, veio %d", len(got))
	}
	if want := speechAt - cfg.Preroll; got[0].Start != want {
		t.Fatalf("Start = %v, quero %v (fala menos pré-roll)", got[0].Start, want)
	}
	if got[0].End < speechAt+2*time.Second {
		t.Fatalf("End = %v cedo demais", got[0].End)
	}
}

func TestLongSpeechIsCutAtMax(t *testing.T) {
	cfg := DefaultConfig()
	c := New(cfg)
	got := feed(c, 5000, 45*time.Second)
	if last, ok := c.Flush(); ok {
		got = append(got, last)
	}
	speech := 45 * time.Second
	want := int((speech + cfg.MaxChunk - 1) / cfg.MaxChunk)
	if len(got) != want {
		t.Fatalf("%v de fala com MaxChunk %v: quero %d pedaços, veio %d", speech, cfg.MaxChunk, want, len(got))
	}
	for i, ch := range got {
		if ch.End-ch.Start > cfg.MaxChunk {
			t.Fatalf("pedaço %d tem %v, passa de MaxChunk", i, ch.End-ch.Start)
		}
	}
}

func TestClickIsDiscarded(t *testing.T) {
	c := New(DefaultConfig())
	feed(c, 5000, 90*time.Millisecond)
	if got := feed(c, 20, 5*time.Second); len(got) != 0 {
		t.Fatalf("estalo virou %d pedaço(s)", len(got))
	}
}

func TestChunkInvariants(t *testing.T) {
	cfg := DefaultConfig()
	prop := func(levels []uint8) bool {
		c := New(cfg)
		var chunks []Chunk
		var total time.Duration
		for _, l := range levels {
			amp := int16(l) * 40
			for range int(l%40) + 1 {
				total += audio.FrameDuration
				if ch, ok := c.Push(frame(amp)); ok {
					chunks = append(chunks, ch)
				}
			}
		}
		if ch, ok := c.Flush(); ok {
			chunks = append(chunks, ch)
		}
		var prevEnd time.Duration
		for i, ch := range chunks {
			switch {
			case ch.Start < prevEnd || ch.Start < 0 || ch.End > total:
				t.Logf("pedaço %d fora de ordem/limite: %v-%v (anterior até %v, total %v)", i, ch.Start, ch.End, prevEnd, total)
				return false
			case ch.End-ch.Start != audio.Duration(len(ch.Samples)):
				t.Logf("pedaço %d: duração não bate com as amostras", i)
				return false
			case ch.End-ch.Start > cfg.MaxChunk:
				t.Logf("pedaço %d: %v passa de MaxChunk", i, ch.End-ch.Start)
				return false
			}
			prevEnd = ch.End
		}
		return true
	}
	if err := quick.Check(prop, &quick.Config{MaxCount: 300}); err != nil {
		t.Fatal(err)
	}
}

func TestValidate(t *testing.T) {
	if err := DefaultConfig().Validate(); err != nil {
		t.Fatalf("o padrão tem que ser válido: %v", err)
	}
	bad := map[string]func(*Config){
		"pausa curta":            func(c *Config) { c.SilenceEnd = 100 * time.Millisecond },
		"trecho curto":           func(c *Config) { c.MaxChunk = time.Second },
		"trecho menor que pausa": func(c *Config) { c.SilenceEnd, c.MaxChunk = 3*time.Second, 3*time.Second },
	}
	for name, mutate := range bad {
		c := DefaultConfig()
		mutate(&c)
		if c.Validate() == nil {
			t.Errorf("%s: devia ser recusado", name)
		}
	}
}
