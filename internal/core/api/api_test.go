package api

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"soprin/internal/core/events"
)

type ctl struct {
	stopped   bool
	noQ       bool
	asked     int
	loggedOut string
	mini      bool
	renamed   string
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
func (c *ctl) Meeting(dir string) (MeetingDetail, error) {
	if dir == "" {
		return MeetingDetail{}, errors.New("qual?")
	}
	return MeetingDetail{Events: []events.Event{{Type: events.TypeMeetingStart}}, Notes: "## Resumo", Context: "pauta", Names: map[string]string{"p1": "Ana"}, Refined: true}, nil
}
func (c *ctl) AskHistory(_ context.Context, agent, model, text string) (events.Answer, error) {
	return events.Answer{Question: text, Text: "na daily", Agent: agent + "/" + model}, nil
}
func (c *ctl) Notes(_ context.Context, dir, template, agent, _ string) (string, error) {
	return dir + ":" + template + ":" + agent, nil
}
func (c *ctl) Templates() []TemplateInfo { return []TemplateInfo{{Name: "geral", Label: "Geral"}} }
func (c *ctl) Mini()                     { c.mini = true }
func (c *ctl) Rename(_ context.Context, dir, person, name string) error {
	c.renamed = dir + ":" + person + "=" + name
	return nil
}
func (c *ctl) Voices(_ context.Context, action string) (VoicesInfo, error) {
	if action == "quebrar" {
		return VoicesInfo{}, errors.New("não")
	}
	return VoicesInfo{Ready: action == VoicesDownload, Known: []string{"Ana"}}, nil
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
	if r := Handle(ctx, c, Request{Cmd: CmdMeeting, Dir: "/r/a"}); !r.OK || len(r.Events) != 1 || r.Notes != "## Resumo" || r.Context != "pauta" {
		t.Fatalf("meeting: %+v", r)
	}
	if r := Handle(ctx, c, Request{Cmd: CmdAsk, Text: "quando?", Scope: ScopeHistory, Agent: "claude", Model: "haiku"}); !r.OK || r.Answer.Text != "na daily" || r.Answer.Agent != "claude/haiku" {
		t.Fatalf("ask no histórico: %+v", r)
	}
	if r := Handle(ctx, c, Request{Cmd: CmdNotes, Dir: "/r/a", Template: "daily", Agent: "grok"}); !r.OK || r.Notes != "/r/a:daily:grok" {
		t.Fatalf("notes: %+v", r)
	}
	if r := Handle(ctx, c, Request{Cmd: CmdTemplates}); !r.OK || len(r.Templates) != 1 {
		t.Fatalf("templates: %+v", r)
	}
	if r := Handle(ctx, c, Request{Cmd: CmdMini}); !r.OK || !c.mini {
		t.Fatalf("mini: %+v", r)
	}
	if r := Handle(ctx, c, Request{Cmd: CmdRename, Dir: "/r/a", Person: "p1", Name: "Ana"}); !r.OK || c.renamed != "/r/a:p1=Ana" {
		t.Fatalf("rename: %+v %q", r, c.renamed)
	}
	if r := Handle(ctx, c, Request{Cmd: CmdVoices, Action: VoicesDownload}); !r.OK || !r.Voices.Ready || r.Voices.Known[0] != "Ana" {
		t.Fatalf("voices: %+v", r)
	}
	if r := Handle(ctx, c, Request{Cmd: CmdVoices, Action: "quebrar"}); r.OK {
		t.Fatalf("voices com erro devia falhar: %+v", r)
	}
	if r := Handle(ctx, c, Request{Cmd: CmdMeeting, Dir: "/r/a"}); r.Names["p1"] != "Ana" || !r.Refined {
		t.Fatalf("meeting sem os nomes: %+v", r)
	}
	for _, bad := range []Request{{Cmd: CmdAsk}, {Cmd: "rm -rf"}, {}, {Cmd: CmdStart}, {Cmd: CmdMeeting}, {Cmd: CmdLogout}, {Cmd: CmdNotes}, {Cmd: CmdRename, Name: "Ana"}} {
		if r := Handle(ctx, c, bad); r.OK {
			t.Fatalf("%+v devia falhar", bad)
		}
	}
}

func TestContratoJSON(t *testing.T) {
	b0, _ := json.Marshal(Request{V: 1, Cmd: CmdRename, Dir: "/r/a", Person: "p1", Name: "Ana"})
	if string(b0) != `{"v":1,"cmd":"rename","dir":"/r/a","person":"p1","name":"Ana"}` {
		t.Errorf("Request mudou: %s. É o contrato do socket com a GUI; mudança incompatível → suba api.Version", b0)
	}
	b0, _ = json.Marshal(Response{V: 1, OK: true, Names: map[string]string{"p1": "Ana"}, Voices: &VoicesInfo{Ready: true, Model: true, ModelMB: 25, Runtime: "/usr/lib/libonnxruntime.so", Known: []string{"Ana"}}, Refined: true})
	if string(b0) != `{"v":1,"ok":true,"names":{"p1":"Ana"},"voices":{"ready":true,"model":true,"model_mb":25,"runtime":"/usr/lib/libonnxruntime.so","known":["Ana"]},"refined":true}` {
		t.Errorf("Response mudou: %s. A janela lê esse formato; mudança incompatível → suba api.Version", b0)
	}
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
	b, _ = json.Marshal(ModelInfo{ID: "haiku", Label: "Haiku", Speed: "fast", Recommended: true})
	if string(b) != `{"id":"haiku","label":"Haiku","speed":"fast","recommended":true}` {
		t.Errorf("ModelInfo mudou: %s. A janela lê esse formato; mudança incompatível → suba api.Version", b)
	}
	b, _ = json.Marshal(Request{V: 1, Cmd: CmdAsk, Text: "oi", Scope: ScopeHistory, Agent: "claude"})
	if string(b) != `{"v":1,"cmd":"ask","text":"oi","agent":"claude","scope":"history"}` {
		t.Errorf("Request mudou: %s. É o contrato do socket com a GUI e o plugin; mudança incompatível → suba api.Version", b)
	}
	b, _ = json.Marshal(Response{V: 1, OK: true, Notes: "## R", Context: "c", Templates: []TemplateInfo{{Name: "geral", Label: "Geral"}}})
	if string(b) != `{"v":1,"ok":true,"notes":"## R","context":"c","templates":[{"name":"geral","label":"Geral"}]}` {
		t.Errorf("Response mudou: %s. A janela lê esse formato; mudança incompatível → suba api.Version", b)
	}
	b, _ = json.Marshal(Fail(errors.New("x")))
	if string(b) != `{"v":1,"ok":false,"error":"x"}` {
		t.Errorf("Response mudou: %s. É o contrato do socket com a GUI e o plugin; mudança incompatível → suba api.Version", b)
	}
}
