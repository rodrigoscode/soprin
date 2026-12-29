package api

import (
	"context"
	"errors"
	"fmt"
	"time"

	"soprin/internal/core/events"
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
	CmdNotes     Cmd = "notes"
	CmdTemplates Cmd = "templates"
	CmdMini      Cmd = "mini"
	CmdRename    Cmd = "rename"
	CmdVoices    Cmd = "voices"
)

const (
	VoicesDownload = "download"
	VoicesForget   = "forget"
)

type VoicesInfo struct {
	Ready   bool     `json:"ready"`
	Model   bool     `json:"model"`
	ModelMB int      `json:"model_mb"`
	Runtime string   `json:"runtime,omitempty"`
	Error   string   `json:"error,omitempty"`
	Known   []string `json:"known,omitempty"`
}

type StartOptions struct {
	Title      string   `json:"title,omitempty"`
	Mode       string   `json:"mode,omitempty"`
	Agent      string   `json:"agent,omitempty"`
	Model      string   `json:"model,omitempty"`
	Manual     bool     `json:"manual,omitempty"`
	Profile    []string `json:"profile,omitempty"`
	Context    string   `json:"context,omitempty"`
	Template   string   `json:"template,omitempty"`
	NoNotes    bool     `json:"no_notes,omitempty"`
	NoVoices   bool     `json:"no_voices,omitempty"`
	NoSystem   bool     `json:"no_system,omitempty"`
	Mic        string   `json:"mic,omitempty"`
	System     string   `json:"system,omitempty"`
	PauseMS    int      `json:"pause_ms,omitempty"`
	MaxChunkMS int      `json:"max_chunk_ms,omitempty"`
	File       string   `json:"file,omitempty"`
	Realtime   bool     `json:"realtime,omitempty"`
	// WHY: "flow" (Wispr Flow records and transcribes word by word) or "superwhisper" (Soprin records, Superwhisper transcribes); empty picks flow when installed.
	Engine string `json:"engine,omitempty"`
}

type MeetingInfo struct {
	Dir      string    `json:"dir"`
	Title    string    `json:"title"`
	Start    time.Time `json:"start"`
	Duration float64   `json:"duration"`
	Lines    int       `json:"lines"`
}

type AgentInfo struct {
	Name        string      `json:"name"`
	Label       string      `json:"label"`
	Installed   bool        `json:"installed"`
	LoggedIn    bool        `json:"logged_in"`
	Detail      string      `json:"detail,omitempty"`
	Error       string      `json:"error,omitempty"`
	CanLogout   bool        `json:"can_logout"`
	Installable bool        `json:"installable"`
	Models      []ModelInfo `json:"models,omitempty"`
}

type ModelInfo struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Speed       string `json:"speed"`
	Note        string `json:"note,omitempty"`
	Recommended bool   `json:"recommended,omitempty"`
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
	Model      string `json:"model,omitempty"`
	Template   string `json:"template,omitempty"`
	// WHY: "history" makes ask answer from every past meeting instead of the one recording.
	Scope  string `json:"scope,omitempty"`
	Person string `json:"person,omitempty"`
	Name   string `json:"name,omitempty"`
	Action string `json:"action,omitempty"`
}

const ScopeHistory = "history"

type TemplateInfo struct {
	Name  string `json:"name"`
	Label string `json:"label"`
}

type MeetingDetail struct {
	Events  []events.Event
	Notes   string
	Context string
	Names   map[string]string
	Refined bool
}

type Response struct {
	V         int               `json:"v"`
	OK        bool              `json:"ok"`
	Error     string            `json:"error,omitempty"`
	Status    *events.Status    `json:"status,omitempty"`
	Question  *events.Question  `json:"question,omitempty"`
	Answer    *events.Answer    `json:"answer,omitempty"`
	Meetings  []MeetingInfo     `json:"meetings,omitempty"`
	Events    []events.Event    `json:"events,omitempty"`
	Agents    []AgentInfo       `json:"agents,omitempty"`
	Notes     string            `json:"notes,omitempty"`
	Context   string            `json:"context,omitempty"`
	Templates []TemplateInfo    `json:"templates,omitempty"`
	Names     map[string]string `json:"names,omitempty"`
	Voices    *VoicesInfo       `json:"voices,omitempty"`
	// WHY: the transcript in events is the one Wispr Flow refined after the meeting, not the live one.
	Refined bool `json:"refined,omitempty"`
}

var ErrNoAssistant = errors.New("reunião sem assistente: escolha um agente de IA antes de começar a gravar")

type Controller interface {
	Status() events.Status
	Stop()
	Answer(questionID int) (events.Question, error)
	Ask(ctx context.Context, text string) (events.Answer, error)
	Start(opts StartOptions) (events.Status, error)
	Meetings() ([]MeetingInfo, error)
	Meeting(dir string) (MeetingDetail, error)
	Agents(ctx context.Context) []AgentInfo
	Logout(ctx context.Context, agent string) error
	AskHistory(ctx context.Context, agent, model, text string) (events.Answer, error)
	Notes(ctx context.Context, dir, template, agent, model string) (string, error)
	Templates() []TemplateInfo
	Mini()
	Rename(ctx context.Context, dir, person, name string) error
	Voices(ctx context.Context, action string) (VoicesInfo, error)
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
		d, err := c.Meeting(r.Dir)
		if err != nil {
			return Fail(err)
		}
		return ok(Response{Events: d.Events, Notes: d.Notes, Context: d.Context, Names: d.Names, Refined: d.Refined})
	case CmdNotes:
		if r.Dir == "" {
			return Fail(errors.New("notes precisa da pasta da reunião"))
		}
		text, err := c.Notes(ctx, r.Dir, r.Template, r.Agent, r.Model)
		if err != nil {
			return Fail(err)
		}
		return ok(Response{Notes: text})
	case CmdTemplates:
		return ok(Response{Templates: c.Templates()})
	case CmdMini:
		c.Mini()
		return ok(Response{})
	case CmdRename:
		if r.Person == "" {
			return Fail(errors.New("rename precisa da pessoa (p1, p2…)"))
		}
		if err := c.Rename(ctx, r.Dir, r.Person, r.Name); err != nil {
			return Fail(err)
		}
		return ok(Response{})
	case CmdVoices:
		v, err := c.Voices(ctx, r.Action)
		if err != nil {
			return Fail(err)
		}
		return ok(Response{Voices: &v})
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
		ask := c.Ask
		if r.Scope == ScopeHistory {
			ask = func(ctx context.Context, text string) (events.Answer, error) {
				return c.AskHistory(ctx, r.Agent, r.Model, text)
			}
		}
		a, err := ask(ctx, r.Text)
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
