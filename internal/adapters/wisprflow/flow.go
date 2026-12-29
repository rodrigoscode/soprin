// WHY: Flow has no public API for this. Soprin starts Flow with --remote-debugging-pipe, a private channel that only
// the parent process can use, listens to the same IPC events its Transcript tab renders, and starts and stops the
// Notetaker through the same IPC calls its buttons send. The channels are internal to Flow (seen in 1.6.1959);
// TestFormatoDoEventoDoFlow pins the event format.
package wisprflow

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"soprin/internal/clock"
	"soprin/internal/core/events"
	"soprin/internal/core/live"
)

const (
	chTranscription = "meetingRecorder:transcriptionEvent"
	chStreamEnd     = "meetingRecorder:transcriptionStreamEnd"
	chOpen          = "meetingRecorder:openWithMeeting"
	chStop          = "meetingRecorder:requestMeetingStop"

	pageHub      = "/renderer/hub/"
	pageRecorder = "/renderer/meeting_recorder/"

	binding = "soprinTap"
)

var hookJS = `(() => {
  const api = window.electron && window.electron.ipc;
  if (!api) return "no-ipc";
  if (window.__soprinTap) return "ok";
  window.__soprinTap = true;
  for (const ch of ["` + chTranscription + `", "` + chStreamEnd + `"]) {
    api.on(ch, (payload) => { try { ` + binding + `(JSON.stringify({ch, payload})) } catch (e) {} });
  }
  return "ok";
})()`

var (
	ErrNotInstalled = errors.New("o Wispr Flow não está instalado (curl -fsSL https://dl.wisprflow.com/linux/install.sh | bash)")
	errNoRecorder   = errors.New("o Wispr Flow não abriu o Notetaker: veja se você está logado nele")
)

func DefaultApp() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".local", "share", "wispr-flow", "WisprFlow.AppImage")
}

func Installed() bool {
	info, err := os.Stat(DefaultApp())
	return err == nil && !info.IsDir()
}

// WHY: Chromium points SingletonLock at "host-pid" while Flow runs; a new Flow started before the old one is gone just exits.
func singletonPID() int {
	target, err := os.Readlink(filepath.Join(dataDir(), "SingletonLock"))
	if err != nil {
		return 0
	}
	i := strings.LastIndexByte(target, '-')
	if i < 0 {
		return 0
	}
	pid, err := strconv.Atoi(target[i+1:])
	if err != nil || !processAlive(pid) {
		return 0
	}
	return pid
}

func processAlive(pid int) bool {
	_, err := os.Stat(filepath.Join("/proc", strconv.Itoa(pid)))
	return err == nil
}

type launcher func(ctx context.Context) (r io.ReadCloser, w io.WriteCloser, pid int, wait func() error, err error)

type Flow struct {
	clk    clock.Clock
	launch launcher
	quit   func(ctx context.Context)
	// WHY: holder is the pid in Flow's SingletonLock; the lock goes away before that process ends, and a Flow started
	// while it still runs exits at once ("App is already running"), so ensure waits on the pid itself.
	holder func() int
	alive  func(pid int) bool

	// WHY: Hide gets the pid of each Flow Soprin opens, to keep its Notetaker window out of sight until ctx ends.
	Hide func(ctx context.Context, pid int) error

	// WHY: Settle is how long Run keeps listening after asking Flow to stop, for the words still in flight.
	Settle time.Duration
	// WHY: Open is how long Run waits for Flow to come up and open the Notetaker window.
	Open time.Duration
	// WHY: Quiet ends the stop early: after Flow ends a stream, this long without words means nothing more is coming.
	Quiet time.Duration
	// WHY: Started, Wait and Every pace Results: Flow's cloud summary arrives minutes after the stop, or never.
	Started, Wait, Every time.Duration

	query func(ctx context.Context, sql string) ([]byte, error)
	data  string

	mu   sync.Mutex
	proc *process
}

func New(clk clock.Clock) *Flow {
	app := DefaultApp()
	return &Flow{
		clk:    clk,
		launch: pipeLauncher(app),
		quit: func(ctx context.Context) {
			_ = exec.CommandContext(ctx, app, "--quit-app").Run()
		},
		holder:  singletonPID,
		alive:   processAlive,
		Settle:  15 * time.Second,
		Open:    45 * time.Second,
		Quiet:   2 * time.Second,
		Started: 2 * time.Minute,
		Wait:    15 * time.Minute,
		Every:   5 * time.Second,
		query:   sqliteQuery(filepath.Join(dataDir(), "flow.sqlite")),
		data:    dataDir(),
	}
}

func pipeLauncher(app string) launcher {
	return func(context.Context) (io.ReadCloser, io.WriteCloser, int, func() error, error) {
		if _, err := os.Stat(app); err != nil {
			return nil, nil, 0, nil, ErrNotInstalled
		}
		toFlowR, toFlowW, err := os.Pipe()
		if err != nil {
			return nil, nil, 0, nil, err
		}
		fromFlowR, fromFlowW, err := os.Pipe()
		if err != nil {
			return nil, nil, 0, nil, errors.Join(err, toFlowR.Close(), toFlowW.Close())
		}
		// WHY: not CommandContext: Flow outlives the meeting; it closes when Soprin closes the pipe.
		// WHY: --opened-at-login is Flow's own way to start without showing its main window.
		cmd := exec.Command(app, "--remote-debugging-pipe", "--opened-at-login")
		cmd.ExtraFiles = []*os.File{toFlowR, fromFlowW}
		if err := cmd.Start(); err != nil {
			return nil, nil, 0, nil, errors.Join(fmt.Errorf("abrir o Wispr Flow: %w", err), toFlowR.Close(), toFlowW.Close(), fromFlowR.Close(), fromFlowW.Close())
		}
		_ = toFlowR.Close()
		_ = fromFlowW.Close()
		return fromFlowR, toFlowW, cmd.Process.Pid, cmd.Wait, nil
	}
}

type tap struct {
	session string
	ch      string
	payload json.RawMessage
}

type process struct {
	c *conn

	mu      sync.Mutex
	urls    map[string]string
	targets map[string]string
	pages   map[string]string
	sub     chan tap
	changed chan struct{}
}

func (p *process) subscribe(taps chan tap) {
	p.mu.Lock()
	p.sub = taps
	p.mu.Unlock()
}

func (p *process) closed() bool {
	select {
	case <-p.c.done:
		return true
	default:
		return false
	}
}

func (p *process) pump() {
	for {
		select {
		case m := <-p.c.events:
			p.handle(m)
		case <-p.c.done:
			return
		}
	}
}

func (p *process) handle(m message) {
	switch m.Method {
	case "Target.targetCreated", "Target.targetInfoChanged":
		var v struct {
			TargetInfo struct {
				TargetID string `json:"targetId"`
				Type     string `json:"type"`
				URL      string `json:"url"`
			} `json:"targetInfo"`
		}
		if json.Unmarshal(m.Params, &v) != nil || v.TargetInfo.Type != "page" {
			return
		}
		ti := v.TargetInfo
		p.mu.Lock()
		_, known := p.urls[ti.TargetID]
		p.urls[ti.TargetID] = ti.URL
		if s, ok := p.targets[ti.TargetID]; ok {
			p.pages[s] = ti.URL
		}
		p.notifyLocked()
		p.mu.Unlock()
		if !known {
			_ = p.c.Send("", "Target.attachToTarget", map[string]any{"targetId": ti.TargetID, "flatten": true})
		}
	case "Target.attachedToTarget":
		var v struct {
			SessionID  string `json:"sessionId"`
			TargetInfo struct {
				TargetID string `json:"targetId"`
				URL      string `json:"url"`
			} `json:"targetInfo"`
		}
		if json.Unmarshal(m.Params, &v) != nil {
			return
		}
		p.mu.Lock()
		p.targets[v.TargetInfo.TargetID] = v.SessionID
		url := p.urls[v.TargetInfo.TargetID]
		if url == "" {
			url = v.TargetInfo.URL
		}
		p.pages[v.SessionID] = url
		p.notifyLocked()
		p.mu.Unlock()
		_ = p.c.Send(v.SessionID, "Runtime.addBinding", map[string]any{"name": binding})
		_ = p.c.Send(v.SessionID, "Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": hookJS})
		_ = p.c.Send(v.SessionID, "Runtime.evaluate", map[string]any{"expression": hookJS})
	case "Target.detachedFromTarget":
		var v struct {
			SessionID string `json:"sessionId"`
		}
		if json.Unmarshal(m.Params, &v) == nil {
			p.mu.Lock()
			delete(p.pages, v.SessionID)
			p.notifyLocked()
			p.mu.Unlock()
		}
	case "Runtime.bindingCalled":
		var v struct {
			Name    string `json:"name"`
			Payload string `json:"payload"`
		}
		if json.Unmarshal(m.Params, &v) != nil || v.Name != binding {
			return
		}
		var t struct {
			Ch      string          `json:"ch"`
			Payload json.RawMessage `json:"payload"`
		}
		if json.Unmarshal([]byte(v.Payload), &t) != nil {
			return
		}
		p.mu.Lock()
		sub := p.sub
		p.mu.Unlock()
		if sub != nil {
			sub <- tap{session: m.SessionID, ch: t.Ch, payload: t.Payload}
		}
	}
}

func (p *process) notifyLocked() {
	close(p.changed)
	p.changed = make(chan struct{})
}

func (p *process) sessions(kind string) ([]string, <-chan struct{}) {
	p.mu.Lock()
	defer p.mu.Unlock()
	var out []string
	for s, u := range p.pages {
		if strings.Contains(u, kind) {
			out = append(out, s)
		}
	}
	return out, p.changed
}

func (p *process) isPage(session, kind string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return strings.Contains(p.pages[session], kind)
}

func (f *Flow) ensure(ctx context.Context) (*process, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.proc != nil {
		select {
		case <-f.proc.c.done:
			f.proc = nil
		default:
			return f.proc, nil
		}
	}
	// WHY: a Flow already running (opened at login) holds the single-instance lock and has no pipe; it must give way.
	if pid := f.holder(); pid > 0 {
		quitCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		f.quit(quitCtx)
		for f.alive(pid) && quitCtx.Err() == nil {
			_ = f.clk.Sleep(quitCtx, 300*time.Millisecond)
		}
		cancel()
		if f.alive(pid) {
			return nil, fmt.Errorf("o Wispr Flow que já estava aberto (pid %d) não fechou; feche-o e tente de novo", pid)
		}
	}
	var last error
	for range 15 {
		r, w, pid, wait, err := f.launch(ctx)
		if err != nil {
			return nil, err
		}
		p := &process{c: newConn(r, w), urls: map[string]string{}, targets: map[string]string{}, pages: map[string]string{}, changed: make(chan struct{})}
		hideCtx, unhide := context.WithCancel(context.Background())
		if f.Hide != nil {
			go func() { _ = f.Hide(hideCtx, pid) }()
		}
		go func() {
			<-p.c.done
			unhide()
			_ = r.Close()
			_ = w.Close()
			_ = wait()
		}()
		go p.pump()
		callCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		_, err = p.c.Call(callCtx, "", "Target.setDiscoverTargets", map[string]any{"discover": true})
		cancel()
		if err == nil {
			f.proc = p
			return p, nil
		}
		last = err
		_ = w.Close()
		if err := f.clk.Sleep(ctx, time.Second); err != nil {
			return nil, err
		}
	}
	return nil, fmt.Errorf("abrir o Wispr Flow com o canal do Soprin: %w", last)
}

func (f *Flow) Run(ctx context.Context, title string, out chan<- live.Batch) error {
	taps := make(chan tap, 1024)
	openCtx, cancel := context.WithTimeout(ctx, f.Open)
	defer cancel()
	var p *process
	var hub string
	for attempt := 1; ; attempt++ {
		var err error
		if p, err = f.ensure(ctx); err != nil {
			return err
		}
		p.subscribe(taps)
		if hub, err = f.waitPage(openCtx, p, pageHub); err == nil {
			break
		}
		p.subscribe(nil)
		if ctx.Err() != nil {
			return nil
		}
		// WHY: a Flow that exits right after starting (the old one was still closing) is opened again.
		if !p.closed() || attempt == 3 {
			return fmt.Errorf("o Wispr Flow não abriu a janela principal: %w", err)
		}
	}
	defer p.subscribe(nil)
	open := fmt.Sprintf("window.electron.ipc.send(%q, {title: %s, source: \"hub\"})", chOpen, jsString(title))
	if err := f.eval(openCtx, p, hub, open); err != nil {
		return fmt.Errorf("começar a gravar no Wispr Flow: %w", err)
	}
	if _, err := f.waitPage(openCtx, p, pageRecorder); err != nil {
		if ctx.Err() != nil {
			return nil
		}
		return errNoRecorder
	}
	cancel()

	r := &reader{p: p, out: out}
	for {
		select {
		case t := <-taps:
			if !r.take(ctx, t) {
				return nil
			}
		case <-p.c.done:
			return fmt.Errorf("%w durante a reunião", errClosed)
		case <-ctx.Done():
			return f.stop(p, taps, r)
		}
	}
}

func (f *Flow) stop(p *process, taps <-chan tap, r *reader) error {
	ctx, cancel := context.WithTimeout(context.Background(), f.Settle)
	defer cancel()
	targets := []string{r.session}
	if r.session == "" {
		targets, _ = p.sessions(pageRecorder)
	}
	stop := fmt.Sprintf("window.electron.ipc.send(%q, {source: \"notepad\"})", chStop)
	var errs []error
	for _, s := range targets {
		if err := f.eval(ctx, p, s, stop); err != nil {
			errs = append(errs, err)
		}
	}
	if len(targets) > 0 && len(errs) == len(targets) {
		return fmt.Errorf("parar a gravação no Wispr Flow: %w", errors.Join(errs...))
	}
	// WHY: Flow does not always end every source it opened; once one has ended, a short silence means it is done.
	quiet := time.NewTimer(f.Settle)
	defer quiet.Stop()
	for !r.ended() {
		select {
		case t := <-taps:
			r.take(ctx, t)
			if len(r.closed) > 0 {
				quiet.Reset(f.Quiet)
			}
		case <-quiet.C:
			return nil
		case <-p.c.done:
			return nil
		case <-ctx.Done():
			return nil
		}
	}
	return nil
}

func (f *Flow) waitPage(ctx context.Context, p *process, kind string) (string, error) {
	for {
		ss, changed := p.sessions(kind)
		for _, s := range ss {
			if f.ready(ctx, p, s) {
				return s, nil
			}
		}
		if len(ss) > 0 {
			if err := f.clk.Sleep(ctx, 300*time.Millisecond); err != nil {
				return "", err
			}
			continue
		}
		select {
		case <-changed:
		case <-p.c.done:
			return "", p.c.Err()
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
}

func (f *Flow) ready(ctx context.Context, p *process, session string) bool {
	res, err := p.c.Call(ctx, session, "Runtime.evaluate", map[string]any{"expression": hookJS, "returnByValue": true})
	if err != nil {
		return false
	}
	var v struct {
		Result struct {
			Value string `json:"value"`
		} `json:"result"`
	}
	return json.Unmarshal(res, &v) == nil && v.Result.Value == "ok"
}

func (f *Flow) eval(ctx context.Context, p *process, session, expr string) error {
	res, err := p.c.Call(ctx, session, "Runtime.evaluate", map[string]any{"expression": expr})
	if err != nil {
		return err
	}
	var v struct {
		ExceptionDetails *struct {
			Text string `json:"text"`
		} `json:"exceptionDetails"`
	}
	if json.Unmarshal(res, &v) == nil && v.ExceptionDetails != nil {
		return errors.New(v.ExceptionDetails.Text)
	}
	return nil
}

func jsString(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

type reader struct {
	p       *process
	out     chan<- live.Batch
	session string
	sources map[string]bool
	closed  map[string]bool
}

func (r *reader) ended() bool {
	if len(r.sources) == 0 {
		return true
	}
	for s := range r.sources {
		if !r.closed[s] {
			return false
		}
	}
	return true
}

// WHY: Flow sends the same event to every window showing the transcript; only the recorder window that spoke first counts.
func (r *reader) take(ctx context.Context, t tap) bool {
	if r.session == "" {
		if !r.p.isPage(t.session, pageRecorder) {
			return true
		}
		r.session = t.session
	}
	if t.session != r.session {
		return true
	}
	switch t.ch {
	case chStreamEnd:
		var v struct {
			Source string `json:"source"`
		}
		if json.Unmarshal(t.payload, &v) == nil {
			if r.closed == nil {
				r.closed = map[string]bool{}
			}
			r.closed[v.Source] = true
		}
	case chTranscription:
		b, source, ok := parseTranscription(t.payload)
		if !ok {
			return true
		}
		if r.sources == nil {
			r.sources = map[string]bool{}
		}
		r.sources[source] = true
		select {
		case r.out <- b:
		case <-ctx.Done():
			return false
		}
	}
	return true
}

type wireToken struct {
	Text       string `json:"text"`
	IsFinal    bool   `json:"isFinal"`
	IsEndpoint bool   `json:"isEndpoint"`
	StartMS    int64  `json:"startMs"`
	EndMS      int64  `json:"endMs"`
	Speaker    struct {
		ID int `json:"id"`
	} `json:"speaker"`
}

type wireEvent struct {
	Tokens  []wireToken `json:"tokens"`
	Source  string      `json:"source"`
	Latched bool        `json:"latched"`
}

func parseTranscription(raw json.RawMessage) (live.Batch, string, bool) {
	var e wireEvent
	if json.Unmarshal(raw, &e) != nil {
		return live.Batch{}, "", false
	}
	var sp events.Speaker
	switch e.Source {
	case "mic":
		sp = events.Me
	case "system":
		sp = events.Others
	default:
		return live.Batch{}, "", false
	}
	b := live.Batch{Speaker: sp}
	// WHY: latched marks the mic hearing the speakers (echo); Flow hides those words and so does Soprin.
	if e.Latched && sp == events.Me {
		return b, e.Source, true
	}
	for _, t := range e.Tokens {
		b.Tokens = append(b.Tokens, live.Token{
			Text: t.Text, Final: t.IsFinal, End: t.IsEndpoint, Voice: t.Speaker.ID,
			Start: time.Duration(t.StartMS) * time.Millisecond, Stop: time.Duration(t.EndMS) * time.Millisecond,
		})
	}
	return b, e.Source, true
}
