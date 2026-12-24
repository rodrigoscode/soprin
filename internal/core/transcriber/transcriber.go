package transcriber

import "context"

type Result struct {
	Text     string
	NoSpeech bool
}

type Transcriber interface {
	Transcribe(ctx context.Context, wavPath string) (Result, error)
}
