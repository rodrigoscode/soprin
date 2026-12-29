package assist

import (
	"fmt"
	"strings"

	"soprin/internal/core/agent"
)

const summaryRules = "Atualize o resumo da reunião juntando o resumo anterior com as falas novas. " +
	"Responda só com o resumo, em português do Brasil, nestas seções, cada uma com \"- \" por item e omitindo as vazias:\n" +
	"**Assuntos**\n**Decisões**\n**Ações** (quem, o quê, prazo se houver)\n**Em aberto** (perguntas sem resposta)\n" +
	"No máximo 15 itens no total; junte e corte o que for menos importante. Não invente nada que não esteja nas falas."

func SummaryPrompt(mode Mode, about About, previous string, lines []Line) agent.Prompt {
	var u strings.Builder
	if p := strings.TrimSpace(previous); p != "" {
		fmt.Fprintf(&u, "Resumo anterior:\n%s\n\n", p)
	}
	u.WriteString("Falas novas:\n")
	for _, l := range lines {
		fmt.Fprintf(&u, "[%s] %s\n", l.Who(), l.Text)
	}
	u.WriteString("\n")
	u.WriteString(summaryRules)
	return agent.Prompt{System: systemPrompt(mode, About{User: about.User, Meeting: about.Meeting}), User: u.String()}
}
