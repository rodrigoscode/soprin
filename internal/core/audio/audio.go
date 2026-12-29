package audio

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"math"
	"time"
)

const (
	SampleRate    = 16000
	FrameDuration = 30 * time.Millisecond
	FrameSamples  = SampleRate * int(FrameDuration/time.Millisecond) / 1000
)

// SAFETY: receivers keep the slice; never reuse a Frame after sending it.
type Frame []int16

// SAFETY: Stream must not close out; the caller closes it after Stream returns.
type Source interface {
	Stream(ctx context.Context, out chan<- Frame) error
}

func ReadFrames(ctx context.Context, r io.Reader, out chan<- Frame) error {
	buf := make([]byte, FrameSamples*2)
	for {
		if _, err := io.ReadFull(r, buf); err != nil {
			if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
				return nil
			}
			return err
		}
		f := make(Frame, FrameSamples)
		for i := range f {
			f[i] = int16(binary.LittleEndian.Uint16(buf[2*i:]))
		}
		select {
		case out <- f:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

func Duration(samples int) time.Duration {
	return time.Duration(samples) * time.Second / SampleRate
}

func RMS(s []int16) float64 {
	if len(s) == 0 {
		return 0
	}
	var sum float64
	for _, v := range s {
		f := float64(v)
		sum += f * f
	}
	return math.Sqrt(sum / float64(len(s)))
}

func WritePCM(w io.Writer, s []int16) error {
	return binary.Write(w, binary.LittleEndian, s)
}

func ReadWAV(r io.Reader) ([]int16, error) {
	var riff [12]byte
	if _, err := io.ReadFull(r, riff[:]); err != nil {
		return nil, err
	}
	if string(riff[0:4]) != "RIFF" || string(riff[8:12]) != "WAVE" {
		return nil, errors.New("não é um WAV")
	}
	var fmtOK bool
	for {
		var hdr [8]byte
		if _, err := io.ReadFull(r, hdr[:]); err != nil {
			return nil, err
		}
		size := int64(binary.LittleEndian.Uint32(hdr[4:]))
		switch string(hdr[0:4]) {
		case "fmt ":
			b := make([]byte, size)
			if _, err := io.ReadFull(r, b); err != nil {
				return nil, err
			}
			if len(b) < 16 || binary.LittleEndian.Uint16(b[2:]) != 1 || binary.LittleEndian.Uint32(b[4:]) != SampleRate || binary.LittleEndian.Uint16(b[14:]) != 16 {
				return nil, errors.New("WAV fora do formato do soprin (16 kHz, mono, 16 bits)")
			}
			fmtOK = true
		case "data":
			if !fmtOK {
				return nil, errors.New("WAV sem o bloco fmt")
			}
			b := make([]byte, size)
			n, err := io.ReadFull(r, b)
			if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) {
				return nil, err
			}
			s := make([]int16, n/2)
			for i := range s {
				s[i] = int16(binary.LittleEndian.Uint16(b[2*i:]))
			}
			return s, nil
		default:
			if _, err := io.CopyN(io.Discard, r, size+size%2); err != nil {
				return nil, err
			}
		}
	}
}

func WriteWAV(w io.Writer, s []int16) error {
	dataLen := uint32(len(s) * 2)
	hdr := []any{
		[4]byte{'R', 'I', 'F', 'F'}, 36 + dataLen, [4]byte{'W', 'A', 'V', 'E'},
		[4]byte{'f', 'm', 't', ' '}, uint32(16), uint16(1), uint16(1),
		uint32(SampleRate), uint32(SampleRate * 2), uint16(2), uint16(16),
		[4]byte{'d', 'a', 't', 'a'}, dataLen,
	}
	for _, v := range hdr {
		if err := binary.Write(w, binary.LittleEndian, v); err != nil {
			return err
		}
	}
	return WritePCM(w, s)
}
