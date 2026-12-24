package api

import (
	"context"
	"errors"
	"fmt"
	"time"

	"soprinho/internal/core/events"
)

const Version = 1

type Cmd string

const (
	CmdStatus    Cmd = "status"
	CmdStop      Cmd = "stop"
	CmdAnswer    Cmd = "answer"
	CmdAsk       Cmd = "ask"
	CmdStart     Cmd = "start"
	CmdSubscribe Cmd = "subscribe"
	CmdMeetings  Cmd = "meetings"
	CmdMeeting   Cmd = "meeting"
	CmdAgents    Cmd = "agents"
	CmdLogout    Cmd = "logout"
)

type StartOptions struct {
	Title      string   `json:"title,omitempty"`
	Mode       string   `json:"mode,omitempty"`
	Agent      string   `json:"agent,omitempty"`
	Model      string   `json:"model,omitempty"`
	Manual     bool     `json:"manual,omitempty"`
	Profile    []string `json:"profile,omitempty"`
	NoSystem   bool     `json:"no_system,omitempty"`
	Mic        string   `json:"mic,omitempty"`
	System     string   `json:"system,omitempty"`
	PauseMS    int      `json:"pause_ms,omitempty"`
	MaxChunkMS int      `json:"max_chunk_ms,omitempty"`
	File       string   `json:"file,omitempty"`
	Realtime   bool     `json:"realtime,omitempty"`
}

type MeetingInfo struct {
	Dir      string    `json:"dir"`
	Title    string    `json:"title"`
	Start    time.Time `json:"start"`
	Duration float64   `json:"duration"`
	Lines    int       `json:"lines"`
}

type AgentInfo struct {
	Name        string `json:"name"`
	Label       string `json:"label"`
	Installed   bool   `json:"installed"`
	LoggedIn    bool   `json:"logged_in"`
	Detail      string `json:"detail,omitempty"`
	Error       string `json:"error,omitempty"`
	CanLogout   bool   `json:"can_logout"`
	Installable bool   `json:"installable"`
}

type Request struct {
	V     int           `json:"v"`
	Cmd   Cmd           `json:"cmd"`
	Text  string        `json:"text,omitempty"`
	Start *StartOptions `json:"start,omitempty"`
	Dir   string        `json:"dir,omitempty"`
	// WHY: 0 means the latest question, so older clients that never send it keep working.
	QuestionID int    `json:"question_id,omitempty"`
	Agent      string `json:"agent,omitempty"`
}

type Response struct {
	V        int              `json:"v"`
	OK       bool             `json:"ok"`
	Error    string           `json:"error,omitempty"`
	Status   *events.Status   `json:"status,omitempty"`
	Question *events.Question `json:"question,omitempty"`
	Answer   *events.Answer   `json:"answer,omitempty"`
	Meetings []MeetingInfo    `json:"meetings,omitempty"`
	Events   []events.Event   `json:"events,omitempty"`
	Agents   []AgentInfo      `json:"agents,omitempty"`
}

var ErrNoAssistant = errors.New("reunião sem assistente: escolha um agente de IA antes de começar a gravar")

type Controller interface {
	Status() events.Status
	Stop()
	Answer(questionID int) (events.Question, error)
	Ask(ctx context.Context, text string) (events.Answer, error)
	Start(opts StartOptions) (events.Status, error)
	Meetings() ([]MeetingInfo, error)
	Meeting(dir string) ([]events.Event, error)
	Agents(ctx context.Context) []AgentInfo
	Logout(ctx context.Context, agent string) error
}

func Handle(ctx context.Context, c Controller, r Request) Response {
	switch r.Cmd {
	case CmdStart:
		var opts StartOptions
		if r.Start != nil {
			opts = *r.Start
		}
		st, err := c.Start(opts)
		if err != nil {
			return Fail(err)
		}
		return ok(Response{Status: &st})
	case CmdMeetings:
		ms, err := c.Meetings()
		if err != nil {
			return Fail(err)
		}
		return ok(Response{Meetings: ms})
	case CmdMeeting:
		evs, err := c.Meeting(r.Dir)
		if err != nil {
			return Fail(err)
		}
		return ok(Response{Events: evs})
	case CmdAgents:
		return ok(Response{Agents: c.Agents(ctx)})
	case CmdLogout:
		if r.Agent == "" {
			return Fail(errors.New("logout precisa do agente"))
		}
		if err := c.Logout(ctx, r.Agent); err != nil {
			return Fail(err)
		}
		return ok(Response{})
	case CmdStatus:
		st := c.Status()
		return ok(Response{Status: &st})
	case CmdStop:
		c.Stop()
		return ok(Response{})
	case CmdAnswer:
		q, err := c.Answer(r.QuestionID)
		if err != nil {
			return Fail(err)
		}
		return ok(Response{Question: &q})
	case CmdAsk:
		if r.Text == "" {
			return Fail(errors.New("ask precisa de texto"))
		}
		a, err := c.Ask(ctx, r.Text)
		if err != nil {
			return Fail(err)
		}
		return ok(Response{Answer: &a})
	}
	return Fail(fmt.Errorf("comando %q não existe", r.Cmd))
}

func ok(r Response) Response {
	r.V, r.OK = Version, true
	return r
}

func Fail(err error) Response { return Response{V: Version, Error: err.Error()} }
