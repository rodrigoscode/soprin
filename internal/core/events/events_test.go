package events

import (
	"encoding/json"
	"errors"
	"testing"
	"time"
)

func TestContratoJSON(t *testing.T) {
	at := time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)
	cases := []struct {
		e    Event
		want string
	}{
		{MeetingStart(at, "Daily", "/r/d"),
			`{"v":1,"type":"meeting.start","at":"2026-12-24T10:00:00Z","t":0,"meeting":{"title":"Daily","dir":"/r/d"}}`},
		{MeetingStop(at, 90*time.Second, "Daily", "/r/d"),
			`{"v":1,"type":"meeting.stop","at":"2026-12-24T10:00:00Z","t":90,"meeting":{"title":"Daily","dir":"/r/d","duration":90}}`},
		{NewUtterance(at, 5*time.Second, Others, time.Second, 3*time.Second, "oi", "outros-0001.wav", 800*time.Millisecond),
			`{"v":1,"type":"utterance","at":"2026-12-24T10:00:00Z","t":5,"utterance":{"speaker":"outros","label":"Outros","start":1,"end":3,"text":"oi","chunk":"outros-0001.wav","latency_ms":800}}`},
		{ChunkError(at, 5*time.Second, "voce-0002.wav", errors.New("falhou")),
			`{"v":1,"type":"chunk.error","at":"2026-12-24T10:00:00Z","t":5,"error":{"chunk":"voce-0002.wav","message":"falhou"}}`},
		{QuestionDetected(at, 6*time.Second, Question{ID: 1, Speaker: Others, Text: "Como você faria?"}),
			`{"v":1,"type":"question.detected","at":"2026-12-24T10:00:00Z","t":6,"question":{"id":1,"speaker":"outros","label":"Outros","text":"Como você faria?"}}`},
		{NewAnswer(at, 8*time.Second, Answer{QuestionID: 1, Question: "Como você faria?", Text: "Assim.", Agent: "claude", Mode: "entrevista", LatencyMS: 1400}),
			`{"v":1,"type":"assist.answer","at":"2026-12-24T10:00:00Z","t":8,"answer":{"question_id":1,"question":"Como você faria?","text":"Assim.","agent":"claude","mode":"entrevista","latency_ms":1400}}`},
		{AssistDismissed(at, 7*time.Second, Question{ID: 2, Speaker: Others, Label: "Outros", Text: "Como?"}),
			`{"v":1,"type":"assist.dismissed","at":"2026-12-24T10:00:00Z","t":7,"question":{"id":2,"speaker":"outros","label":"Outros","text":"Como?"}}`},
		{AssistStart(at, 7*time.Second, Question{ID: 1, Speaker: Others, Label: "Outros", Text: "Como você faria?"}),
			`{"v":1,"type":"assist.start","at":"2026-12-24T10:00:00Z","t":7,"question":{"id":1,"speaker":"outros","label":"Outros","text":"Como você faria?"}}`},
		{withAgent(MeetingStart(at, "Daily", "/r/d")),
			`{"v":1,"type":"meeting.start","at":"2026-12-24T10:00:00Z","t":0,"meeting":{"title":"Daily","dir":"/r/d","agent":"claude","mode":"entrevista"}}`},
		{AudioLevel(at, 9*time.Second, Me, 812.5),
			`{"v":1,"type":"audio.level","at":"2026-12-24T10:00:00Z","t":9,"level":{"speaker":"voce","rms":812.5}}`},
		{SummaryUpdated(at, 600*time.Second, "- **Decisões**: migrar", 60),
			`{"v":1,"type":"summary.updated","at":"2026-12-24T10:00:00Z","t":600,"summary":{"text":"- **Decisões**: migrar","lines":60}}`},
		{NotesStart(at, "Daily", "/r/d", "geral"),
			`{"v":1,"type":"notes.start","at":"2026-12-24T10:00:00Z","t":0,"meeting":{"title":"Daily","dir":"/r/d"},"notes":{"template":"geral"}}`},
		{NotesReady(at, "Daily", "/r/d", "geral", "## Resumo"),
			`{"v":1,"type":"notes.ready","at":"2026-12-24T10:00:00Z","t":0,"meeting":{"title":"Daily","dir":"/r/d"},"notes":{"template":"geral","text":"## Resumo"}}`},
		{NotesError(at, "Daily", "/r/d", errors.New("timeout")),
			`{"v":1,"type":"notes.error","at":"2026-12-24T10:00:00Z","t":0,"meeting":{"title":"Daily","dir":"/r/d"},"error":{"message":"timeout"}}`},
		{Mini(at), `{"v":1,"type":"ui.mini","at":"2026-12-24T10:00:00Z","t":0}`},
		{PartialUtterance(at, 5*time.Second, Me, time.Second, 2*time.Second, "Está funcion"),
			`{"v":1,"type":"utterance.partial","at":"2026-12-24T10:00:00Z","t":5,"utterance":{"speaker":"voce","label":"Você","start":1,"end":2,"text":"Está funcion","chunk":"","latency_ms":0}}`},
		{withPerson(NewUtterance(at, 5*time.Second, Others, time.Second, 3*time.Second, "oi", "outros-0001.wav", 800*time.Millisecond)),
			`{"v":1,"type":"utterance","at":"2026-12-24T10:00:00Z","t":5,"utterance":{"speaker":"outros","person":"p2","label":"Pessoa 2","start":1,"end":3,"text":"oi","chunk":"outros-0001.wav","latency_ms":800}}`},
		{QuestionDetected(at, 6*time.Second, Question{ID: 1, Speaker: Others, Person: "p2", Label: "Ana", Text: "E aí?"}),
			`{"v":1,"type":"question.detected","at":"2026-12-24T10:00:00Z","t":6,"question":{"id":1,"speaker":"outros","person":"p2","label":"Ana","text":"E aí?"}}`},
		{PersonNamed(at, "/r/d", "p2", "Ana"),
			`{"v":1,"type":"person.named","at":"2026-12-24T10:00:00Z","t":0,"meeting":{"title":"","dir":"/r/d"},"person":{"id":"p2","name":"Ana"}}`},
		{withPrevious(MeetingStart(at, "Daily", "/r/d")),
			`{"v":1,"type":"meeting.start","at":"2026-12-24T10:00:00Z","t":0,"meeting":{"title":"Daily","dir":"/r/d","previous":"Daily 23/12"}}`},
		{AssistError(at, 8*time.Second, 1, errors.New("timeout")),
			`{"v":1,"type":"assist.error","at":"2026-12-24T10:00:00Z","t":8,"error":{"question_id":1,"message":"timeout"}}`},
	}
	for _, c := range cases {
		b, err := json.Marshal(c.e)
		if err != nil {
			t.Fatal(err)
		}
		if string(b) != c.want {
			t.Errorf("%s mudou de formato. Este JSON é o contrato lido por plugins, barra e GUI: "+
				"campo novo opcional → atualize o esperado aqui; renomear, remover ou mudar tipo → suba SchemaVersion.\n tem   %s\n quero %s",
				c.e.Type, b, c.want)
		}
	}
}

func withPerson(e Event) Event {
	e.Utterance.Person, e.Utterance.Label = "p2", "Pessoa 2"
	return e
}

func withPrevious(e Event) Event {
	e.Meeting.Previous = "Daily 23/12"
	return e
}

func withAgent(e Event) Event {
	e.Meeting.Agent, e.Meeting.Mode = "claude", "entrevista"
	return e
}
