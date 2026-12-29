package hyprland

import (
	"encoding/json"
	"strings"
	"testing"
)

const clientsJSON = `[
 {"address":"0xa1","pid":42,"title":"Status","initialTitle":"Flow Status Indicator","workspace":{"name":"12"}},
 {"address":"0xa2","pid":42,"title":"Meeting Recorder","initialTitle":"Meeting Recorder","workspace":{"name":"12"}},
 {"address":"0xa3","pid":42,"title":"Wispr Flow","initialTitle":"Wispr Flow","workspace":{"name":"2"}},
 {"address":"0xa4","pid":7,"title":"Meeting Recorder","initialTitle":"Meeting Recorder","workspace":{"name":"3"}},
 {"address":"0xa5","pid":42,"title":"Meeting Recorder","initialTitle":"Meeting Recorder","workspace":{"name":"special:soprin-flow"}}
]`

func TestEscondeSoAJanelaPedidaDoProcessoDoSoprin(t *testing.T) {
	var cs []client
	if err := json.Unmarshal([]byte(clientsJSON), &cs); err != nil {
		t.Fatal(err)
	}
	parents := map[int]int{42: 40, 40: 30, 7: 1}
	parent := func(p int) (int, error) { return parents[p], nil }
	owned := func(p int) bool { return descends(p, 40, parent) }
	got := toHide(cs, owned, []string{"Meeting Recorder"})
	if strings.Join(got, ",") != "0xa2" {
		t.Fatalf("escondeu %v, quero só 0xa2 (do filho 42 do processo 40 que o Soprin abriu): a barra de ditado, a janela principal, o Flow de outro processo e a já escondida ficam como estão", got)
	}
	lua := hideLua(got)
	for _, want := range []string{
		`prop = "focus_on_activate", value = "0", window = "address:0xa2"`,
		`workspace = "special:soprin-flow", follow = false, window = "address:0xa2"`,
	} {
		if !strings.Contains(lua, want) {
			t.Fatalf("o Lua não tem %q:\n%s", want, lua)
		}
	}
	if hideLua(nil) != "" {
		t.Fatal("sem janela não manda nada ao Hyprland")
	}
}

func TestRegraAbreAJanelaJaEscondidaEDesligaNoFim(t *testing.T) {
	on := ruleLua([]string{"Meeting Recorder"}, true)
	for _, want := range []string{`title = "^(Meeting Recorder)$"`, `workspace = "special:soprin-flow silent"`, "focus_on_activate = false", "float = true", "opacity = \"0.0 override 0.0 override\""} {
		if !strings.Contains(on, want) {
			t.Fatalf("a regra não tem %q:\n%s", want, on)
		}
	}
	if off := ruleLua(nil, false); !strings.Contains(off, "set_enabled(false)") {
		t.Fatalf("no fim a regra tem de ser desligada, senão esconde o Notetaker do Flow usado sem o Soprin: %s", off)
	}
}

func TestPaiDoProcessoVemDoProc(t *testing.T) {
	p, err := parentPID(1)
	if err != nil || p != 0 {
		t.Fatalf("o pai do pid 1 é 0, veio %d (%v)", p, err)
	}
}
