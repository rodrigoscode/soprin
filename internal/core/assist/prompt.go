package assist

import (
	"fmt"
	"strings"

	"soprinho/internal/core/agent"
	"soprinho/internal/core/events"
)

type Mode string

const (
	Meeting   Mode = "reuniao"
	Interview Mode = "entrevista"
)

func ParseMode(s string) (Mode, error) {
	switch m := Mode(s); m {
	case Meeting, Interview:
		return m, nil
	}
	return "", fmt.Errorf("modo %q não existe: use %q ou %q", s, Meeting, Interview)
}

type Line struct {
	Speaker events.Speaker
	Text    string
}

const style = "A transcrição vem de reconhecimento de voz e pode ter palavras erradas: entenda pelo contexto. " +
	"Responda em português do Brasil, em no máximo 4 tópicos curtos que dê para ler em 10 segundos. " +
	"Sem introdução, sem repetir a pergunta, sem markdown pesado (só \"- \" nos tópicos e **negrito** nos termos-chave)."

func systemPrompt(mode Mode, profile string) string {
	var b strings.Builder
	switch mode {
	case Interview:
		b.WriteString("Você ajuda, ao vivo e discretamente, um candidato numa entrevista. Na transcrição ele é \"Você\"; o entrevistador é \"Outros\". " +
			"Sugira o que o candidato pode falar, na primeira pessoa, natural e seguro. " +
			"Use só experiências que estejam no perfil abaixo; se faltar informação, dê uma boa resposta genérica sem inventar fatos sobre ele. ")
	default:
		b.WriteString("Você ajuda, ao vivo e discretamente, uma pessoa numa reunião. Na transcrição ela é \"Você\"; os demais são \"Outros\". " +
			"Sugira o que ela pode responder ou considerar. ")
	}
	b.WriteString(style)
	if p := strings.TrimSpace(profile); p != "" {
		b.WriteString("\n\nSobre o usuário:\n")
		b.WriteString(p)
	}
	return b.String()
}

func BuildPrompt(mode Mode, profile string, history []Line, question string, askedByUser bool) agent.Prompt {
	var u strings.Builder
	if len(history) > 0 {
		u.WriteString("Transcrição recente:\n")
		for _, l := range history {
			fmt.Fprintf(&u, "[%s] %s\n", l.Speaker.Label(), l.Text)
		}
		u.WriteString("\n")
	}
	if askedByUser {
		fmt.Fprintf(&u, "O usuário te pergunta, sobre a reunião: %s", question)
	} else {
		fmt.Fprintf(&u, "Pergunta detectada (de Outros): %q\nSugira a resposta.", question)
	}
	return agent.Prompt{System: systemPrompt(mode, profile), User: u.String()}
}
