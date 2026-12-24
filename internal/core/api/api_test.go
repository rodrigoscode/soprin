package api

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"soprinho/internal/core/events"
)

type ctl struct {
	stopped   bool
	noQ       bool
	asked     int
	loggedOut string
}

func (c *ctl) Status() events.Status { return events.Status{V: 1, Recording: true, Title: "t"} }
func (c *ctl) Stop()                 { c.stopped = true }
func (c *ctl) Answer(id int) (events.Question, error) {
	if c.noQ {
		return events.Question{}, errors.New("nenhuma pergunta")
	}
	c.asked = id
	if id == 0 {
		id = 2
	}
	return events.Question{ID: id, Text: "Qual?"}, nil
}
func (c *ctl) Agents(context.Context) []AgentInfo {
	return []AgentInfo{{Name: "claude", Label: "Claude", Installed: true, LoggedIn: true}}
}
func (c *ctl) Logout(_ context.Context, name string) error {
	c.loggedOut = name
	return nil
}
func (c *ctl) Ask(_ context.Context, text string) (events.Answer, error) {
	return events.Answer{Question: text, Text: "isso"}, nil
}
func (c *ctl) Start(o StartOptions) (events.Status, error) {
	if o.Title == "" {
		return events.Status{}, errors.New("sem título")
	}
	return events.Status{Recording: true, Title: o.Title}, nil
}
func (c *ctl) Meetings() ([]MeetingInfo, error) { return []MeetingInfo{{Dir: "/r/a", Title: "a"}}, nil }
func (c *ctl) Meeting(dir string) ([]events.Event, error) {
	if dir == "" {
		return nil, errors.New("qual?")
	}
	return []events.Event{{Type: events.TypeMeetingStart}}, nil
}

func TestHandle(t *testing.T) {
	ctx := context.Background()
	c := &ctl{}
	if r := Handle(ctx, c, Request{Cmd: CmdStatus}); !r.OK || r.Status.Title != "t" {
		t.Fatalf("status: %+v", r)
	}
	if r := Handle(ctx, c, Request{Cmd: CmdStop}); !r.OK || !c.stopped {
		t.Fatalf("stop: %+v", r)
	}
	if r := Handle(ctx, c, Request{Cmd: CmdAnswer}); !r.OK || r.Question.ID != 2 {
		t.Fatalf("answer: %+v", r)
	}
	if r := Handle(ctx, c, Request{Cmd: CmdAnswer, QuestionID: 5}); !r.OK || r.Question.ID != 5 || c.asked != 5 {
		t.Fatalf("answer por id: %+v", r)
	}
	if r := Handle(ctx, c, Request{Cmd: CmdAgents}); !r.OK || len(r.Agents) != 1 || !r.Agents[0].LoggedIn {
		t.Fatalf("agents: %+v", r)
	}
	if r := Handle(ctx, c, Request{Cmd: CmdLogout, Agent: "grok"}); !r.OK || c.loggedOut != "grok" {
		t.Fatalf("logout: %+v", r)
	}
	if r := Handle(ctx, &ctl{noQ: true}, Request{Cmd: CmdAnswer}); r.OK || r.Error == "" {
		t.Fatalf("answer sem pergunta devia falhar: %+v", r)
	}
	if r := Handle(ctx, c, Request{Cmd: CmdAsk, Text: "e aí?"}); !r.OK || r.Answer.Text != "isso" {
		t.Fatalf("ask: %+v", r)
	}
	if r := Handle(ctx, c, Request{Cmd: CmdStart, Start: &StartOptions{Title: "daily"}}); !r.OK || r.Status.Title != "daily" {
		t.Fatalf("start: %+v", r)
	}
	if r := Handle(ctx, c, Request{Cmd: CmdMeetings}); !r.OK || len(r.Meetings) != 1 {
		t.Fatalf("meetings: %+v", r)
	}
	if r := Handle(ctx, c, Request{Cmd: CmdMeeting, Dir: "/r/a"}); !r.OK || len(r.Events) != 1 {
		t.Fatalf("meeting: %+v", r)
	}
	for _, bad := range []Request{{Cmd: CmdAsk}, {Cmd: "rm -rf"}, {}, {Cmd: CmdStart}, {Cmd: CmdMeeting}, {Cmd: CmdLogout}} {
		if r := Handle(ctx, c, bad); r.OK {
			t.Fatalf("%+v devia falhar", bad)
		}
	}
}

func TestContratoJSON(t *testing.T) {
	b, _ := json.Marshal(Request{V: 1, Cmd: CmdAsk, Text: "oi"})
	if string(b) != `{"v":1,"cmd":"ask","text":"oi"}` {
		t.Errorf("Request mudou: %s. É o contrato do socket com a GUI e o plugin; mudança incompatível → suba api.Version", b)
	}
	b, _ = json.Marshal(Request{V: 1, Cmd: CmdAnswer, QuestionID: 3})
	if string(b) != `{"v":1,"cmd":"answer","question_id":3}` {
		t.Errorf("Request mudou: %s. É o contrato do socket com a GUI e o plugin; mudança incompatível → suba api.Version", b)
	}
	b, _ = json.Marshal(AgentInfo{Name: "grok", Label: "Grok", Installable: true})
	if string(b) != `{"name":"grok","label":"Grok","installed":false,"logged_in":false,"can_logout":false,"installable":true}` {
		t.Errorf("AgentInfo mudou: %s. A janela lê esse formato; mudança incompatível → suba api.Version", b)
	}
	b, _ = json.Marshal(Fail(errors.New("x")))
	if string(b) != `{"v":1,"ok":false,"error":"x"}` {
		t.Errorf("Response mudou: %s. É o contrato do socket com a GUI e o plugin; mudança incompatível → suba api.Version", b)
	}
}
