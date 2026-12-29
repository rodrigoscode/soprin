package assist

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"soprin/internal/core/agent"
)

var ErrEmptyNotes = errors.New("o agente não escreveu as notas")

type Template struct {
	Name  string
	Label string
	Body  string
}

const DefaultTemplate = "geral"

func BuiltinTemplates() []Template {
	return []Template{
		{Name: "geral", Label: "Geral", Body: "## Resumo\n3 a 5 linhas com o essencial.\n\n## Decisões\n\n## Ações\n- [ ] quem — o quê — prazo\n\n## Perguntas em aberto\n\n## Próximos passos"},
		{Name: "1-1", Label: "1:1", Body: "## Como a pessoa está\n\n## Assuntos\n\n## Feedback dado e recebido\n\n## Combinados\n- [ ] quem — o quê — prazo\n\n## Para a próxima conversa"},
		{Name: "daily", Label: "Daily", Body: "## Por pessoa\nO que fez, o que vai fazer.\n\n## Bloqueios\n\n## Ações\n- [ ] quem — o quê"},
		{Name: "entrevista", Label: "Entrevista", Body: "## Perguntas feitas e como respondi\n\n## O que foi bem\n\n## O que melhorar\n\n## Sobre a empresa e a vaga\n\n## Próximos passos do processo"},
		{Name: "cliente", Label: "Cliente / vendas", Body: "## Contexto do cliente\n\n## Dores e necessidades\n\n## Objeções e dúvidas\n\n## O que foi prometido\n- [ ] quem — o quê — prazo\n\n## Próximos passos"},
	}
}

func DefaultTemplateFor(mode Mode) string {
	if mode == Interview {
		return "entrevista"
	}
	return DefaultTemplate
}

func FindTemplate(all []Template, name string) (Template, error) {
	for _, t := range all {
		if t.Name == name {
			return t, nil
		}
	}
	names := make([]string, 0, len(all))
	for _, t := range all {
		names = append(names, t.Name)
	}
	return Template{}, fmt.Errorf("modelo %q não existe: use %s", name, strings.Join(names, ", "))
}

const notesRules = "Escreva as notas desta reunião em Markdown, em português do Brasil, seguindo o modelo abaixo: " +
	"mantenha os títulos do modelo, preencha com o que foi dito e omita seções sem conteúdo. " +
	"Seja específico (nomes, números, datas) e curto. A transcrição vem de reconhecimento de voz: corrija palavras pelo contexto. " +
	"Não invente nada que não esteja na transcrição ou no contexto. Responda só com as notas, sem introdução."

func NotesPrompt(mode Mode, t Template, about About, title string, lines []Line) agent.Prompt {
	var u strings.Builder
	fmt.Fprintf(&u, "Reunião: %s\n\nTranscrição completa:\n", title)
	for _, l := range lines {
		fmt.Fprintf(&u, "[%s] %s\n", l.Who(), l.Text)
	}
	fmt.Fprintf(&u, "\n%s\n\nModelo:\n%s", notesRules, t.Body)
	system := "Você organiza as notas de uma reunião para quem participou dela. Na transcrição a pessoa é \"Você\"; os demais são \"Outros\"."
	if mode == Interview {
		system = "Você organiza as notas de uma entrevista para o candidato. Na transcrição ele é \"Você\"; o entrevistador é \"Outros\"."
	}
	if m := strings.TrimSpace(about.Meeting); m != "" {
		system += "\n\nContexto que a pessoa deu antes da reunião:\n" + m
	}
	return agent.Prompt{System: system, User: u.String()}
}

func WriteNotes(ctx context.Context, ag agent.Agent, mode Mode, t Template, about About, title string, lines []Line) (string, error) {
	if len(lines) == 0 {
		return "", errors.New("a reunião não tem falas transcritas")
	}
	raw, err := ag.Ask(ctx, NotesPrompt(mode, t, about, title, lines))
	if err != nil {
		return "", err
	}
	text := strings.TrimSpace(raw)
	if text == "" {
		return "", ErrEmptyNotes
	}
	return text, nil
}
