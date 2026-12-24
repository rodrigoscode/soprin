package pulse

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strconv"

	"soprinho/internal/core/audio"
)

const (
	DefaultMic    = "@DEFAULT_SOURCE@"
	DefaultSystem = "@DEFAULT_MONITOR@"
)

type Source struct{ Device string }

var _ audio.Source = Source{}

func (s Source) Stream(ctx context.Context, out chan<- audio.Frame) error {
	cmd := exec.CommandContext(ctx, "parecord", "--device="+s.Device, "--raw",
		"--format=s16le", "--rate="+strconv.Itoa(audio.SampleRate), "--channels=1", "--latency-msec=30")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("parecord: %w", err)
	}
	readErr := audio.ReadFrames(ctx, bufio.NewReaderSize(stdout, 64<<10), out)
	waitErr := cmd.Wait()
	if ctx.Err() != nil {
		return nil
	}
	return errors.Join(readErr, waitErr)
}
