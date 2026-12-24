package ffmpeg

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"

	"soprinho/internal/core/audio"
)

func PCMToOpus(ctx context.Context, pcm, ogg string) error {
	out, err := exec.CommandContext(ctx, "ffmpeg", "-y", "-loglevel", "error",
		"-f", "s16le", "-ar", strconv.Itoa(audio.SampleRate), "-ac", "1", "-i", pcm,
		"-c:a", "libopus", "-b:a", "24k", ogg).CombinedOutput()
	if err != nil {
		return fmt.Errorf("ffmpeg: %w: %s", err, out)
	}
	return nil
}

type File struct {
	Path     string
	Realtime bool
}

var _ audio.Source = File{}

func (f File) Stream(ctx context.Context, out chan<- audio.Frame) error {
	args := []string{"-nostdin", "-loglevel", "error"}
	if f.Realtime {
		args = append(args, "-re")
	}
	args = append(args, "-i", f.Path, "-f", "s16le", "-ar", strconv.Itoa(audio.SampleRate), "-ac", "1", "-")
	cmd := exec.CommandContext(ctx, "ffmpeg", args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("ffmpeg: %w", err)
	}
	readErr := audio.ReadFrames(ctx, bufio.NewReaderSize(stdout, 64<<10), out)
	waitErr := cmd.Wait()
	if ctx.Err() != nil {
		return nil
	}
	if err := errors.Join(readErr, waitErr); err != nil {
		return fmt.Errorf("ffmpeg %s: %w: %s", f.Path, err, strings.TrimSpace(stderr.String()))
	}
	return nil
}
