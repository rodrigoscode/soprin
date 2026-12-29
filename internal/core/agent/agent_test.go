package agent

import "testing"

func TestRecommended(t *testing.T) {
	ms := []Model{{ID: "a"}, {ID: "b", Recommended: true}}
	if got := Recommended(ms); got != "b" {
		t.Errorf("got %q", got)
	}
	if got := Recommended(ms[:1]); got != "a" {
		t.Errorf("sem marcado devia ser o primeiro: %q", got)
	}
	if got := Recommended(nil); got != "" {
		t.Errorf("sem catálogo devia ficar com o padrão da CLI: %q", got)
	}
}
