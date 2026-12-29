package wespeaker

import (
	"encoding/json"
	"math"
	"os"
	"testing"
)

type reference struct {
	Frames    int       `json:"frames"`
	First     []float64 `json:"first"`
	Middle    []float64 `json:"middle"`
	Last      []float64 `json:"last"`
	Embedding []float64 `json:"embedding"`
}

func loadReference(t *testing.T) reference {
	t.Helper()
	b, err := os.ReadFile("testdata/reference.json")
	if err != nil {
		t.Fatal(err)
	}
	var r reference
	if err := json.Unmarshal(b, &r); err != nil {
		t.Fatal(err)
	}
	return r
}

func referenceSamples() []int16 {
	s := make([]int16, 20800)
	for n := range s {
		x := 8000*math.Sin(2*math.Pi*440*float64(n)/16000) + 3000*math.Sin(2*math.Pi*1234*float64(n)/16000) + 500*math.Sin(float64(n)*0.37)*math.Cos(float64(n)*0.011)
		s[n] = int16(math.RoundToEven(x))
	}
	return s
}

func TestLogMelMatchesKaldiNativeFbank(t *testing.T) {
	ref := loadReference(t)
	got := logMel(referenceSamples())
	if len(got) != ref.Frames {
		t.Fatalf("%d quadros, o kaldi-native-fbank dá %d", len(got), ref.Frames)
	}
	for _, c := range []struct {
		frame int
		want  []float64
	}{{0, ref.First}, {len(got) / 2, ref.Middle}, {len(got) - 1, ref.Last}} {
		for b, want := range c.want {
			if d := math.Abs(float64(got[c.frame][b]) - want); d > 1e-3 {
				t.Fatalf("quadro %d, faixa %d: %.5f, o kaldi-native-fbank dá %.5f", c.frame, b, got[c.frame][b], want)
			}
		}
	}
}

func TestFeaturesHaveZeroMeanPerBin(t *testing.T) {
	f := features(referenceSamples())
	for b := range melBins {
		var s float64
		for _, row := range f {
			s += float64(row[b])
		}
		if math.Abs(s/float64(len(f))) > 1e-4 {
			t.Fatalf("faixa %d com média %.6f", b, s/float64(len(f)))
		}
	}
}
