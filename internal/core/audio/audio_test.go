package audio

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"strings"
	"testing"
)

func TestWriteWAVHeader(t *testing.T) {
	var b bytes.Buffer
	if err := WriteWAV(&b, []int16{1, -1, 300}); err != nil {
		t.Fatal(err)
	}
	got := b.Bytes()
	if len(got) != 44+6 {
		t.Fatalf("tamanho %d, quero 50", len(got))
	}
	if string(got[0:4]) != "RIFF" || string(got[8:12]) != "WAVE" || string(got[36:40]) != "data" {
		t.Fatalf("cabeçalho inválido: %q", got[:44])
	}
	if r := binary.LittleEndian.Uint32(got[24:28]); r != SampleRate {
		t.Fatalf("sample rate %d", r)
	}
}

func TestRMS(t *testing.T) {
	if RMS(nil) != 0 {
		t.Fatal("RMS de vazio deve ser 0")
	}
	if r := RMS([]int16{1000, -1000}); r != 1000 {
		t.Fatalf("RMS = %v, quero 1000", r)
	}
}

func TestReadWAVReadsWhatWriteWAVWrote(t *testing.T) {
	var b bytes.Buffer
	want := []int16{1, -1, 300, -32768, 32767}
	if err := WriteWAV(&b, want); err != nil {
		t.Fatal(err)
	}
	got, err := ReadWAV(&b)
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("leu %v, quero %v", got, want)
	}
	if _, err := ReadWAV(strings.NewReader("RIFF....WAVEjunk")); err == nil {
		t.Fatal("WAV quebrado devia dar erro")
	}
}
