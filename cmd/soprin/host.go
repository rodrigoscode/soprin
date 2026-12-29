package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"soprin/internal/adapters/ffmpeg"
	"soprin/internal/adapters/hyprland"
	"soprin/internal/adapters/pulse"
	"soprin/internal/adapters/store"
	"soprin/internal/adapters/superwhisper"
	"soprin/internal/adapters/wisprflow"
	"soprin/internal/clock"
	"soprin/internal/core/api"
	"soprin/internal/core/assist"
	"soprin/internal/core/events"
	"soprin/internal/core/hub"
	"soprin/internal/core/live"
	"soprin/internal/core/meeting"
	"soprin/internal/core/vad"
	"soprin/internal/core/voice"
)

var errBusy = errors.New("já tem uma reunião gravando; pare antes de começar outra")

type host struct {
	base string
	hub  *hub.Hub
	clk  clock.Clock

	mu     sync.Mutex
	cur    *recording
	last   events.Status
	voices voiceModel
	flow   *wisprflow.Flow
}

type recording struct {
	sess   *meeting.Session
	asst   *assist.Assistant
	prov   agentProvider
	voices *voice.Identifier
	stop   context.CancelFunc
	done   chan error
}

func newHost(base string) *host {
	flow := wisprflow.New(clock.Real{})
	if hyprland.Running() {
		flow.Hide = func(ctx context.Context, pid int) error { return hyprland.Hide(ctx, pid, "Meeting Recorder") }
	}
	return &host{base: base, hub: hub.New(), clk: clock.Real{}, last: events.Status{V: events.SchemaVersion}, flow: flow}
}

func (h *host) Start(o api.StartOptions) (events.Status, error) {
	rec, err := h.begin(o)
	if err != nil {
		return events.Status{}, err
	}
	return rec.sess.Status(), nil
}

func (h *host) current() *recording {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.cur
}

func (h *host) begin(o api.StartOptions) (*recording, error) {
	h.mu.Lock()
	busy := h.cur != nil
	h.mu.Unlock()
	if busy {
		return nil, errBusy
	}
	mode := assist.Meeting
	if o.Mode != "" {
		m, err := assist.ParseMode(o.Mode)
		if err != nil {
			return nil, err
		}
		mode = m
	}
	cfg := vad.DefaultConfig()
	if o.PauseMS > 0 {
		cfg.SilenceEnd = time.Duration(o.PauseMS) * time.Millisecond
	}
	if o.MaxChunkMS > 0 {
		cfg.MaxChunk = time.Duration(o.MaxChunkMS) * time.Millisecond
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	engine, err := engineFor(o, wisprflow.Installed())
	if err != nil {
		return nil, err
	}
	var lt live.Transcriber
	tracks := tracksFor(o)
	if engine == engineFlow {
		lt, tracks = h.flow, nil
	}

	var prov agentProvider
	if o.Agent != "" && o.Agent != "nenhum" {
		p, err := readyProvider(o.Agent, o.Model)
		if err != nil {
			return nil, err
		}
		prov = p
	}
	profile, err := readProfile(o.Profile)
	if err != nil {
		return nil, err
	}

	name := o.Title
	if name == "" {
		name = "Reunião " + h.clk.Now().Format("02/01 15:04")
	}
	st, err := store.Create(h.base, name, h.clk.Now(), statusPath())
	if err != nil {
		return nil, err
	}
	if err := saveContext(st.Dir, o.Context); err != nil {
		_ = st.Close()
		return nil, err
	}
	listeners := []meeting.Listener{h.hub}
	var asst *assist.Assistant
	var prev previous
	if prov != nil && o.Title != "" {
		prev = previousMeeting(h.base, o.Title, st.Dir)
	}
	if prov != nil {
		asst = assist.New(assist.Config{Mode: mode, Profile: profile, Context: o.Context, Previous: prev.notes, Auto: !o.Manual}, h.clk, prov, events.Tee{st, h.hub})
		listeners = append(listeners, asst)
	}
	agentName := ""
	if prov != nil {
		agentName = prov.Name()
	}
	var ident *voice.Identifier
	if lt == nil {
		ident = h.identifier(o)
	}
	mcfg := meeting.Config{Title: name, Dir: st.Dir, PID: os.Getpid(), VAD: cfg, Listeners: listeners,
		Agent: agentName, Mode: string(mode), Previous: prev.label, Live: lt}
	if ident != nil {
		mcfg.Voices = ident
	}
	sess := meeting.New(mcfg, h.clk, st, superwhisper.New(h.clk), tracks)

	ctx, stop := context.WithCancel(context.Background())
	rec := &recording{sess: sess, asst: asst, prov: prov, voices: ident, stop: stop, done: make(chan error, 1)}
	h.mu.Lock()
	if h.cur != nil {
		h.mu.Unlock()
		stop()
		_ = st.Close()
		return nil, errBusy
	}
	h.cur = rec
	h.mu.Unlock()

	go func() {
		runErr := sess.Run(ctx)
		closeErr := st.Close()
		convErr := compressTracks(st, tracks)
		h.mu.Lock()
		h.last = sess.Status()
		h.cur = nil
		h.mu.Unlock()
		stop()
		var notesErr error
		fromFlow := false
		if lt != nil && h.last.Lines > 0 {
			fromFlow = h.flowNotes(st.Dir, name)
		}
		if !fromFlow && prov != nil && !o.NoNotes && h.last.Lines > 0 {
			notesErr = h.autoNotes(notesJob{dir: st.Dir, template: o.Template, profile: profile, ag: prov}, name)
		}
		rec.done <- errors.Join(runErr, closeErr, convErr, notesErr)
	}()
	return rec, nil
}

const (
	engineFlow         = "flow"
	engineSuperwhisper = "superwhisper"
)

func engineFor(o api.StartOptions, flowInstalled bool) (string, error) {
	switch o.Engine {
	case "":
		if o.File == "" && flowInstalled {
			return engineFlow, nil
		}
		return engineSuperwhisper, nil
	case engineSuperwhisper:
		return engineSuperwhisper, nil
	case engineFlow:
		if o.File != "" {
			return "", errors.New("o Wispr Flow grava o microfone e o som do computador; para um arquivo use -motor superwhisper")
		}
		if !flowInstalled {
			return "", wisprflow.ErrNotInstalled
		}
		return engineFlow, nil
	}
	return "", fmt.Errorf("motor %q desconhecido: use flow ou superwhisper", o.Engine)
}

func tracksFor(o api.StartOptions) []meeting.Track {
	if o.File != "" {
		return []meeting.Track{{Speaker: events.Others, Source: ffmpeg.File{Path: o.File, Realtime: o.Realtime}}}
	}
	mic, system := o.Mic, o.System
	if mic == "" {
		mic = pulse.DefaultMic
	}
	if system == "" {
		system = pulse.DefaultSystem
	}
	tracks := []meeting.Track{{Speaker: events.Me, Source: pulse.Source{Device: mic}}}
	if !o.NoSystem {
		tracks = append(tracks, meeting.Track{Speaker: events.Others, Source: pulse.Source{Device: system}})
	}
	return tracks
}

func compressTracks(st *store.Store, tracks []meeting.Track) error {
	var errs []error
	for _, t := range tracks {
		pcm := st.RawPath(t.Speaker)
		if info, err := os.Stat(pcm); err == nil && info.Size() > 0 {
			ogg := strings.TrimSuffix(pcm, ".pcm") + ".ogg"
			if err := ffmpeg.PCMToOpus(context.Background(), pcm, ogg); err != nil {
				errs = append(errs, err)
			} else {
				_ = os.Remove(pcm)
			}
		}
	}
	return errors.Join(errs...)
}

func (h *host) Stop() {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.cur != nil {
		h.cur.stop()
	}
}

func (h *host) Status() events.Status {
	h.mu.Lock()
	rec := h.cur
	last := h.last
	h.mu.Unlock()
	if rec != nil {
		return rec.sess.Status()
	}
	last.Recording = false
	return last
}

func (h *host) assistant() (*assist.Assistant, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.cur == nil {
		return nil, errors.New("nenhuma reunião gravando")
	}
	if h.cur.asst == nil {
		return nil, api.ErrNoAssistant
	}
	return h.cur.asst, nil
}

func (h *host) Answer(id int) (events.Question, error) {
	a, err := h.assistant()
	if err != nil {
		return events.Question{}, err
	}
	return a.Answer(id)
}

func (h *host) Agents(ctx context.Context) []api.AgentInfo { return agentInfos(ctx) }

func (h *host) Logout(ctx context.Context, name string) error { return logoutAgent(ctx, name) }

func (h *host) Ask(ctx context.Context, text string) (events.Answer, error) {
	a, err := h.assistant()
	if err != nil {
		return events.Answer{}, err
	}
	return a.Ask(ctx, text)
}

func (h *host) Meetings() ([]api.MeetingInfo, error) { return store.List(h.base) }

func (h *host) Meeting(dir string) (api.MeetingDetail, error) {
	if !store.Inside(h.base, dir) {
		return api.MeetingDetail{}, fmt.Errorf("%s não é uma reunião de %s", dir, h.base)
	}
	evs, err := store.ReadEvents(dir)
	if err != nil {
		return api.MeetingDetail{}, err
	}
	refined := readRefined(dir)
	if len(refined) > 0 {
		evs = withRefined(evs, refined)
	}
	return api.MeetingDetail{Events: evs, Notes: readText(dir, notesFile), Context: readText(dir, contextFile), Names: readNames(dir), Refined: len(refined) > 0}, nil
}

const notesTimeout = 4 * time.Minute

func (h *host) flowNotes(dir, title string) bool {
	h.hub.Publish(events.NotesStart(h.clk.Now(), title, dir, flowTemplate))
	fmt.Fprintln(os.Stderr, "soprin: esperando o resumo do Wispr Flow…")
	ctx, cancel := context.WithTimeout(context.Background(), importTimeout)
	defer cancel()
	text, err := importFlow(ctx, h.flow, dir)
	if err != nil || text == "" {
		if err != nil && !errors.Is(err, wisprflow.ErrNoSummary) {
			fmt.Fprintln(os.Stderr, "soprin:", err)
		}
		return false
	}
	h.hub.Publish(events.NotesReady(h.clk.Now(), title, dir, flowTemplate, text))
	return true
}

func (h *host) autoNotes(j notesJob, title string) error {
	name := j.template
	h.hub.Publish(events.NotesStart(h.clk.Now(), title, j.dir, name))
	fmt.Fprintln(os.Stderr, "soprin: escrevendo as notas da reunião…")
	ctx, cancel := context.WithTimeout(context.Background(), notesTimeout)
	defer cancel()
	text, err := writeNotes(ctx, j)
	if err != nil {
		h.hub.Publish(events.NotesError(h.clk.Now(), title, j.dir, err))
		return fmt.Errorf("notas: %w", err)
	}
	h.hub.Publish(events.NotesReady(h.clk.Now(), title, j.dir, name, text))
	return nil
}

// WHY: an explicit agent wins; otherwise the one helping the meeting in progress answers, so the GUI need not know which.
func (h *host) agentFor(name, model string) (agentProvider, error) {
	if name == "" {
		if rec := h.current(); rec != nil && rec.prov != nil {
			return rec.prov, nil
		}
		name = "claude"
	}
	if name == "nenhum" {
		return nil, api.ErrNoAssistant
	}
	return readyProvider(name, model)
}

func (h *host) Notes(ctx context.Context, dir, template, agentName, model string) (string, error) {
	if !store.Inside(h.base, dir) {
		return "", fmt.Errorf("%s não é uma reunião de %s", dir, h.base)
	}
	prov, err := h.agentFor(agentName, model)
	if err != nil {
		return "", err
	}
	title := filepath.Base(dir)
	if evs, err := store.ReadEvents(dir); err == nil && len(evs) > 0 && evs[0].Meeting != nil {
		title = evs[0].Meeting.Title
	}
	h.hub.Publish(events.NotesStart(h.clk.Now(), title, dir, template))
	ctx, cancel := context.WithTimeout(ctx, notesTimeout)
	defer cancel()
	text, err := writeNotes(ctx, notesJob{dir: dir, template: template, ag: prov})
	if err != nil {
		h.hub.Publish(events.NotesError(h.clk.Now(), title, dir, err))
		return "", err
	}
	h.hub.Publish(events.NotesReady(h.clk.Now(), title, dir, template, text))
	return text, nil
}

func (h *host) Templates() []api.TemplateInfo { return templateInfos() }

func (h *host) Mini() { h.hub.Publish(events.Mini(h.clk.Now())) }

func (h *host) AskHistory(ctx context.Context, agentName, model, text string) (events.Answer, error) {
	prov, err := h.agentFor(agentName, model)
	if err != nil {
		return events.Answer{}, err
	}
	return askHistory(ctx, h.clk, h.base, prov, text)
}

func (h *host) subscribe() (<-chan events.Event, func()) { return h.hub.Subscribe(512) }

func saveContext(dir, text string) error {
	if text = strings.TrimSpace(text); text == "" {
		return nil
	}
	if err := os.WriteFile(filepath.Join(dir, "contexto.md"), []byte(text+"\n"), 0o600); err != nil {
		return fmt.Errorf("contexto: %w", err)
	}
	return nil
}

func readProfile(paths []string) (string, error) {
	var b strings.Builder
	for _, p := range paths {
		if p = strings.TrimSpace(p); p == "" {
			continue
		}
		if rest, ok := strings.CutPrefix(p, "~/"); ok {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", fmt.Errorf("perfil: %w", err)
			}
			p = filepath.Join(home, rest)
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return "", fmt.Errorf("perfil: %w", err)
		}
		fmt.Fprintf(&b, "## %s\n%s\n\n", filepath.Base(p), data)
	}
	return b.String(), nil
}
