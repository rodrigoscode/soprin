package wespeaker

import (
	"context"
	"fmt"
	"sync"

	ort "github.com/yalue/onnxruntime_go"
)

var (
	envOnce sync.Once
	envErr  error
)

// WHY: onnxruntime allows one environment per process, bound to the first library path it loads.
func environment() error {
	envOnce.Do(func() {
		lib, err := Runtime()
		if err != nil {
			envErr = err
			return
		}
		ort.SetSharedLibraryPath(lib)
		if err := ort.InitializeEnvironment(); err != nil {
			envErr = fmt.Errorf("onnxruntime (%s): %w", lib, err)
		}
	})
	return envErr
}

type Model struct {
	mu      sync.Mutex
	session *ort.DynamicAdvancedSession
}

func Open(dir string) (*Model, error) {
	if !HasModel(dir) {
		return nil, ErrNoModel
	}
	if err := environment(); err != nil {
		return nil, err
	}
	opts, err := ort.NewSessionOptions()
	if err != nil {
		return nil, err
	}
	defer func() { _ = opts.Destroy() }()
	if err := opts.SetIntraOpNumThreads(2); err != nil {
		return nil, err
	}
	s, err := ort.NewDynamicAdvancedSession(ModelPath(dir), []string{"feats"}, []string{"embs"}, opts)
	if err != nil {
		return nil, fmt.Errorf("abrindo o modelo de vozes: %w", err)
	}
	return &Model{session: s}, nil
}

func (m *Model) Embed(ctx context.Context, samples []int16) ([]float32, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	feats := features(samples)
	if len(feats) == 0 {
		return nil, fmt.Errorf("trecho curto demais para reconhecer a voz")
	}
	flat := make([]float32, 0, len(feats)*melBins)
	for _, row := range feats {
		flat = append(flat, row...)
	}
	in, err := ort.NewTensor(ort.NewShape(1, int64(len(feats)), melBins), flat)
	if err != nil {
		return nil, err
	}
	defer func() { _ = in.Destroy() }()
	out, err := ort.NewEmptyTensor[float32](ort.NewShape(1, 256))
	if err != nil {
		return nil, err
	}
	defer func() { _ = out.Destroy() }()
	m.mu.Lock()
	err = m.session.Run([]ort.Value{in}, []ort.Value{out})
	m.mu.Unlock()
	if err != nil {
		return nil, fmt.Errorf("modelo de vozes: %w", err)
	}
	return append([]float32(nil), out.GetData()...), nil
}

func (m *Model) Close() error { return m.session.Destroy() }
