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
		{AssistStart(at, 7*time.Second, Question{ID: 1, Speaker: Others, Label: "Outros", Text: "Como você faria?"}),
			`{"v":1,"type":"assist.start","at":"2026-12-24T10:00:00Z","t":7,"question":{"id":1,"speaker":"outros","label":"Outros","text":"Como você faria?"}}`},
		{withAgent(MeetingStart(at, "Daily", "/r/d")),
			`{"v":1,"type":"meeting.start","at":"2026-12-24T10:00:00Z","t":0,"meeting":{"title":"Daily","dir":"/r/d","agent":"claude","mode":"entrevista"}}`},
		{AudioLevel(at, 9*time.Second, Me, 812.5),
			`{"v":1,"type":"audio.level","at":"2026-12-24T10:00:00Z","t":9,"level":{"speaker":"voce","rms":812.5}}`},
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

func withAgent(e Event) Event {
	e.Meeting.Agent, e.Meeting.Mode = "claude", "entrevista"
	return e
}
