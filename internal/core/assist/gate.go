package assist

import (
	"strings"
	"unicode"
)

// WHY: the gate only spends an agent call; the agent, reading the conversation, decides
// whether the line asks something of the user (see triageRules). So the gate errs toward
// letting a line through: dropping a real question here is the one mistake nothing fixes.
func Candidate(text string) (string, bool) {
	sentences := splitSentences(text)
	for i := len(sentences) - 1; i >= 0; i-- {
		s := sentences[i]
		words := normalize(s)
		if len(words) == 0 || backchannel[strings.Join(words, " ")] {
			continue
		}
		if strings.HasSuffix(s, "?") {
			return s, true
		}
		if opens(words, requests) {
			return s, true
		}
		if !strings.ContainsAny(s[len(s)-1:], ".!") && (opens(words, interrogatives) || closes(words)) {
			return s, true
		}
	}
	return "", false
}

var interrogatives = phrases(
	"como", "qual", "quais", "quando", "onde", "aonde", "quem",
	"quanto", "quantos", "quanta", "quantas", "o que", "por que", "pra que", "para que",
	"sera que", "e se", "tem como", "voce ja", "voce tem", "voce acha", "ja trabalhou", "ja usou",
)

var requests = phrases(
	"voce pode", "voce poderia", "pode", "poderia", "consegue", "voce consegue",
	"me fala", "me conta", "me explica", "me diz", "me diga", "fala sobre", "fale sobre",
	"conta pra gente", "conte", "explique", "explica", "descreva", "imagine que",
)

var backchannel = map[string]bool{
	"ne": true, "ok": true, "beleza": true, "certo": true, "ta": true, "uhum": true, "aham": true,
	"hum": true, "ah": true, "tudo bem": true, "ta bom": true, "entendi": true, "alo": true,
}

var fillers = map[string]bool{
	"e": true, "entao": true, "ta": true, "ok": true, "beleza": true, "legal": true, "certo": true,
	"agora": true, "bom": true, "olha": true, "entendi": true, "perfeito": true, "otimo": true,
	"show": true, "hum": true, "ah": true, "tipo": true, "mas": true, "bem": true, "aham": true,
	"uhum": true, "interessante": true, "joia": true, "massa": true, "ai": true, "pois": true,
}

func closes(words []string) bool {
	return hasPrefix(words[len(words)-1:], interrogatives)
}

func opens(words []string, openers [][]string) bool {
	for i := range words {
		if hasPrefix(words[i:], openers) {
			return true
		}
		if !fillers[words[i]] {
			return false
		}
	}
	return false
}

func hasPrefix(words []string, list [][]string) bool {
	for _, p := range list {
		if len(words) >= len(p) && equal(words[:len(p)], p) {
			return true
		}
	}
	return false
}

func equal(a, b []string) bool {
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func phrases(ps ...string) [][]string {
	out := make([][]string, len(ps))
	for i, p := range ps {
		out[i] = strings.Fields(p)
	}
	return out
}

func splitSentences(text string) []string {
	var out []string
	start := 0
	for i, r := range text {
		if r == '.' || r == '!' || r == '?' {
			if s := strings.TrimSpace(text[start : i+1]); s != "" {
				out = append(out, s)
			}
			start = i + 1
		}
	}
	if s := strings.TrimSpace(text[start:]); s != "" {
		out = append(out, s)
	}
	return out
}

var unaccent = strings.NewReplacer(
	"á", "a", "à", "a", "â", "a", "ã", "a", "é", "e", "ê", "e", "í", "i",
	"ó", "o", "ô", "o", "õ", "o", "ú", "u", "ü", "u", "ç", "c",
)

func normalize(s string) []string {
	s = unaccent.Replace(strings.ToLower(s))
	return strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
}
