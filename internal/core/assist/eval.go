package assist

import (
	"bufio"
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"soprin/internal/clock"
	"soprin/internal/core/agent"
	"soprin/internal/core/events"
)

//go:embed eval/perguntas.jsonl
var evalSet []byte

type Want string

const (
	WantAnswer Want = "answer"
	WantIgnore Want = "ignore"
)

type EvalCase struct {
	History   []Line `json:"history"`
	Utterance string `json:"utterance"`
	Want      Want   `json:"want"`
	Why       string `json:"why"`
}

func EvalSet() ([]EvalCase, error) {
	var out []EvalCase
	sc := bufio.NewScanner(bytes.NewReader(evalSet))
	for n := 1; sc.Scan(); n++ {
		var c EvalCase
		if err := json.Unmarshal(sc.Bytes(), &c); err != nil {
			return nil, fmt.Errorf("eval/perguntas.jsonl linha %d: %w", n, err)
		}
		if c.Want != WantAnswer && c.Want != WantIgnore {
			return nil, fmt.Errorf("eval/perguntas.jsonl linha %d: want tem que ser %q ou %q", n, WantAnswer, WantIgnore)
		}
		out = append(out, c)
	}
	return out, sc.Err()
}

type Outcome struct {
	Case     EvalCase
	Gate     bool
	Got      Want
	Question string
	Latency  time.Duration
	Err      error
}

func (o Outcome) Right() bool { return o.Err == nil && o.Got == o.Case.Want }

type Report struct {
	Outcomes []Outcome
}

func (r Report) count(want, got Want) int {
	n := 0
	for _, o := range r.Outcomes {
		if o.Err == nil && o.Case.Want == want && o.Got == got {
			n++
		}
	}
	return n
}

func (r Report) Precision() float64 {
	tp, fp := r.count(WantAnswer, WantAnswer), r.count(WantIgnore, WantAnswer)
	if tp+fp == 0 {
		return 1
	}
	return float64(tp) / float64(tp+fp)
}

func (r Report) Recall() float64 {
	tp, fn := r.count(WantAnswer, WantAnswer), r.count(WantAnswer, WantIgnore)
	if tp+fn == 0 {
		return 1
	}
	return float64(tp) / float64(tp+fn)
}

func (r Report) MeanLatency() time.Duration {
	var sum time.Duration
	n := 0
	for _, o := range r.Outcomes {
		if o.Gate && o.Err == nil {
			sum += o.Latency
			n++
		}
	}
	if n == 0 {
		return 0
	}
	return sum / time.Duration(n)
}

func Evaluate(ctx context.Context, clk clock.Clock, ag agent.Agent, mode Mode, cases []EvalCase, parallel int) Report {
	out := make([]Outcome, len(cases))
	sem := make(chan struct{}, max(parallel, 1))
	var wg sync.WaitGroup
	for i, c := range cases {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			out[i] = judge(ctx, clk, ag, mode, c)
		}()
	}
	wg.Wait()
	return Report{Outcomes: out}
}

func judge(ctx context.Context, clk clock.Clock, ag agent.Agent, mode Mode, c EvalCase) Outcome {
	o := Outcome{Case: c, Got: WantIgnore}
	sentence, ok := Candidate(c.Utterance)
	if !ok {
		return o
	}
	o.Gate = true
	history := append(append([]Line(nil), c.History...), Line{Speaker: events.Others, Text: c.Utterance})
	t0 := clk.Now()
	raw, err := ag.Ask(ctx, BuildPrompt(mode, About{}, history, Request{Trigger: Heard, Question: sentence, Utterance: c.Utterance}))
	o.Latency = clk.Now().Sub(t0)
	if err != nil {
		o.Err = err
		return o
	}
	reply := ReadReply(Heard, raw, sentence)
	if reply.Relevant {
		o.Got, o.Question = WantAnswer, reply.Question
	}
	return o
}
