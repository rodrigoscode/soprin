package assist

import "testing"

func TestDetectQuestion(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"Como você garantiria idempotência nesse fluxo?", "Como você garantiria idempotência nesse fluxo?"},
		{"Legal. E no projeto anterior, como vocês lidavam com filas?", "E no projeto anterior, como vocês lidavam com filas?"},
		{"então me fala um pouco sobre a sua experiência com Go", "então me fala um pouco sobre a sua experiência com Go"},
		{"Tá, e qual foi o maior desafio desse projeto", "Tá, e qual foi o maior desafio desse projeto"},
		{"Você poderia explicar o que é um índice composto.", "Você poderia explicar o que é um índice composto."},
		{"Por que vocês escolheram Postgres?", "Por que vocês escolheram Postgres?"},
		{"Quanto tempo leva o deploy", "Quanto tempo leva o deploy"},
		{"E se o consumidor cair no meio do processamento?", "E se o consumidor cair no meio do processamento?"},
		{"Já trabalhou com Kubernetes", "Já trabalhou com Kubernetes"},
		{"Fala sobre um conflito que você resolveu no time.", "Fala sobre um conflito que você resolveu no time."},
		{"E você?", "E você?"},
		{"Como eu disse, a gente vai lançar sexta.", ""},
		{"Como você sabe, o time cresceu.", ""},
		{"A gente usava RabbitMQ com retry exponencial.", ""},
		{"Quando eu entrei a empresa tinha dez pessoas.", ""},
		{"Pode deixar que eu mando o link.", ""},
		{"Perfeito, obrigado.", ""},
		{"", ""},
		{"A reunião é às três, né?", "A reunião é às três, né?"},
		{"Você tem que escutar o que eu digo.", ""},
		{"Olha o que estão fazendo com ele até assim.", ""},
		{"Qual foi o resultado.", ""},
		{"Mano, que porra é essa, mano?", "Mano, que porra é essa, mano?"},
		{"Primeiro, você tá mutada, tá?", "Primeiro, você tá mutada, tá?"},
		{"Né?", ""},
		{"Tudo bem?", ""},
		{"Tá me ouvindo?", ""},
		{"Faz sentido?", ""},
	}
	for _, c := range cases {
		got, ok := DetectQuestion(c.in)
		if c.want == "" && ok {
			t.Errorf("%q: achou pergunta %q, não devia", c.in, got)
		}
		if c.want != "" && got != c.want {
			t.Errorf("%q: got %q, quero %q", c.in, got, c.want)
		}
	}
}
