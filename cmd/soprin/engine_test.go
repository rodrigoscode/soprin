package main

import (
	"strings"
	"testing"

	"soprin/internal/core/api"
)

func TestMotorPadraoEOFlowQuandoInstalado(t *testing.T) {
	cases := []struct {
		o         api.StartOptions
		installed bool
		want, err string
	}{
		{api.StartOptions{}, true, engineFlow, ""},
		{api.StartOptions{}, false, engineSuperwhisper, ""},
		{api.StartOptions{File: "a.ogg"}, true, engineSuperwhisper, ""},
		{api.StartOptions{Engine: "superwhisper"}, true, engineSuperwhisper, ""},
		{api.StartOptions{Engine: "flow"}, false, "", "não está instalado"},
		{api.StartOptions{Engine: "flow", File: "a.ogg"}, true, "", "arquivo"},
		{api.StartOptions{Engine: "whisper"}, true, "", "desconhecido"},
	}
	for _, c := range cases {
		got, err := engineFor(c.o, c.installed)
		if c.err != "" {
			if err == nil || !strings.Contains(err.Error(), c.err) {
				t.Errorf("%+v: erro %v, quero com %q", c.o, err, c.err)
			}
			continue
		}
		if err != nil || got != c.want {
			t.Errorf("%+v instalado=%v: %q %v, quero %q", c.o, c.installed, got, err, c.want)
		}
	}
}
