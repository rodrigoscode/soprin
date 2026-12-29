package live

import (
	"context"
	"strings"
	"time"

	"soprin/internal/core/events"
)

type Token struct {
	Text  string
	Final bool
	End   bool
	Voice int
	Start time.Duration
	Stop  time.Duration
}

type Batch struct {
	Speaker events.Speaker
	Tokens  []Token
}

type Transcriber interface {
	// SAFETY: Run must not close out; the caller closes it after Run returns.
	// Run starts recording, sends batches until ctx ends, then stops the recorder and sends what it still had.
	Run(ctx context.Context, title string, out chan<- Batch) error
}

type Line struct {
	Speaker events.Speaker
	Voice   int
	Text    string
	Start   time.Duration
	End     time.Duration
	Final   bool
}

type side struct {
	text       strings.Builder
	voice      int
	start, end time.Duration
	partial    string
}

type Assembler struct {
	sides map[events.Speaker]*side
}

func NewAssembler() *Assembler { return &Assembler{sides: map[events.Speaker]*side{}} }

func (a *Assembler) Push(b Batch) []Line {
	s := a.sides[b.Speaker]
	if s == nil {
		s = &side{}
		a.sides[b.Speaker] = s
	}
	var out []Line
	var interim strings.Builder
	for _, t := range b.Tokens {
		if !t.Final {
			interim.WriteString(t.Text)
			continue
		}
		if s.text.Len() > 0 && t.Voice != s.voice {
			out = append(out, a.close(b.Speaker, s)...)
		}
		if s.text.Len() == 0 {
			s.voice, s.start = t.Voice, t.Start
		}
		s.text.WriteString(t.Text)
		s.end = max(s.end, t.Stop)
		if t.End {
			out = append(out, a.close(b.Speaker, s)...)
		}
	}
	text := strings.TrimSpace(s.text.String() + interim.String())
	if text != s.partial {
		s.partial = text
		voice := s.voice
		if s.text.Len() == 0 {
			voice = firstVoice(b.Tokens, voice)
		}
		out = append(out, Line{Speaker: b.Speaker, Voice: voice, Text: text, Start: s.start, End: s.end})
	}
	return out
}

func (a *Assembler) Flush() []Line {
	var out []Line
	for _, sp := range []events.Speaker{events.Me, events.Others} {
		if s := a.sides[sp]; s != nil {
			out = append(out, a.close(sp, s)...)
			if s.partial != "" {
				s.partial = ""
				out = append(out, Line{Speaker: sp, Voice: s.voice})
			}
		}
	}
	return out
}

func (a *Assembler) close(sp events.Speaker, s *side) []Line {
	text := strings.TrimSpace(s.text.String())
	s.text.Reset()
	if text == "" {
		return nil
	}
	s.partial = ""
	return []Line{{Speaker: sp, Voice: s.voice, Text: text, Start: s.start, End: s.end, Final: true}}
}

func firstVoice(ts []Token, fallback int) int {
	for _, t := range ts {
		if !t.Final {
			return t.Voice
		}
	}
	return fallback
}
