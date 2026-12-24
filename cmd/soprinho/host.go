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

	"soprinho/internal/adapters/ffmpeg"
	"soprinho/internal/adapters/pulse"
	"soprinho/internal/adapters/store"
	"soprinho/internal/adapters/superwhisper"
	"soprinho/internal/clock"
	"soprinho/internal/core/api"
	"soprinho/internal/core/assist"
	"soprinho/internal/core/events"
	"soprinho/internal/core/hub"
	"soprinho/internal/core/meeting"
	"soprinho/internal/core/vad"
)

var errBusy = errors.New("já tem uma reunião gravando; pare antes de começar outra")

type host struct {
	base string
	hub  *hub.Hub
	clk  clock.Clock

	mu   sync.Mutex
	cur  *recording
	last events.Status
}

type recording struct {
	sess *meeting.Session
	asst *assist.Assistant
	stop context.CancelFunc
	done chan error
}

func newHost(base string) *host {
	return &host{base: base, hub: hub.New(), clk: clock.Real{}, last: events.Status{V: events.SchemaVersion}}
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
	tracks := tracksFor(o)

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
	listeners := []meeting.Listener{h.hub}
	var asst *assist.Assistant
	if prov != nil {
		asst = assist.New(assist.Config{Mode: mode, Profile: profile, Auto: !o.Manual}, h.clk, prov, events.Tee{st, h.hub})
		listeners = append(listeners, asst)
	}
	agentName := ""
	if prov != nil {
		agentName = prov.Name()
	}
	sess := meeting.New(meeting.Config{Title: name, Dir: st.Dir, PID: os.Getpid(), VAD: cfg, Listeners: listeners,
		Agent: agentName, Mode: string(mode)},
		h.clk, st, superwhisper.New(h.clk), tracks)

	ctx, stop := context.WithCancel(context.Background())
	rec := &recording{sess: sess, asst: asst, stop: stop, done: make(chan error, 1)}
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
		rec.done <- errors.Join(runErr, closeErr, convErr)
	}()
	return rec, nil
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

func (h *host) Meeting(dir string) ([]events.Event, error) {
	if !store.Inside(h.base, dir) {
		return nil, fmt.Errorf("%s não é uma reunião de %s", dir, h.base)
	}
	return store.ReadEvents(dir)
}

func (h *host) subscribe() (<-chan events.Event, func()) { return h.hub.Subscribe(512) }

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
