package live

import (
	"testing"
	"time"

	"soprin/internal/core/events"
)

func tok(text string, final bool, voice int) Token {
	return Token{Text: text, Final: final, Voice: voice}
}

func texts(ls []Line) []string {
	var out []string
	for _, l := range ls {
		mark := "~"
		if l.Final {
			mark = "="
		}
		out = append(out, mark+l.Text)
	}
	return out
}

func eq(t *testing.T, got []Line, want ...string) {
	t.Helper()
	g := texts(got)
	if len(g) != len(want) {
		t.Fatalf("linhas %q, quero %q", g, want)
	}
	for i := range g {
		if g[i] != want[i] {
			t.Fatalf("linhas %q, quero %q", g, want)
		}
	}
}

func TestPalavrasProvisoriasViramALinhaQueEstaSendoDita(t *testing.T) {
	a := NewAssembler()
	eq(t, a.Push(Batch{Speaker: events.Me, Tokens: []Token{tok("Per", false, 1)}}), "~Per")
	eq(t, a.Push(Batch{Speaker: events.Me, Tokens: []Token{tok("Per", false, 1), tok("fe", false, 1)}}), "~Perfe")
	eq(t, a.Push(Batch{Speaker: events.Me, Tokens: []Token{tok("Per", true, 1), tok("feito.", true, 1)}}), "~Perfeito.")
	end := Token{Text: "", Final: true, End: true, Voice: 1}
	eq(t, a.Push(Batch{Speaker: events.Me, Tokens: []Token{end}}), "=Perfeito.")
}

func TestOFimDaFalaFechaALinhaUmaVezSo(t *testing.T) {
	a := NewAssembler()
	b := Batch{Speaker: events.Others, Tokens: []Token{
		{Text: " Est", Final: true, Voice: 1001, Start: time.Second, Stop: 1100 * time.Millisecond},
		{Text: "á.", Final: true, End: true, Voice: 1001, Stop: 1400 * time.Millisecond},
	}}
	got := a.Push(b)
	eq(t, got, "=Está.")
	if got[0].Start != time.Second || got[0].End != 1400*time.Millisecond || got[0].Voice != 1001 {
		t.Fatalf("tempo ou voz errados: %+v", got[0])
	}
	eq(t, a.Push(Batch{Speaker: events.Others}))
	eq(t, a.Flush())
}

func TestOutraVozFechaALinhaDaAnterior(t *testing.T) {
	a := NewAssembler()
	eq(t, a.Push(Batch{Speaker: events.Others, Tokens: []Token{tok("Oi", true, 1001), tok(" tudo", true, 1002), tok(" bem", false, 1002)}}),
		"=Oi", "~tudo bem")
}

func TestCadaLadoMontaASuaLinha(t *testing.T) {
	a := NewAssembler()
	eq(t, a.Push(Batch{Speaker: events.Me, Tokens: []Token{tok("Eu", true, 1)}}), "~Eu")
	eq(t, a.Push(Batch{Speaker: events.Others, Tokens: []Token{tok("Ele", false, 1001)}}), "~Ele")
	eq(t, a.Flush(), "=Eu", "~")
}

func TestProvisoriaQueSomeLimpaALinha(t *testing.T) {
	a := NewAssembler()
	eq(t, a.Push(Batch{Speaker: events.Me, Tokens: []Token{tok("hum", false, 1)}}), "~hum")
	eq(t, a.Push(Batch{Speaker: events.Me}), "~")
}
