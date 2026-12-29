package wespeaker

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

const (
	ModelFile   = "wespeaker_en_voxceleb_resnet34.onnx"
	modelURL    = "https://github.com/k2-fsa/sherpa-onnx/releases/download/speaker-recongition-models/" + ModelFile
	modelSHA256 = "6928c40c3b5c695352998c261cb6f2250c4e52a991e324c0f63c2e10fe7c31f8"
	ModelBytes  = 26534404
)

var (
	ErrNoModel   = errors.New("o modelo de vozes ainda não foi baixado: rode soprin vozes baixar")
	ErrNoRuntime = errors.New("não achei a biblioteca onnxruntime (vem com o Superwhisper em /opt/superwhisper/lib, ou instale o pacote onnxruntime-cpu); aponte SOPRIN_ONNXRUNTIME para o libonnxruntime.so")
)

// WHY: Superwhisper, which soprin already needs, ships the library; the system package is the other usual place.
var runtimeCandidates = []string{
	"/usr/lib/libonnxruntime.so",
	"/usr/lib/libonnxruntime.so.1",
	"/usr/local/lib/libonnxruntime.so",
	"/opt/superwhisper/lib/libonnxruntime.so",
}

func Runtime() (string, error) {
	if p := os.Getenv("SOPRIN_ONNXRUNTIME"); p != "" {
		if _, err := os.Stat(p); err != nil {
			return "", fmt.Errorf("SOPRIN_ONNXRUNTIME: %w", err)
		}
		return p, nil
	}
	for _, p := range runtimeCandidates {
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	return "", ErrNoRuntime
}

func ModelPath(dir string) string { return filepath.Join(dir, ModelFile) }

func HasModel(dir string) bool {
	st, err := os.Stat(ModelPath(dir))
	return err == nil && st.Size() == ModelBytes
}

func Download(ctx context.Context, dir string) error {
	if HasModel(dir) {
		return nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, modelURL, nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("baixando o modelo de vozes: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("baixando o modelo de vozes: %s", resp.Status)
	}
	tmp, err := os.CreateTemp(dir, ModelFile+".*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	h := sha256.New()
	if _, err := io.Copy(io.MultiWriter(tmp, h), resp.Body); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("baixando o modelo de vozes: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != modelSHA256 {
		return fmt.Errorf("o modelo de vozes baixado não confere (sha256 %s)", got)
	}
	return os.Rename(tmp.Name(), ModelPath(dir))
}
