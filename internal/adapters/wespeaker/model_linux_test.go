package wespeaker

import (
	"context"
	"math"
	"os"
	"testing"
)

func TestModelMatchesSherpaOnnx(t *testing.T) {
	dir := os.Getenv("SOPRIN_VOICE_MODELS")
	if dir == "" || !HasModel(dir) {
		t.Skip("SOPRIN_VOICE_MODELS não aponta para uma pasta com o modelo")
	}
	if _, err := Runtime(); err != nil {
		t.Skip(err)
	}
	m, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = m.Close() }()
	got, err := m.Embed(context.Background(), referenceSamples())
	if err != nil {
		t.Fatal(err)
	}
	want := loadReference(t).Embedding
	var dot, a, b float64
	for i := range want {
		dot += float64(got[i]) * want[i]
		a += float64(got[i]) * float64(got[i])
		b += want[i] * want[i]
	}
	if sim := dot / math.Sqrt(a*b); sim < 0.999 {
		t.Fatalf("similaridade com o sherpa-onnx %.5f", sim)
	}
}
