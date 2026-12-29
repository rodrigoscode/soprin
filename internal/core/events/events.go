package events

import (
	"errors"
	"time"
)

const SchemaVersion = 1

type Speaker string

const (
	Me     Speaker = "voce"
	Others Speaker = "outros"
)

func (s Speaker) Label() string {
	switch s {
	case Me:
		return "Você"
	case Others:
		return "Outros"
	default:
		return string(s)
	}
}

type Type string

const (
	TypeMeetingStart Type = "meeting.start"
	TypeMeetingStop  Type = "meeting.stop"
	TypeUtterance    Type = "utterance"
	TypeChunkError   Type = "chunk.error"
	TypeQuestion     Type = "question.detected"
	TypeAssistStart  Type = "assist.start"
	TypeAnswer       Type = "assist.answer"
	TypeAssistError  Type = "assist.error"
	TypeDismissed    Type = "assist.dismissed"
	TypeLevel        Type = "audio.level"
	TypeSummary      Type = "summary.updated"
	TypeNotesStart   Type = "notes.start"
	TypeNotesReady   Type = "notes.ready"
	TypeNotesError   Type = "notes.error"
	TypeMini         Type = "ui.mini"
	TypePersonNamed  Type = "person.named"
	TypePartial      Type = "utterance.partial"
)

// WHY: these are for live subscribers only; levels and partial lines are too many to keep, and notes and ui.mini arrive after events.jsonl is closed or are not part of the meeting.
func (t Type) SocketOnly() bool {
	switch t {
	case TypeLevel, TypePartial, TypeNotesStart, TypeNotesReady, TypeNotesError, TypeMini, TypePersonNamed:
		return true
	}
	return false
}

type Sink interface {
	Emit(Event) error
}

type Event struct {
	V         int        `json:"v"`
	Type      Type       `json:"type"`
	At        time.Time  `json:"at"`
	T         float64    `json:"t"`
	Meeting   *Meeting   `json:"meeting,omitempty"`
	Utterance *Utterance `json:"utterance,omitempty"`
	Error     *Error     `json:"error,omitempty"`
	Question  *Question  `json:"question,omitempty"`
	Answer    *Answer    `json:"answer,omitempty"`
	Level     *Level     `json:"level,omitempty"`
	Summary   *Summary   `json:"summary,omitempty"`
	Notes     *Notes     `json:"notes,omitempty"`
	Person    *Person    `json:"person,omitempty"`
}

type Person struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Summary struct {
	Text  string `json:"text"`
	Lines int    `json:"lines"`
}

type Notes struct {
	Template string `json:"template"`
	Text     string `json:"text,omitempty"`
}

type Level struct {
	Speaker Speaker `json:"speaker"`
	RMS     float64 `json:"rms"`
}

type Question struct {
	ID      int     `json:"id"`
	Speaker Speaker `json:"speaker"`
	Person  string  `json:"person,omitempty"`
	Label   string  `json:"label"`
	Text    string  `json:"text"`
}

type Answer struct {
	QuestionID int    `json:"question_id,omitempty"`
	Question   string `json:"question"`
	Text       string `json:"text"`
	Agent      string `json:"agent"`
	Mode       string `json:"mode"`
	LatencyMS  int64  `json:"latency_ms"`
}

type Meeting struct {
	Title    string  `json:"title"`
	Dir      string  `json:"dir"`
	Duration float64 `json:"duration,omitempty"`
	Agent    string  `json:"agent,omitempty"`
	Mode     string  `json:"mode,omitempty"`
	Previous string  `json:"previous,omitempty"`
}

type Utterance struct {
	Speaker   Speaker `json:"speaker"`
	Person    string  `json:"person,omitempty"`
	Label     string  `json:"label"`
	Start     float64 `json:"start"`
	End       float64 `json:"end"`
	Text      string  `json:"text"`
	Chunk     string  `json:"chunk"`
	LatencyMS int64   `json:"latency_ms"`
}

type Error struct {
	Chunk      string `json:"chunk,omitempty"`
	QuestionID int    `json:"question_id,omitempty"`
	Message    string `json:"message"`
}

func base(t Type, at time.Time, since time.Duration) Event {
	return Event{V: SchemaVersion, Type: t, At: at, T: since.Seconds()}
}

func MeetingStart(at time.Time, title, dir string) Event {
	e := base(TypeMeetingStart, at, 0)
	e.Meeting = &Meeting{Title: title, Dir: dir}
	return e
}

func MeetingStop(at time.Time, since time.Duration, title, dir string) Event {
	e := base(TypeMeetingStop, at, since)
	e.Meeting = &Meeting{Title: title, Dir: dir, Duration: since.Seconds()}
	return e
}

func NewUtterance(at time.Time, since time.Duration, sp Speaker, start, end time.Duration, text, chunk string, latency time.Duration) Event {
	e := base(TypeUtterance, at, since)
	e.Utterance = &Utterance{
		Speaker: sp, Label: sp.Label(), Start: start.Seconds(), End: end.Seconds(),
		Text: text, Chunk: chunk, LatencyMS: latency.Milliseconds(),
	}
	return e
}

// WHY: the line being spoken, rewritten word by word until its utterance arrives; empty text means it is gone.
func PartialUtterance(at time.Time, since time.Duration, sp Speaker, start, end time.Duration, text string) Event {
	e := base(TypePartial, at, since)
	e.Utterance = &Utterance{Speaker: sp, Label: sp.Label(), Start: start.Seconds(), End: end.Seconds(), Text: text}
	return e
}

func PersonNamed(at time.Time, dir, id, name string) Event {
	e := base(TypePersonNamed, at, 0)
	e.Meeting = &Meeting{Dir: dir}
	e.Person = &Person{ID: id, Name: name}
	return e
}

func ChunkError(at time.Time, since time.Duration, chunk string, err error) Event {
	e := base(TypeChunkError, at, since)
	e.Error = &Error{Chunk: chunk, Message: err.Error()}
	return e
}

func QuestionDetected(at time.Time, since time.Duration, q Question) Event {
	e := base(TypeQuestion, at, since)
	if q.Label == "" {
		q.Label = q.Speaker.Label()
	}
	e.Question = &q
	return e
}

func AssistStart(at time.Time, since time.Duration, q Question) Event {
	e := base(TypeAssistStart, at, since)
	e.Question = &q
	return e
}

func AssistDismissed(at time.Time, since time.Duration, q Question) Event {
	e := base(TypeDismissed, at, since)
	e.Question = &q
	return e
}

func NewAnswer(at time.Time, since time.Duration, a Answer) Event {
	e := base(TypeAnswer, at, since)
	e.Answer = &a
	return e
}

// WHY: levels feed live meters ten times a second; they go to subscribers only, never to events.jsonl.
func AudioLevel(at time.Time, since time.Duration, sp Speaker, rms float64) Event {
	e := base(TypeLevel, at, since)
	e.Level = &Level{Speaker: sp, RMS: rms}
	return e
}

func SummaryUpdated(at time.Time, since time.Duration, text string, lines int) Event {
	e := base(TypeSummary, at, since)
	e.Summary = &Summary{Text: text, Lines: lines}
	return e
}

// WHY: notes are written after meeting.stop, when events.jsonl is closed; these go to subscribers only.
func NotesStart(at time.Time, title, dir, template string) Event {
	e := base(TypeNotesStart, at, 0)
	e.Meeting = &Meeting{Title: title, Dir: dir}
	e.Notes = &Notes{Template: template}
	return e
}

func NotesReady(at time.Time, title, dir, template, text string) Event {
	e := base(TypeNotesReady, at, 0)
	e.Meeting = &Meeting{Title: title, Dir: dir}
	e.Notes = &Notes{Template: template, Text: text}
	return e
}

func NotesError(at time.Time, title, dir string, err error) Event {
	e := base(TypeNotesError, at, 0)
	e.Meeting = &Meeting{Title: title, Dir: dir}
	e.Error = &Error{Message: err.Error()}
	return e
}

// WHY: a global shortcut runs soprin mini; the window that shows the compact view only hears it through the socket.
func Mini(at time.Time) Event { return base(TypeMini, at, 0) }

type Tee []Sink

func (t Tee) Emit(e Event) error {
	var errs []error
	for _, s := range t {
		if err := s.Emit(e); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func AssistError(at time.Time, since time.Duration, questionID int, err error) Event {
	e := base(TypeAssistError, at, since)
	e.Error = &Error{QuestionID: questionID, Message: err.Error()}
	return e
}

type Status struct {
	V         int     `json:"v"`
	Recording bool    `json:"recording"`
	Title     string  `json:"title"`
	Dir       string  `json:"dir"`
	Elapsed   float64 `json:"elapsed"`
	Lines     int     `json:"lines"`
	Pending   int     `json:"pending"`
	PID       int     `json:"pid"`
	Last      []Line  `json:"last"`
	Agent     string  `json:"agent,omitempty"`
	Mode      string  `json:"mode,omitempty"`
	Previous  string  `json:"previous,omitempty"`
}

type Line struct {
	Speaker Speaker `json:"speaker"`
	Person  string  `json:"person,omitempty"`
	Label   string  `json:"label"`
	Text    string  `json:"text"`
}
