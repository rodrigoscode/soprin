package assist

import "testing"

func TestCandidateIsTheSentenceThatLooksLikeAQuestion(t *testing.T) {
	cases := []struct{ in, want string }{
		{"Legal. E no projeto anterior, como vocês lidavam com filas?", "E no projeto anterior, como vocês lidavam com filas?"},
		{"Certo. Qual a stack de vocês? Tá.", "Qual a stack de vocês?"},
		{"Tá, e com a mudança ficaria quanto", "Tá, e com a mudança ficaria quanto"},
		{"Me fala sobre um conflito no time.", "Me fala sobre um conflito no time."},
		{"Como?", "Como?"},
	}
	for _, c := range cases {
		if got, ok := Candidate(c.in); !ok || got != c.want {
			t.Errorf("%q: got %q ok=%v, quero %q", c.in, got, ok, c.want)
		}
	}
}

func TestCandidateSkipsWhatNeverAsksAnything(t *testing.T) {
	for _, in := range []string{"", "Né?", "Ok.", "Tudo bem?", "A gente usava RabbitMQ com retry.", "Qual foi o resultado.", "Como eu disse, lança sexta."} {
		if got, ok := Candidate(in); ok {
			t.Errorf("%q virou candidata (%q): cada candidata custa uma chamada ao agente", in, got)
		}
	}
}
