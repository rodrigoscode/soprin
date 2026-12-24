package vad

import (
	"fmt"
	"time"

	"soprinho/internal/core/audio"
)

type Config struct {
	SilenceEnd   time.Duration
	MinSpeech    time.Duration
	MaxChunk     time.Duration
	Preroll      time.Duration
	MinThreshold float64
	NoiseFactor  float64
}

func DefaultConfig() Config {
	return Config{
		SilenceEnd:   500 * time.Millisecond,
		MinSpeech:    250 * time.Millisecond,
		MaxChunk:     10 * time.Second,
		Preroll:      300 * time.Millisecond,
		MinThreshold: 300,
		NoiseFactor:  3,
	}
}

func (c Config) Validate() error {
	switch {
	case c.SilenceEnd < 200*time.Millisecond:
		return fmt.Errorf("pausa de %v é curta demais: com menos de 200ms qualquer respiro corta a frase", c.SilenceEnd)
	case c.MaxChunk < 2*time.Second:
		return fmt.Errorf("trecho máximo de %v é curto demais: abaixo de 2s as palavras saem cortadas", c.MaxChunk)
	case c.MaxChunk <= c.SilenceEnd+c.MinSpeech:
		return fmt.Errorf("trecho máximo (%v) tem que ser maior que pausa + fala mínima (%v)", c.MaxChunk, c.SilenceEnd+c.MinSpeech)
	}
	return nil
}

type Chunk struct {
	Start, End time.Duration
	Samples    []int16
}

type Chunker struct {
	cfg      Config
	pos      time.Duration
	noise    float64
	pre      []audio.Frame
	speaking bool
	buf      []int16
	start    time.Duration
	silence  time.Duration
	preroll  time.Duration
	voiced   time.Duration
}

func New(cfg Config) *Chunker { return &Chunker{cfg: cfg, noise: 150} }

func (c *Chunker) Push(f audio.Frame) (Chunk, bool) {
	t := c.pos
	c.pos += audio.Duration(len(f))
	level := audio.RMS(f)
	voiced := level > max(c.noise*c.cfg.NoiseFactor, c.cfg.MinThreshold)
	if !voiced {
		c.noise = c.noise*0.995 + level*0.005
	}

	if !c.speaking {
		if !voiced {
			c.pre = append(c.pre, f)
			for len(c.pre) > 0 && c.preDur() > c.cfg.Preroll {
				c.pre = c.pre[1:]
			}
			return Chunk{}, false
		}
		c.speaking, c.silence = true, 0
		c.preroll = c.preDur()
		c.start = t - c.preroll
		c.voiced = audio.Duration(len(f))
		c.buf = c.buf[:0]
		for _, p := range c.pre {
			c.buf = append(c.buf, p...)
		}
		c.buf = append(c.buf, f...)
		c.pre = nil
		return Chunk{}, false
	}

	c.buf = append(c.buf, f...)
	if voiced {
		c.silence = 0
		c.voiced = audio.Duration(len(c.buf)) - c.preroll
	} else {
		c.silence += audio.Duration(len(f))
	}
	if audio.Duration(len(c.buf)+audio.FrameSamples) > c.cfg.MaxChunk {
		return c.emit(), true
	}
	if c.silence >= c.cfg.SilenceEnd {
		if c.voiced >= c.cfg.MinSpeech {
			return c.emit(), true
		}
		c.reset()
	}
	return Chunk{}, false
}

func (c *Chunker) Flush() (Chunk, bool) {
	if c.speaking && c.voiced >= c.cfg.MinSpeech {
		return c.emit(), true
	}
	c.reset()
	return Chunk{}, false
}

func (c *Chunker) preDur() time.Duration {
	n := 0
	for _, p := range c.pre {
		n += len(p)
	}
	return audio.Duration(n)
}

func (c *Chunker) emit() Chunk {
	s := make([]int16, len(c.buf))
	copy(s, c.buf)
	ch := Chunk{Start: c.start, End: c.start + audio.Duration(len(s)), Samples: s}
	c.reset()
	return ch
}

func (c *Chunker) reset() {
	c.speaking, c.silence, c.voiced, c.preroll, c.buf, c.pre = false, 0, 0, 0, c.buf[:0], nil
}
