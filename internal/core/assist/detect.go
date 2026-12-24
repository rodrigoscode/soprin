package assist

import (
	"strings"
	"unicode"
)

func DetectQuestion(text string) (string, bool) {
	sentences := splitSentences(text)
	for i := len(sentences) - 1; i >= 0; i-- {
		s := sentences[i]
		words := normalize(s)
		if len(words) == 0 || rhetorical[strings.Join(words, " ")] {
			continue
		}
		if strings.HasSuffix(s, "?") && len(words) >= 2 {
			return s, true
		}
		if startsWith(words, requests) {
			return s, true
		}
		// WHY: the transcriber punctuates well but sometimes drops a sentence's final mark;
		// an interrogative opener only counts then, since a "." means it judged a statement.
		if !strings.ContainsAny(s[len(s)-1:], ".!") && startsWith(words, interrogatives) {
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

var notQuestion = phrases(
	"como eu disse", "como eu falei", "como falei", "como disse", "como voce sabe",
	"como voce viu", "como voce disse", "como voce falou", "como a gente viu", "como a gente falou",
	"como sempre", "como assim", "quando eu", "onde eu", "pode ser", "pode deixar", "o que eu",
	"quem sabe",
)

var rhetorical = map[string]bool{
	"ne": true, "certo": true, "ok": true, "entendeu": true, "beleza": true, "sabe": true,
	"tudo bem": true, "pode ser": true, "faz sentido": true, "ta bom": true, "ta": true,
	"tranquilo": true, "combinado": true, "alo": true, "oi": true, "me ouve": true,
	"ta me ouvindo": true, "consegue me ouvir": true, "da pra ouvir": true,
}

var fillers = map[string]bool{
	"e": true, "entao": true, "ta": true, "ok": true, "beleza": true, "legal": true, "certo": true,
	"agora": true, "bom": true, "olha": true, "entendi": true, "perfeito": true, "otimo": true,
	"show": true, "hum": true, "ah": true, "tipo": true, "mas": true, "bem": true, "aham": true,
	"uhum": true, "interessante": true, "joia": true, "massa": true, "agora sim": true,
}

func startsWith(words []string, openers [][]string) bool {
	for i := range words {
		rest := words[i:]
		if hasPrefix(rest, notQuestion) {
			return false
		}
		if hasPrefix(rest, openers) {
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
