package meeting

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"sync"
	"time"

	"soprin/internal/clock"
	"soprin/internal/core/audio"
	"soprin/internal/core/events"
	"soprin/internal/core/live"
	"soprin/internal/core/transcriber"
	"soprin/internal/core/vad"
	"soprin/internal/core/voice"
)

type Store interface {
	Emit(events.Event) error
	SaveChunk(sp events.Speaker, idx int, samples []int16) (path string, err error)
	AppendRaw(sp events.Speaker, f audio.Frame) error
	WriteStatus(events.Status) error
}

type Listener interface {
	// SAFETY: called concurrently from the capture and transcription goroutines;
	// implementations must be goroutine-safe and must not block.
	OnEvent(events.Event)
	Flush(ctx context.Context) error
}

type Voices interface {
	Identify(ctx context.Context, samples []int16) (voice.Person, error)
}

type Track struct {
	Speaker events.Speaker
	Source  audio.Source
}

type Config struct {
	Title          string
	Dir            string
	PID            int
	Agent          string
	Mode           string
	Previous       string
	VAD            vad.Config
	StatusInterval time.Duration
	Listeners      []Listener
	Voices         Voices
	// WHY: an engine that records and transcribes by itself replaces the tracks, the VAD and the transcriber.
	Live live.Transcriber
}

type Session struct {
	cfg    Config
	clk    clock.Clock
	store  Store
	tr     transcriber.Transcriber
	tracks []Track

	mu       sync.Mutex
	start    time.Time
	lines    int
	pending  int
	last     []events.Line
	errs     []error
	done     bool
	voiceErr bool

	identified func()
}

type job struct {
	speaker    events.Speaker
	start, end time.Duration
	path       string
	samples    []int16
}

func New(cfg Config, clk clock.Clock, store Store, tr transcriber.Transcriber, tracks []Track) *Session {
	if cfg.StatusInterval == 0 {
		cfg.StatusInterval = time.Second
	}
	return &Session{cfg: cfg, clk: clk, store: store, tr: tr, tracks: tracks, start: clk.Now()}
}

func (s *Session) Run(ctx context.Context) error {
	start := events.MeetingStart(s.start, s.cfg.Title, s.cfg.Dir)
	start.Meeting.Agent, start.Meeting.Mode, start.Meeting.Previous = s.cfg.Agent, s.cfg.Mode, s.cfg.Previous
	s.emit(start)

	statusCtx, stopStatus := context.WithCancel(context.WithoutCancel(ctx))
	statusDone := make(chan struct{})
	go func() {
		defer close(statusDone)
		for s.clk.Sleep(statusCtx, s.cfg.StatusInterval) == nil {
			s.writeStatus()
		}
	}()

	if s.cfg.Live != nil {
		s.runLive(ctx)
	} else {
		s.runTracks(ctx)
	}
	for _, l := range s.cfg.Listeners {
		if err := l.Flush(context.WithoutCancel(ctx)); err != nil {
			s.fail(err)
		}
	}
	stopStatus()
	<-statusDone

	since := s.clk.Now().Sub(s.start)
	s.emit(events.MeetingStop(s.clk.Now(), since, s.cfg.Title, s.cfg.Dir))
	s.mu.Lock()
	s.done = true
	s.mu.Unlock()
	s.writeStatus()

	s.mu.Lock()
	defer s.mu.Unlock()
	return errors.Join(s.errs...)
}

func (s *Session) runTracks(ctx context.Context) {
	jobs := make(chan job, 256)
	var capWG sync.WaitGroup
	for _, t := range s.tracks {
		capWG.Add(1)
		go func() {
			defer capWG.Done()
			s.capture(ctx, t, jobs)
		}()
	}

	workDone := make(chan struct{})
	go func() {
		defer close(workDone)
		// WHY: audio recorded before stop must still be transcribed.
		s.work(context.WithoutCancel(ctx), jobs)
	}()
	capWG.Wait()
	close(jobs)
	<-workDone
}

func (s *Session) capture(ctx context.Context, t Track, jobs chan<- job) {
	frames := make(chan audio.Frame, 64)
	streamErr := make(chan error, 1)
	go func() {
		streamErr <- t.Source.Stream(ctx, frames)
		close(frames)
	}()

	ch := vad.New(s.cfg.VAD)
	idx := 0
	enqueue := func(c vad.Chunk) {
		idx++
		path, err := s.store.SaveChunk(t.Speaker, idx, c.Samples)
		if err != nil {
			s.emit(events.ChunkError(s.clk.Now(), s.since(), "", err))
			return
		}
		s.mu.Lock()
		s.pending++
		s.mu.Unlock()
		jobs <- job{speaker: t.Speaker, start: c.Start, end: c.End, path: path, samples: c.Samples}
	}

	var peak float64
	n := 0
	for f := range frames {
		if err := s.store.AppendRaw(t.Speaker, f); err != nil {
			s.fail(err)
		}
		peak = max(peak, audio.RMS(f))
		if n++; n%levelEveryFrames == 0 {
			s.notify(events.AudioLevel(s.clk.Now(), s.since(), t.Speaker, peak))
			peak = 0
		}
		if c, ok := ch.Push(f); ok {
			enqueue(c)
		}
	}
	if c, ok := ch.Flush(); ok {
		enqueue(c)
	}
	if err := <-streamErr; err != nil && !errors.Is(err, context.Canceled) {
		s.fail(err)
	}
}

func (s *Session) work(ctx context.Context, jobs <-chan job) {
	for j := range jobs {
		t0 := s.clk.Now()
		voiceCtx, stopVoice := context.WithCancel(ctx)
		who := s.identify(voiceCtx, j)
		res, err := s.tr.Transcribe(ctx, j.path)
		s.mu.Lock()
		s.pending--
		s.mu.Unlock()
		name := filepath.Base(j.path)
		switch {
		case err != nil:
			s.emit(events.ChunkError(s.clk.Now(), s.since(), name, err))
		case res.NoSpeech || res.Text == "":
		default:
			e := events.NewUtterance(s.clk.Now(), s.since(), j.speaker, j.start, j.end, res.Text, name, s.clk.Now().Sub(t0))
			if p := s.heard(who, name); p.ID != "" {
				e.Utterance.Person, e.Utterance.Label = p.ID, p.Label()
			}
			s.mu.Lock()
			s.lines++
			s.last = append(s.last, events.Line{Speaker: j.speaker, Person: e.Utterance.Person, Label: e.Utterance.Label, Text: res.Text})
			if len(s.last) > 5 {
				s.last = s.last[len(s.last)-5:]
			}
			s.mu.Unlock()
			s.emit(e)
		}
		stopVoice()
		s.writeStatus()
	}
}

type identified struct {
	p   voice.Person
	err error
}

// WHY: the voice is told while the stretch is transcribed, which takes far longer; the line never waits for it.
func (s *Session) identify(ctx context.Context, j job) <-chan identified {
	if s.cfg.Voices == nil || j.speaker != events.Others {
		return nil
	}
	out := make(chan identified, 1)
	go func() {
		p, err := s.cfg.Voices.Identify(ctx, j.samples)
		out <- identified{p, err}
		if s.identified != nil {
			s.identified()
		}
	}()
	return out
}

func (s *Session) heard(who <-chan identified, chunk string) voice.Person {
	if who == nil {
		return voice.Person{}
	}
	select {
	case r := <-who:
		if r.err != nil {
			s.mu.Lock()
			first := !s.voiceErr
			s.voiceErr = true
			s.mu.Unlock()
			if first {
				s.emit(events.ChunkError(s.clk.Now(), s.since(), chunk, fmt.Errorf("separar as vozes: %w", r.err)))
			}
			return voice.Person{}
		}
		return r.p
	default:
		return voice.Person{}
	}
}

func (s *Session) since() time.Duration { return s.clk.Now().Sub(s.start) }

const levelEveryFrames = 3

func (s *Session) notify(e events.Event) {
	for _, l := range s.cfg.Listeners {
		l.OnEvent(e)
	}
}

func (s *Session) emit(e events.Event) {
	if err := s.store.Emit(e); err != nil {
		s.fail(err)
	}
	s.notify(e)
}

func (s *Session) fail(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.errs) < 20 {
		s.errs = append(s.errs, err)
	}
}

func (s *Session) Status() events.Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	return events.Status{
		V: events.SchemaVersion, Recording: !s.done, Title: s.cfg.Title, Dir: s.cfg.Dir,
		Elapsed: s.since().Seconds(), Lines: s.lines, Pending: s.pending, PID: s.cfg.PID,
		Last: append([]events.Line{}, s.last...), Agent: s.cfg.Agent, Mode: s.cfg.Mode, Previous: s.cfg.Previous,
	}
}

func (s *Session) writeStatus() {
	if err := s.store.WriteStatus(s.Status()); err != nil {
		s.fail(err)
	}
}
