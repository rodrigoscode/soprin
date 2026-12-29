package assist

import "strings"

const (
	markQuestion = "PERGUNTA:"
	markNone     = "SEM PERGUNTA"
)

type Trigger int

const (
	Heard Trigger = iota
	Picked
	Asked
)

type Reply struct {
	Relevant bool
	Question string
	Answer   string
}

func ReadReply(t Trigger, raw, question string) Reply {
	raw = strings.TrimSpace(raw)
	if t != Heard {
		return Reply{Relevant: true, Question: question, Answer: raw}
	}
	first, rest, _ := strings.Cut(raw, "\n")
	head := strings.TrimSpace(strings.Trim(strings.TrimSpace(first), "*_#`>"))
	switch upper := strings.ToUpper(head); {
	case strings.HasPrefix(upper, markNone):
		return Reply{}
	case strings.HasPrefix(upper, markQuestion):
		if q := strings.TrimSpace(head[len(markQuestion):]); q != "" {
			question = q
		}
		return Reply{Relevant: true, Question: question, Answer: strings.TrimSpace(rest)}
	}
	// WHY: an agent that ignores the format still answered; showing it beats losing a real question.
	return Reply{Relevant: true, Question: question, Answer: raw}
}
