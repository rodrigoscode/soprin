package assist

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"soprin/internal/clock"
	"soprin/internal/core/agent"
	"soprin/internal/core/events"
	"soprin/internal/core/voice"
)

var (
	ErrNoQuestion      = errors.New("nenhuma pergunta detectada ainda")
	ErrUnknownQuestion = errors.New("essa pergunta não existe nesta reunião")
	ErrDismissed       = errors.New("o agente achou que a fala não pede resposta")
	ErrEmptyAnswer     = errors.New("o agente confirmou a pergunta mas não sugeriu resposta")
)

const keptQuestions = 100

type Config struct {
	Mode     Mode
	Profile  string
	Context  string
	Previous string
	Auto     bool
	History  int
	// WHY: lines that fall out of the History window are folded into the summary in batches of this size, so a long meeting is not forgotten and the agent is not called on every line.
	SummaryEvery int
	Timeout      time.Duration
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
	dropped []Line
	summary string
	folded  int
	summing bool
	nextID  int
	asked   []events.Question
	names   map[string]string
	pending *job
	running bool
	err     error
}

func New(cfg Config, clk clock.Clock, ag agent.Agent, out events.Sink) *Assistant {
	if cfg.History == 0 {
		cfg.History = 40
	}
	if cfg.SummaryEvery == 0 {
		cfg.SummaryEvery = 20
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
	line := Line{Speaker: u.Speaker, Person: u.Person, Text: u.Text}
	if u.Person != "" {
		line.Label = u.Label
		if n := a.names[u.Person]; n != "" {
			line.Label = n
		}
	}
	a.history = append(a.history, line)
	if over := len(a.history) - a.cfg.History; over > 0 {
		a.dropped = append(a.dropped, a.history[:over]...)
		a.history = append([]Line(nil), a.history[over:]...)
	}
	if len(a.dropped) >= a.cfg.SummaryEvery && !a.summing {
		a.summing = true
		batch := a.dropped
		a.dropped = nil
		a.wg.Add(1)
		go a.summarize(batch)
	}
	if u.Speaker != events.Others {
		a.mu.Unlock()
		return
	}
	text, ok := Candidate(u.Text)
	if !ok {
		a.mu.Unlock()
		return
	}
	a.nextID++
	q := events.Question{ID: a.nextID, Speaker: u.Speaker, Person: line.Person, Label: line.Who(), Text: text}
	a.asked = append(a.asked, q)
	if len(a.asked) > keptQuestions {
		a.asked = a.asked[len(a.asked)-keptQuestions:]
	}
	a.mu.Unlock()

	if a.cfg.Auto {
		a.enqueue(job{q: q, req: Request{Trigger: Heard, Question: text, Utterance: u.Text}})
		return
	}
	// WHY: in manual mode the user is the judge; every candidate is offered and only
	// the one they pick reaches the agent.
	a.emit(events.QuestionDetected(a.clk.Now(), a.since(), q))
}

func (a *Assistant) Rename(person, name string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.names == nil {
		a.names = map[string]string{}
	}
	a.names[person] = name
	label := name
	if label == "" {
		label = voice.Person{ID: person}.Label()
	}
	for _, lines := range [][]Line{a.history, a.dropped} {
		for i := range lines {
			if lines[i].Person == person {
				lines[i].Label = label
			}
		}
	}
}

type job struct {
	q   events.Question
	req Request
}

func (a *Assistant) Answer(id int) (events.Question, error) {
	a.mu.Lock()
	q, err := a.find(id)
	a.mu.Unlock()
	if err != nil {
		return events.Question{}, err
	}
	a.enqueue(job{q: q, req: Request{Trigger: Picked, Question: q.Text}})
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
	ans, err := a.answer(ctx, job{q: events.Question{Speaker: events.Me, Text: question}, req: Request{Trigger: Asked, Question: question}})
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

func (a *Assistant) enqueue(j job) {
	a.mu.Lock()
	defer a.mu.Unlock()
	// WHY: a newer question replaces the queued one; in a live conversation
	// answering a stale question does not help.
	a.pending = &j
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
		j := a.pending
		a.pending = nil
		if j == nil {
			a.running = false
			a.mu.Unlock()
			return
		}
		a.mu.Unlock()
		if _, err := a.answer(a.ctx, *j); err != nil && !errors.Is(err, ErrDismissed) {
			a.emit(events.AssistError(a.clk.Now(), a.since(), j.q.ID, err))
		}
	}
}

func (a *Assistant) answer(ctx context.Context, j job) (events.Answer, error) {
	q := j.q
	a.emit(events.AssistStart(a.clk.Now(), a.since(), q))
	a.mu.Lock()
	history := append([]Line(nil), a.history...)
	earlier := a.summary
	a.mu.Unlock()

	ctx, cancel := context.WithTimeout(ctx, a.cfg.Timeout)
	defer cancel()
	t0 := a.clk.Now()
	raw, err := a.agent.Ask(ctx, BuildPrompt(a.cfg.Mode, a.about(earlier), history, j.req))
	if err != nil {
		return events.Answer{}, err
	}
	reply := ReadReply(j.req.Trigger, raw, q.Text)
	if !reply.Relevant {
		a.emit(events.AssistDismissed(a.clk.Now(), a.since(), q))
		return events.Answer{}, ErrDismissed
	}
	if reply.Answer == "" {
		return events.Answer{}, ErrEmptyAnswer
	}
	if j.req.Trigger == Heard {
		a.emit(events.QuestionDetected(a.clk.Now(), a.since(), q))
	}
	ans := events.Answer{
		QuestionID: q.ID, Question: reply.Question, Text: reply.Answer,
		Agent: a.agent.Name(), Mode: string(a.cfg.Mode), LatencyMS: a.clk.Now().Sub(t0).Milliseconds(),
	}
	a.emit(events.NewAnswer(a.clk.Now(), a.since(), ans))
	return ans, nil
}

func (a *Assistant) about(earlier string) About {
	return About{User: a.cfg.Profile, Meeting: a.cfg.Context, Previous: a.cfg.Previous, Earlier: earlier}
}

func (a *Assistant) summarize(batch []Line) {
	defer a.wg.Done()
	a.mu.Lock()
	previous := a.summary
	a.mu.Unlock()
	ctx, cancel := context.WithTimeout(a.ctx, a.cfg.Timeout)
	defer cancel()
	raw, err := a.agent.Ask(ctx, SummaryPrompt(a.cfg.Mode, a.about(""), previous, batch))
	text := strings.TrimSpace(raw)
	a.mu.Lock()
	a.summing = false
	if err != nil || text == "" {
		// WHY: keep the lines for the next try instead of losing them from the meeting's memory.
		a.dropped = append(batch, a.dropped...)
		a.mu.Unlock()
		return
	}
	a.summary = text
	a.folded += len(batch)
	folded := a.folded
	a.mu.Unlock()
	a.emit(events.SummaryUpdated(a.clk.Now(), a.since(), text, folded))
}

func (a *Assistant) Summary() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.summary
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
