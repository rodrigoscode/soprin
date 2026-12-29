package assist

import (
	"fmt"
	"strings"

	"soprin/internal/core/agent"
	"soprin/internal/core/events"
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
	Speaker events.Speaker `json:"speaker"`
	Person  string         `json:"person,omitempty"`
	Label   string         `json:"label,omitempty"`
	Text    string         `json:"text"`
}

func (l Line) Who() string {
	if l.Label != "" {
		return l.Label
	}
	return l.Speaker.Label()
}

func Named(lines []Line, names map[string]string) []Line {
	for i, l := range lines {
		if n := names[l.Person]; l.Person != "" && n != "" {
			lines[i].Label = n
		}
	}
	return lines
}

const style = "A transcrição vem de reconhecimento de voz e pode ter palavras erradas: entenda pelo contexto. " +
	"Responda em português do Brasil, em no máximo 4 tópicos curtos que dê para ler em 10 segundos. " +
	"Sem introdução, sem repetir a pergunta, sem markdown pesado (só \"- \" nos tópicos e **negrito** nos termos-chave)."

type About struct {
	User     string
	Meeting  string
	Previous string
	Earlier  string
}

func systemPrompt(mode Mode, about About) string {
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
	if m := strings.TrimSpace(about.Meeting); m != "" {
		b.WriteString("\n\nSobre esta reunião (pauta, participantes, anotações do usuário):\n")
		b.WriteString(m)
	}
	if p := strings.TrimSpace(about.Previous); p != "" {
		b.WriteString("\n\nNotas da reunião anterior com este mesmo tema (use para lembrar combinados e pendências):\n")
		b.WriteString(p)
	}
	if p := strings.TrimSpace(about.User); p != "" {
		b.WriteString("\n\nSobre o usuário:\n")
		b.WriteString(p)
	}
	return b.String()
}

type Request struct {
	Trigger   Trigger
	Question  string
	Utterance string
}

const triageRules = "Antes de responder, decida se essa fala pede algo do usuário agora: uma pergunta ou um pedido que ele deveria responder. " +
	"Não pede quando é: pedido para repetir ou checagem de áudio (\"Como?\", \"Hã?\", \"Tá me ouvindo?\"), " +
	"muleta ou pergunta retórica (\"né?\", \"tudo bem?\", \"faz sentido?\"), comentário solto, " +
	"cumprimento, pedido trivial que a pessoa resolve sem ajuda (\"pode compartilhar a tela?\"), " +
	"assunto pessoal ou da casa, fora do tema da reunião, " +
	"ou fala dirigida a outra pessoa, inclusive alguém fora da reunião.\n" +
	"Se não pede, escreva só: " + markNone + "\n" +
	"Se pede, a primeira linha é \"" + markQuestion + " \" seguida da pergunta completa e clara, " +
	"reconstruída pela transcrição se a fala veio cortada; depois, a resposta sugerida."

func BuildPrompt(mode Mode, about About, history []Line, r Request) agent.Prompt {
	var u strings.Builder
	if s := strings.TrimSpace(about.Earlier); s != "" {
		u.WriteString("Resumo do começo da reunião (o que já saiu da transcrição abaixo):\n")
		u.WriteString(s)
		u.WriteString("\n\n")
	}
	if len(history) > 0 {
		u.WriteString("Transcrição recente:\n")
		for _, l := range history {
			fmt.Fprintf(&u, "[%s] %s\n", l.Who(), l.Text)
		}
		u.WriteString("\n")
	}
	switch r.Trigger {
	case Heard:
		fmt.Fprintf(&u, "Última fala de Outros: %q\nTrecho que parece pergunta: %q\n\n%s", r.Utterance, r.Question, triageRules)
	case Picked:
		fmt.Fprintf(&u, "O usuário marcou esta fala de Outros como pergunta: %q\nSugira a resposta.", r.Question)
	case Asked:
		fmt.Fprintf(&u, "O usuário te pergunta, sobre a reunião: %s", r.Question)
	}
	return agent.Prompt{System: systemPrompt(mode, about), User: u.String()}
}
