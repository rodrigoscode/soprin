package assist

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"soprinho/internal/clock"
	"soprinho/internal/core/agent"
	"soprinho/internal/core/events"
)

var (
	ErrNoQuestion      = errors.New("nenhuma pergunta detectada ainda")
	ErrUnknownQuestion = errors.New("essa pergunta não existe nesta reunião")
)

const keptQuestions = 100

type Config struct {
	Mode    Mode
	Profile string
	Auto    bool
	History int
	Timeout time.Duration
}

type Assistant struct {
	cfg   Config
	clk   clock.Clock
	agent agent.Agent
	out   events.Sink

	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup

	mu      sync.Mutex
	start   time.Time
	history []Line
	nextID  int
	asked   []events.Question
	pending *events.Question
	running bool
	err     error
}

func New(cfg Config, clk clock.Clock, ag agent.Agent, out events.Sink) *Assistant {
	if cfg.History == 0 {
		cfg.History = 40
	}
	if cfg.Timeout == 0 {
		cfg.Timeout = 90 * time.Second
	}
	if cfg.Mode == "" {
		cfg.Mode = Meeting
	}
	ctx, cancel := context.WithCancel(context.Background())
	return &Assistant{cfg: cfg, clk: clk, agent: ag, out: out, ctx: ctx, cancel: cancel, start: clk.Now()}
}

func (a *Assistant) OnEvent(e events.Event) {
	switch e.Type {
	case events.TypeMeetingStart:
		a.mu.Lock()
		a.start = e.At
		a.mu.Unlock()
	case events.TypeUtterance:
		a.onUtterance(*e.Utterance)
	}
}

func (a *Assistant) onUtterance(u events.Utterance) {
	a.mu.Lock()
	a.history = append(a.history, Line{Speaker: u.Speaker, Text: u.Text})
	if len(a.history) > a.cfg.History {
		a.history = a.history[len(a.history)-a.cfg.History:]
	}
	if u.Speaker != events.Others {
		a.mu.Unlock()
		return
	}
	text, ok := DetectQuestion(u.Text)
	if !ok {
		a.mu.Unlock()
		return
	}
	a.nextID++
	q := events.Question{ID: a.nextID, Speaker: u.Speaker, Label: u.Speaker.Label(), Text: text}
	a.asked = append(a.asked, q)
	if len(a.asked) > keptQuestions {
		a.asked = a.asked[len(a.asked)-keptQuestions:]
	}
	a.mu.Unlock()

	a.emit(events.QuestionDetected(a.clk.Now(), a.since(), q))
	if a.cfg.Auto {
		a.enqueue(q)
	}
}

func (a *Assistant) Answer(id int) (events.Question, error) {
	a.mu.Lock()
	q, err := a.find(id)
	a.mu.Unlock()
	if err != nil {
		return events.Question{}, err
	}
	a.enqueue(q)
	return q, nil
}

func (a *Assistant) find(id int) (events.Question, error) {
	if len(a.asked) == 0 {
		return events.Question{}, ErrNoQuestion
	}
	if id == 0 {
		return a.asked[len(a.asked)-1], nil
	}
	for _, q := range a.asked {
		if q.ID == id {
			return q, nil
		}
	}
	return events.Question{}, ErrUnknownQuestion
}

func (a *Assistant) Ask(ctx context.Context, question string) (events.Answer, error) {
	ans, err := a.answer(ctx, events.Question{Speaker: events.Me, Text: question}, true)
	if err != nil {
		a.emit(events.AssistError(a.clk.Now(), a.since(), 0, err))
	}
	return ans, err
}

func (a *Assistant) Flush(ctx context.Context) error {
	done := make(chan struct{})
	go func() {
		a.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-ctx.Done():
		a.cancel()
		<-done
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.err
}

func (a *Assistant) enqueue(q events.Question) {
	a.mu.Lock()
	defer a.mu.Unlock()
	// WHY: a newer question replaces the queued one; in a live conversation
	// answering a stale question does not help.
	a.pending = &q
	if !a.running {
		a.running = true
		a.wg.Add(1)
		go a.loop()
	}
}

func (a *Assistant) loop() {
	defer a.wg.Done()
	for {
		a.mu.Lock()
		q := a.pending
		a.pending = nil
		if q == nil {
			a.running = false
			a.mu.Unlock()
			return
		}
		a.mu.Unlock()
		if _, err := a.answer(a.ctx, *q, false); err != nil {
			a.emit(events.AssistError(a.clk.Now(), a.since(), q.ID, err))
		}
	}
}

func (a *Assistant) answer(ctx context.Context, q events.Question, askedByUser bool) (events.Answer, error) {
	a.emit(events.AssistStart(a.clk.Now(), a.since(), q))
	a.mu.Lock()
	history := append([]Line(nil), a.history...)
	a.mu.Unlock()

	ctx, cancel := context.WithTimeout(ctx, a.cfg.Timeout)
	defer cancel()
	t0 := a.clk.Now()
	text, err := a.agent.Ask(ctx, BuildPrompt(a.cfg.Mode, a.cfg.Profile, history, q.Text, askedByUser))
	if err != nil {
		return events.Answer{}, err
	}
	ans := events.Answer{
		QuestionID: q.ID, Question: q.Text, Text: strings.TrimSpace(text),
		Agent: a.agent.Name(), Mode: string(a.cfg.Mode), LatencyMS: a.clk.Now().Sub(t0).Milliseconds(),
	}
	a.emit(events.NewAnswer(a.clk.Now(), a.since(), ans))
	return ans, nil
}

func (a *Assistant) since() time.Duration {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.clk.Now().Sub(a.start)
}

func (a *Assistant) emit(e events.Event) {
	if err := a.out.Emit(e); err != nil {
		a.mu.Lock()
		a.err = errors.Join(a.err, err)
		a.mu.Unlock()
	}
}
