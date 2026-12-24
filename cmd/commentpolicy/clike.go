package main

import (
	"fmt"
	"strings"
)

type comment struct {
	line  int
	text  string
	end   int
	alone bool
	slash bool
}

func cComments(src string) []comment {
	var out []comment
	line := 1
	for i := 0; i < len(src); i++ {
		switch c := src[i]; {
		case c == '\n':
			line++
		case c == 'R' && strings.HasPrefix(src[i:], "R\"(") && (i == 0 || !isIdent(src[i-1])):
			end := strings.Index(src[i+3:], ")\"")
			if end < 0 {
				return out
			}
			line += strings.Count(src[i:i+3+end], "\n")
			i += 3 + end + 1
		case c == '"' || c == '\'' || c == '`':
			j := i + 1
			for j < len(src) && src[j] != c && (c == '`' || src[j] != '\n') {
				if src[j] == '\\' {
					j++
				}
				j++
			}
			line += strings.Count(src[i:min(j, len(src))], "\n")
			i = j
		case strings.HasPrefix(src[i:], "//"):
			end := strings.IndexByte(src[i:], '\n')
			if end < 0 {
				end = len(src) - i
			}
			out = append(out, comment{line: line, end: line, text: src[i+2 : i+end], alone: lineStartsAt(src, i), slash: true})
			i += end - 1
		case strings.HasPrefix(src[i:], "/*"):
			end := strings.Index(src[i+2:], "*/")
			if end < 0 {
				end = len(src) - i - 2
			}
			body := src[i+2 : i+2+end]
			n := strings.Count(body, "\n")
			out = append(out, comment{line: line, end: line + n, text: body, alone: lineStartsAt(src, i)})
			line += n
			i += 2 + end + 1
		}
	}
	return out
}

func lineStartsAt(src string, i int) bool {
	start := strings.LastIndexByte(src[:i], '\n') + 1
	return strings.TrimSpace(src[start:i]) == ""
}

func isIdent(b byte) bool {
	return b == '_' || b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
}

func checkCLike(path string, src []byte) []string {
	var bad []string
	var block []string
	start, last, joinable := 0, -1, false
	flush := func() {
		if len(block) > 0 {
			if problem := Problem(strings.Join(block, "\n")); problem != "" {
				bad = append(bad, fmt.Sprintf("%s:%d: %s: %s", path, start, problem, strings.TrimSpace(block[0])))
			}
		}
		block = nil
	}
	for _, c := range cComments(string(src)) {
		continuesBlock := joinable && c.slash && c.alone && c.line == last+1
		if !continuesBlock {
			flush()
			start = c.line
		}
		block = append(block, strings.TrimLeft(c.text, "/*! "))
		last, joinable = c.end, c.slash && c.alone
	}
	flush()
	return bad
}
