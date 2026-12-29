package hyprland

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// WHY: a special workspace is shown only when asked for, so windows there stay out of sight.
const Hidden = "special:soprin-flow"

const ruleVar = "soprin_hide_rule"

type client struct {
	Address      string `json:"address"`
	PID          int    `json:"pid"`
	Title        string `json:"title"`
	InitialTitle string `json:"initialTitle"`
	Workspace    struct {
		Name string `json:"name"`
	} `json:"workspace"`
}

type monitor struct {
	Special struct {
		Name string `json:"name"`
	} `json:"specialWorkspace"`
}

func Running() bool {
	if os.Getenv("HYPRLAND_INSTANCE_SIGNATURE") == "" {
		return false
	}
	_, err := exec.LookPath("hyprctl")
	return err == nil
}

func Hide(ctx context.Context, pid int, titles ...string) error {
	events, err := subscribe(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = events.Close() }()
	// WHY: the rule opens the window already hidden, so it never flashes on screen; moving it afterwards covers what
	// the rule cannot tell apart (a Flow that is not Soprin's) and windows that something moves back.
	_ = exec.CommandContext(ctx, "hyprctl", "eval", ruleLua(titles, true)).Run()
	defer func() { _ = exec.Command("hyprctl", "eval", ruleLua(titles, false)).Run() }()
	go func() {
		<-ctx.Done()
		_ = events.Close()
	}()
	owned := func(p int) bool { return descends(p, pid, parentPID) }
	hideNow(ctx, owned, titles)
	lines := bufio.NewScanner(events)
	for lines.Scan() {
		name, _, _ := strings.Cut(lines.Text(), ">>")
		switch name {
		case "openwindow", "windowtitlev2", "movewindowv2":
			hideNow(ctx, owned, titles)
		case "activespecial":
			closeShown(ctx)
		}
	}
	if ctx.Err() != nil {
		return nil
	}
	return fmt.Errorf("os eventos do Hyprland pararam: %w", lines.Err())
}

func subscribe(ctx context.Context) (net.Conn, error) {
	dir := os.Getenv("XDG_RUNTIME_DIR")
	sock := filepath.Join(dir, "hypr", os.Getenv("HYPRLAND_INSTANCE_SIGNATURE"), ".socket2.sock")
	var d net.Dialer
	c, err := d.DialContext(ctx, "unix", sock)
	if err != nil {
		return nil, fmt.Errorf("ouvir os eventos do Hyprland: %w", err)
	}
	return c, nil
}

func hideNow(ctx context.Context, owned func(pid int) bool, titles []string) {
	var cs []client
	if err := query(ctx, &cs, "clients"); err != nil {
		return
	}
	if lua := hideLua(toHide(cs, owned, titles)); lua != "" {
		_ = exec.CommandContext(ctx, "hyprctl", "eval", lua).Run()
	}
}

func closeShown(ctx context.Context) {
	var ms []monitor
	if err := query(ctx, &ms, "monitors"); err != nil {
		return
	}
	for _, m := range ms {
		if m.Special.Name == Hidden {
			lua := fmt.Sprintf("hl.dispatch(hl.dsp.workspace.toggle_special(%q))", strings.TrimPrefix(Hidden, "special:"))
			_ = exec.CommandContext(ctx, "hyprctl", "eval", lua).Run()
			return
		}
	}
}

func query(ctx context.Context, v any, what string) error {
	out, err := exec.CommandContext(ctx, "hyprctl", "-j", what).Output()
	if err != nil {
		return fmt.Errorf("hyprctl %s: %w", what, err)
	}
	return json.Unmarshal(out, v)
}

func toHide(cs []client, owned func(pid int) bool, titles []string) []string {
	var addrs []string
	for _, c := range cs {
		if c.Workspace.Name == Hidden || !owned(c.PID) {
			continue
		}
		for _, t := range titles {
			if c.Title == t || c.InitialTitle == t {
				addrs = append(addrs, c.Address)
				break
			}
		}
	}
	return addrs
}

func hideLua(addrs []string) string {
	var b strings.Builder
	for _, a := range addrs {
		w := fmt.Sprintf("%q", "address:"+a)
		// WHY: Omarchy turns focus_on_activate on, so a window asking for focus would pull the hidden workspace onto the screen.
		fmt.Fprintf(&b, "hl.dispatch(hl.dsp.window.set_prop({ prop = \"focus_on_activate\", value = \"0\", window = %s }))\n", w)
		fmt.Fprintf(&b, "hl.dispatch(hl.dsp.window.move({ workspace = %q, follow = false, window = %s }))\n", Hidden, w)
	}
	return b.String()
}

func ruleLua(titles []string, on bool) string {
	if !on {
		return fmt.Sprintf("if %s then %s:set_enabled(false) end", ruleVar, ruleVar)
	}
	quoted := make([]string, len(titles))
	for i, t := range titles {
		quoted[i] = regexp.QuoteMeta(t)
	}
	// WHY: Flow asks for the window on every workspace right after it opens, and Hyprland brings it over for a moment
	// before Hide moves it back; floating and transparent, that moment neither shows nor reflows the other windows.
	spec := fmt.Sprintf("{ name = \"soprin-hide\", match = { class = \"^wispr-flow$\", title = %q }, workspace = %q, "+
		"focus_on_activate = false, no_initial_focus = true, float = true, no_anim = true, opacity = \"0.0 override 0.0 override\" }",
		"^("+strings.Join(quoted, "|")+")$", Hidden+" silent")
	return fmt.Sprintf("if %s then %s:set_enabled(false) end %s = hl.window_rule(%s)", ruleVar, ruleVar, ruleVar, spec)
}

func descends(p, ancestor int, parent func(int) (int, error)) bool {
	for range 32 {
		if p == ancestor {
			return true
		}
		if p <= 1 {
			return false
		}
		next, err := parent(p)
		if err != nil {
			return false
		}
		p = next
	}
	return false
}

func parentPID(p int) (int, error) {
	stat, err := os.ReadFile(filepath.Join("/proc", strconv.Itoa(p), "stat"))
	if err != nil {
		return 0, err
	}
	i := strings.LastIndexByte(string(stat), ')')
	fields := strings.Fields(string(stat[i+1:]))
	if i < 0 || len(fields) < 2 {
		return 0, fmt.Errorf("/proc/%d/stat inesperado", p)
	}
	return strconv.Atoi(fields[1])
}
