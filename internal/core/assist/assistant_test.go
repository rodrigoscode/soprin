package assist

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"soprin/internal/clock"
	"soprin/internal/core/agent"
	"soprin/internal/core/events"
)

type fakeAgent struct {
	mu      sync.Mutex
	prompts []agent.Prompt
	err     error
	block   chan struct{}
	started chan string
}

func (f *fakeAgent) Name() string { return "fake" }

func (f *fakeAgent) Ask(ctx context.Context, p agent.Prompt) (string, error) {
	if f.started != nil {
		f.started <- p.User
	}
	if f.block != nil {
		select {
		case <-f.block:
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.prompts = append(f.prompts, p)
	if f.err != nil {
		return "", f.err
	}
	return " resposta para: " + p.User[strings.LastIndex(p.User, "\n")+1:] + " ", nil
}

type sink struct {
	mu sync.Mutex
	ev []events.Event
}

func (s *sink) Emit(e events.Event) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ev = append(s.ev, e)
	return nil
}

func (s *sink) of(t events.Type) []events.Event {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []events.Event
	for _, e := range s.ev {
		if e.Type == t {
			out = append(out, e)
		}
	}
	return out
}

func say(a *Assistant, sp events.Speaker, text string) {
	a.OnEvent(events.NewUtterance(time.Unix(0, 0), 0, sp, 0, 0, text, "x.wav", 0))
}

func newTest(cfg Config, ag agent.Agent) (*Assistant, *sink) {
	out := &sink{}
	a := New(cfg, clock.NewFake(time.Unix(0, 0)), ag, out)
	a.OnEvent(events.MeetingStart(time.Unix(0, 0), "t", "/x"))
	return a, out
}

func TestAutoAnswersQuestionsFromOthersOnly(t *testing.T) {
	ag := &fakeAgent{}
	a, out := newTest(Config{Mode: Interview, Auto: true, Profile: "Dev Go, 5 anos"}, ag)

	say(a, events.Me, "Como eu disse, trabalho com Go.")
	say(a, events.Me, "Qual é o salário?")
	say(a, events.Others, "Legal. Como você lidaria com idempotência?")
	if err := a.Flush(context.Background()); err != nil {
		t.Fatal(err)
	}

	qs, ans := out.of(events.TypeQuestion), out.of(events.TypeAnswer)
	if len(qs) != 1 || qs[0].Question.Text != "Como você lidaria com idempotência?" || qs[0].Question.ID != 1 {
		t.Fatalf("perguntas: %+v", qs)
	}
	if len(ans) != 1 || ans[0].Answer.QuestionID != 1 || ans[0].Answer.Agent != "fake" || ans[0].Answer.Mode != "entrevista" {
		t.Fatalf("respostas: %+v", ans)
	}
	if strings.HasPrefix(ans[0].Answer.Text, " ") {
		t.Fatal("resposta não foi aparada")
	}
	p := ag.prompts[0]
	if !strings.Contains(p.System, "Dev Go, 5 anos") || !strings.Contains(p.System, "candidato") {
		t.Fatalf("system sem perfil/modo: %s", p.System)
	}
	if !strings.Contains(p.User, "[Você] Como eu disse, trabalho com Go.") {
		t.Fatalf("prompt sem o histórico: %s", p.User)
	}
}

type replies []string

func (r *replies) Name() string { return "roteiro" }

func (r *replies) Ask(context.Context, agent.Prompt) (string, error) {
	next := (*r)[0]
	*r = (*r)[1:]
	return next, nil
}

func TestTheAgentDismissesWhatIsNotAQuestionForTheUser(t *testing.T) {
	ag := &replies{"SEM PERGUNTA", "PERGUNTA: Como garantir idempotência nesse fluxo?\n- use **id único**"}
	a, out := newTest(Config{Auto: true}, ag)
	say(a, events.Others, "Como?")
	_ = a.Flush(context.Background())
	say(a, events.Others, "Como você garantiria idempotência")
	_ = a.Flush(context.Background())

	gone := out.of(events.TypeDismissed)
	if len(gone) != 1 || gone[0].Question.ID != 1 || gone[0].Question.Text != "Como?" {
		t.Fatalf("dispensadas: %+v", gone)
	}
	if errs := out.of(events.TypeAssistError); len(errs) != 0 {
		t.Fatalf("dispensar não é erro: %+v", errs)
	}
	qs, ans := out.of(events.TypeQuestion), out.of(events.TypeAnswer)
	if len(qs) != 1 || qs[0].Question.ID != 2 {
		t.Fatalf("só a pergunta confirmada vira question.detected: %+v", qs)
	}
	if len(ans) != 1 || ans[0].Answer.Question != "Como garantir idempotência nesse fluxo?" || ans[0].Answer.Text != "- use **id único**" {
		t.Fatalf("resposta: %+v", ans[0].Answer)
	}
}

func TestAConfirmationWithoutAnswerIsAnError(t *testing.T) {
	a, out := newTest(Config{Auto: true}, &replies{"PERGUNTA: Qual o prazo?"})
	say(a, events.Others, "Qual o prazo?")
	_ = a.Flush(context.Background())
	if errs := out.of(events.TypeAssistError); len(errs) != 1 || errs[0].Error.Message != ErrEmptyAnswer.Error() {
		t.Fatalf("erros: %+v", errs)
	}
}

func TestPickingAQuestionAlwaysGetsAnAnswer(t *testing.T) {
	a, out := newTest(Config{}, &replies{"SEM PERGUNTA"})
	say(a, events.Others, "Como?")
	if _, err := a.Answer(0); err != nil {
		t.Fatal(err)
	}
	_ = a.Flush(context.Background())
	if len(out.of(events.TypeDismissed)) != 0 || len(out.of(events.TypeAnswer)) != 1 {
		t.Fatal("quem escolheu a pergunta foi o usuário; o agente não pode dispensar")
	}
}

func TestManualModeWaitsForAnAnswerRequest(t *testing.T) {
	ag := &fakeAgent{}
	a, out := newTest(Config{Auto: false}, ag)
	if _, err := a.Answer(0); !errors.Is(err, ErrNoQuestion) {
		t.Fatalf("err=%v, quero ErrNoQuestion", err)
	}
	say(a, events.Others, "Qual o prazo?")
	_ = a.Flush(context.Background())
	if n := len(out.of(events.TypeAnswer)); n != 0 {
		t.Fatalf("respondeu %d vezes sem pedir", n)
	}
	q, err := a.Answer(0)
	if err != nil || q.Text != "Qual o prazo?" {
		t.Fatalf("q=%+v err=%v", q, err)
	}
	_ = a.Flush(context.Background())
	if n := len(out.of(events.TypeAnswer)); n != 1 {
		t.Fatalf("respostas=%d, quero 1", n)
	}
}

func TestNewerQuestionReplacesQueuedOne(t *testing.T) {
	ag := &fakeAgent{block: make(chan struct{}), started: make(chan string, 3)}
	a, out := newTest(Config{Auto: true}, ag)
	say(a, events.Others, "Qual a primeira?")
	<-ag.started
	say(a, events.Others, "Qual a segunda?")
	say(a, events.Others, "Qual a terceira?")
	close(ag.block)
	_ = a.Flush(context.Background())
	var got []int
	for _, e := range out.of(events.TypeAnswer) {
		got = append(got, e.Answer.QuestionID)
	}
	if len(got) != 2 || got[0] != 1 || got[1] != 3 {
		t.Fatalf("respondeu %v, quero [1 3]", got)
	}
}

func TestAgentErrorBecomesEvent(t *testing.T) {
	a, out := newTest(Config{Auto: true}, &fakeAgent{err: errors.New("sem login")})
	say(a, events.Others, "Quanto custa?")
	_ = a.Flush(context.Background())
	errs := out.of(events.TypeAssistError)
	if len(errs) != 1 || errs[0].Error.QuestionID != 1 || errs[0].Error.Message != "sem login" {
		t.Fatalf("erros: %+v", errs)
	}
}

func TestFlushCancelsWhenContextEnds(t *testing.T) {
	ag := &fakeAgent{block: make(chan struct{})}
	a, out := newTest(Config{Auto: true}, ag)
	say(a, events.Others, "Qual a ideia?")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_ = a.Flush(ctx)
	if len(out.of(events.TypeAssistError)) != 1 {
		t.Fatal("resposta cancelada devia virar assist.error")
	}
}

func TestAskFreeQuestion(t *testing.T) {
	ag := &fakeAgent{}
	a, out := newTest(Config{}, ag)
	say(a, events.Others, "Vamos lançar na sexta.")
	ans, err := a.Ask(context.Background(), "o que foi decidido?")
	if err != nil || ans.QuestionID != 0 || ans.Question != "o que foi decidido?" {
		t.Fatalf("ans=%+v err=%v", ans, err)
	}
	if !strings.Contains(ag.prompts[0].User, "O usuário te pergunta") || len(out.of(events.TypeAnswer)) != 1 {
		t.Fatalf("prompt: %s", ag.prompts[0].User)
	}
}

func TestAnswerPicksAQuestionByIDAndAnnouncesTheStart(t *testing.T) {
	ag := &fakeAgent{}
	a, out := newTest(Config{}, ag)
	say(a, events.Others, "Qual o prazo?")
	say(a, events.Others, "Quem cuida do deploy?")
	if _, err := a.Answer(7); !errors.Is(err, ErrUnknownQuestion) {
		t.Fatalf("id inexistente: err=%v", err)
	}
	q, err := a.Answer(1)
	if err != nil || q.Text != "Qual o prazo?" {
		t.Fatalf("q=%+v err=%v", q, err)
	}
	_ = a.Flush(context.Background())
	starts, ans := out.of(events.TypeAssistStart), out.of(events.TypeAnswer)
	if len(starts) != 1 || starts[0].Question.ID != 1 || len(ans) != 1 || ans[0].Answer.QuestionID != 1 {
		t.Fatalf("starts=%+v ans=%+v", starts, ans)
	}
	if out.ev[len(out.ev)-1].Type != events.TypeAnswer {
		t.Fatal("assist.start tem que vir antes da resposta")
	}
}

func TestAskAnnouncesTheUsersQuestion(t *testing.T) {
	a, out := newTest(Config{}, &fakeAgent{})
	if _, err := a.Ask(context.Background(), "Resuma a reunião"); err != nil {
		t.Fatal(err)
	}
	starts := out.of(events.TypeAssistStart)
	if len(starts) != 1 || starts[0].Question.ID != 0 || starts[0].Question.Speaker != events.Me || starts[0].Question.Text != "Resuma a reunião" {
		t.Fatalf("starts=%+v", starts)
	}
}

func TestTheMeetingContextReachesTheAgent(t *testing.T) {
	ag := &fakeAgent{}
	a, _ := newTest(Config{Profile: "Dev Go", Context: "Pauta: migração do banco. Participantes: Ana (DBA)"}, ag)
	if _, err := a.Ask(context.Background(), "quem cuida do banco?"); err != nil {
		t.Fatal(err)
	}
	sys := ag.prompts[0].System
	for _, want := range []string{"Sobre esta reunião", "migração do banco", "Ana (DBA)", "Sobre o usuário:\nDev Go"} {
		if !strings.Contains(sys, want) {
			t.Errorf("o prompt de sistema não tem %q:\n%s", want, sys)
		}
	}
}

func TestNoMeetingContextLeavesNoEmptySection(t *testing.T) {
	p := BuildPrompt(Meeting, About{Meeting: "  \n "}, nil, Request{Trigger: Asked, Question: "x"})
	if strings.Contains(p.System, "Sobre esta reunião") {
		t.Errorf("contexto vazio virou seção no prompt:\n%s", p.System)
	}
}
