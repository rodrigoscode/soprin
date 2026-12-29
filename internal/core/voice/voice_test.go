package voice

import (
	"context"
	"errors"
	"testing"
	"time"

	"soprin/internal/core/audio"
)

type fakeEmbedder struct{ prints map[int16][]float32 }

func (f fakeEmbedder) Embed(_ context.Context, s []int16) ([]float32, error) {
	p, ok := f.prints[s[0]]
	if !ok {
		return nil, errors.New("sem voz")
	}
	return p, nil
}

func speech(voice int16, d time.Duration) []int16 {
	s := make([]int16, int(d.Seconds()*audio.SampleRate))
	s[0] = voice
	return s
}

var (
	ana   = []float32{1, 0.1, 0}
	anaB  = []float32{0.9, 0.2, 0.1}
	bruno = []float32{0, 1, 0.1}
	carla = []float32{0.1, 0, 1}
)

func identifier(known ...Known) *Identifier {
	return NewIdentifier(fakeEmbedder{map[int16][]float32{1: ana, 2: anaB, 3: bruno, 4: carla}}, DefaultConfig(), known)
}

func TestAVoiceGetsANumberOnlyWhenItComesBack(t *testing.T) {
	id := identifier()
	ctx := context.Background()
	steps := []struct {
		voice int16
		d     time.Duration
		want  string
	}{
		{1, 3 * time.Second, ""},
		{3, 3 * time.Second, ""},
		{2, 3 * time.Second, "p1"},
		{3, 3 * time.Second, "p2"},
		{1, 3 * time.Second, "p1"},
		{4, 3 * time.Second, ""},
	}
	for i, s := range steps {
		p, err := id.Identify(ctx, speech(s.voice, s.d))
		if err != nil {
			t.Fatal(err)
		}
		if p.ID != s.want {
			t.Errorf("passo %d: pessoa %q, quero %q", i, p.ID, s.want)
		}
	}
	if got := (Person{ID: "p2"}).Label(); got != "Pessoa 2" {
		t.Errorf("Label = %q", got)
	}
}

func TestShortStretchesNeedAClearMatchAndNeverStartSomeone(t *testing.T) {
	id := identifier()
	ctx := context.Background()
	for range 2 {
		if _, err := id.Identify(ctx, speech(1, 3*time.Second)); err != nil {
			t.Fatal(err)
		}
	}
	if p, _ := id.Identify(ctx, speech(1, 1500*time.Millisecond)); p.ID != "p1" {
		t.Errorf("fala curta e igual devia ser da p1, veio %q", p.ID)
	}
	if p, _ := id.Identify(ctx, speech(3, 1500*time.Millisecond)); p.ID != "" {
		t.Errorf("fala curta de voz nova não cria pessoa, veio %q", p.ID)
	}
	if p, _ := id.Identify(ctx, speech(1, 500*time.Millisecond)); p.ID != "" {
		t.Errorf("menos de 1 s não dá para saber, veio %q", p.ID)
	}
}

func TestKnownVoicesAreNamedFromTheFirstStretch(t *testing.T) {
	id := identifier(Known{Name: "Ana", Print: ana})
	p, err := id.Identify(context.Background(), speech(2, 3*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if p.ID != "p1" || p.Label() != "Ana" {
		t.Errorf("veio %+v", p)
	}
	if got := id.Print("p1"); len(got) != 3 || got[0] < 0.9 {
		t.Errorf("Print = %v", got)
	}
}

func TestEmbedderErrorsReachTheCaller(t *testing.T) {
	id := identifier()
	if _, err := id.Identify(context.Background(), speech(9, 3*time.Second)); err == nil {
		t.Fatal("o erro do modelo devia chegar a quem chamou")
	}
}

func TestAveragePointsBetweenThePrints(t *testing.T) {
	a := Average([][]float32{{1, 0}, {0, 1}, nil})
	if len(a) != 2 || a[0] < 0.70 || a[0] > 0.71 || a[0] != a[1] {
		t.Errorf("Average = %v", a)
	}
}
