package main

import (
	"regexp"
	"strings"
	"unicode"
)

var allowedPrefix = regexp.MustCompile(`^(WHY|SAFETY|TODO\([^)]+\)):\s+\S`)

func Problem(body string) string {
	body = strings.TrimSpace(body)
	if !allowedPrefix.MatchString(body) {
		return "fora do padrão"
	}
	if Portuguese(body) {
		return "em português"
	}
	return ""
}

var ptWords = map[string]bool{
	"que": true, "para": true, "não": true, "nao": true, "uma": true, "com": true, "sem": true,
	"isso": true, "esse": true, "essa": true, "pelo": true, "pela": true, "quando": true,
	"também": true, "são": true, "está": true, "dos": true, "das": true, "mais": true,
	"quem": true, "aqui": true, "onde": true, "porque": true, "então": true, "ainda": true,
	"depois": true, "antes": true, "sempre": true, "nunca": true, "cada": true, "pra": true,
	"só": true, "já": true, "é": true, "ao": true, "aos": true, "pelos": true, "nos": true,
}

func Portuguese(text string) bool {
	lower := strings.ToLower(text)
	if strings.ContainsAny(lower, "ãõçáàâéêíóôú") {
		return true
	}
	seen := map[string]bool{}
	for _, w := range strings.FieldsFunc(lower, func(r rune) bool { return !unicode.IsLetter(r) }) {
		if ptWords[w] {
			seen[w] = true
		}
	}
	// WHY: one stopword alone also shows up in English text; two distinct ones rarely do.
	return len(seen) >= 2
}
