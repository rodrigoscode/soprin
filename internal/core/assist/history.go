package assist

import (
	"fmt"
	"strings"

	"soprin/internal/core/agent"
)

type Record struct {
	Title string
	When  string
	Text  string
}

const historyBudget = 150_000

// WHY: newest first, so when the budget runs out the oldest meetings are the ones left out.
func HistoryPrompt(question string, records []Record) agent.Prompt {
	var u strings.Builder
	used := 0
	for _, r := range records {
		text := strings.TrimSpace(r.Text)
		if used+len(text) > historyBudget {
			break
		}
		used += len(text)
		fmt.Fprintf(&u, "### %s (%s)\n%s\n\n", r.Title, r.When, text)
	}
	fmt.Fprintf(&u, "Pergunta: %s", question)
	system := "Você responde perguntas sobre as reuniões passadas da pessoa, usando só as notas e transcrições abaixo (mais recentes primeiro). " +
		"Diga de qual reunião e data vem cada informação. Se não estiver nas reuniões, diga que não encontrou. " +
		"Responda em português do Brasil, curto, com \"- \" nos tópicos e **negrito** nos termos-chave."
	return agent.Prompt{System: system, User: u.String()}
}
