package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"soprin/internal/adapters/store"
	"soprin/internal/adapters/unixsock"
	"soprin/internal/adapters/wespeaker"
	"soprin/internal/clock"
	"soprin/internal/core/api"
	"soprin/internal/core/assist"
	"soprin/internal/core/audio"
	"soprin/internal/core/events"
	"soprin/internal/core/voice"
)

const (
	namesFile = "pessoas.json"
	knownFile = "conhecidas.json"
	// WHY: a few dozen stretches already give a stable print; more only costs time when naming from the history.
	printStretches = 30
)

func voicesDir() string {
	if d := os.Getenv("XDG_DATA_HOME"); d != "" {
		return filepath.Join(d, "soprin", "vozes")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "share", "soprin", "vozes")
}

func readNames(dir string) map[string]string {
	names := map[string]string{}
	if b, err := os.ReadFile(filepath.Join(dir, namesFile)); err == nil {
		_ = json.Unmarshal(b, &names)
	}
	return names
}

func writeNames(dir string, names map[string]string) error {
	b, err := json.MarshalIndent(names, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, namesFile), append(b, '\n'), 0o644)
}

func namesNote(dir string) string {
	names := readNames(dir)
	ids := make([]string, 0, len(names))
	for id, n := range names {
		if n != "" {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return ""
	}
	sort.Strings(ids)
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = voice.Person{ID: id}.Label() + " é " + names[id]
	}
	return "Na transcrição, " + strings.Join(parts, "; ") + "."
}

func readKnown() []voice.Known {
	var known []voice.Known
	if b, err := os.ReadFile(filepath.Join(voicesDir(), knownFile)); err == nil {
		_ = json.Unmarshal(b, &known)
	}
	return known
}

func rememberVoice(name string, print []float32) error {
	known := readKnown()
	kept := known[:0]
	for _, k := range known {
		if !strings.EqualFold(k.Name, name) {
			kept = append(kept, k)
		}
	}
	kept = append(kept, voice.Known{Name: name, Print: print})
	if err := os.MkdirAll(voicesDir(), 0o700); err != nil {
		return err
	}
	b, err := json.Marshal(kept)
	if err != nil {
		return err
	}
	// SAFETY: a voice print identifies a person; the file stays readable only by the user.
	return os.WriteFile(filepath.Join(voicesDir(), knownFile), b, 0o600)
}

type voiceModel struct {
	mu sync.Mutex
	m  *wespeaker.Model
}

// WHY: a failure is not kept, so downloading the model later works without restarting soprin.
func (v *voiceModel) open() (*wespeaker.Model, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.m != nil {
		return v.m, nil
	}
	m, err := wespeaker.Open(voicesDir())
	if err != nil {
		return nil, err
	}
	v.m = m
	return m, nil
}

func (h *host) identifier(o api.StartOptions) *voice.Identifier {
	if o.NoVoices {
		return nil
	}
	m, err := h.voices.open()
	if err != nil {
		if !errors.Is(err, wespeaker.ErrNoModel) {
			fmt.Fprintln(os.Stderr, "soprin: as vozes de Outros não serão separadas:", err)
		}
		return nil
	}
	return voice.NewIdentifier(m, voice.DefaultConfig(), readKnown())
}

func (h *host) Rename(ctx context.Context, dir, person, name string) error {
	name = strings.TrimSpace(name)
	rec := h.current()
	if dir == "" {
		if rec == nil {
			return errors.New("nenhuma reunião gravando; diga a pasta da reunião")
		}
		dir = rec.sess.Status().Dir
	}
	if !store.Inside(h.base, dir) {
		return fmt.Errorf("%s não é uma reunião de %s", dir, h.base)
	}
	names := readNames(dir)
	if name == "" {
		delete(names, person)
	} else {
		names[person] = name
	}
	if err := writeNames(dir, names); err != nil {
		return err
	}
	live := rec != nil && rec.sess.Status().Dir == dir
	if live && rec.asst != nil {
		rec.asst.Rename(person, name)
	}
	h.hub.Publish(events.PersonNamed(h.clk.Now(), dir, person, name))
	if name == "" {
		return nil
	}
	var print []float32
	if live && rec.voices != nil {
		print = rec.voices.Print(person)
	}
	if print == nil {
		var err error
		if print, err = h.printFromChunks(ctx, dir, person); err != nil {
			return fmt.Errorf("o nome ficou, mas a voz não foi guardada: %w", err)
		}
	}
	if print == nil {
		return nil
	}
	return rememberVoice(name, print)
}

func (h *host) printFromChunks(ctx context.Context, dir, person string) ([]float32, error) {
	evs, err := store.ReadEvents(dir)
	if err != nil {
		return nil, err
	}
	var chunks []string
	for _, e := range evs {
		if u := e.Utterance; u != nil && u.Person == person && u.End-u.Start >= 2 {
			chunks = append(chunks, u.Chunk)
		}
	}
	if len(chunks) == 0 {
		return nil, nil
	}
	m, err := h.voices.open()
	if err != nil {
		return nil, err
	}
	var prints [][]float32
	for _, c := range chunks[:min(len(chunks), printStretches)] {
		samples, err := readChunk(filepath.Join(dir, "chunks", c))
		if err != nil {
			continue
		}
		if p, err := m.Embed(ctx, samples); err == nil {
			prints = append(prints, p)
		}
	}
	return voice.Average(prints), nil
}

func (h *host) Voices(ctx context.Context, action string) (api.VoicesInfo, error) {
	switch action {
	case api.VoicesDownload:
		if err := wespeaker.Download(ctx, voicesDir()); err != nil {
			return api.VoicesInfo{}, err
		}
	case api.VoicesForget:
		if err := os.Remove(filepath.Join(voicesDir(), knownFile)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return api.VoicesInfo{}, err
		}
	case "":
	default:
		return api.VoicesInfo{}, fmt.Errorf("voices: ação %q desconhecida", action)
	}
	return h.voicesInfo(), nil
}

func (h *host) voicesInfo() api.VoicesInfo {
	info := api.VoicesInfo{Model: wespeaker.HasModel(voicesDir()), ModelMB: wespeaker.ModelBytes >> 20}
	lib, err := wespeaker.Runtime()
	info.Runtime = lib
	if err == nil && info.Model {
		_, err = h.voices.open()
	}
	if err != nil {
		info.Error = err.Error()
	}
	info.Ready = info.Model && err == nil
	for _, k := range readKnown() {
		info.Known = append(info.Known, k.Name)
	}
	return info
}

func vozes(args []string) error {
	sub := ""
	if len(args) > 0 {
		sub, args = args[0], args[1:]
	}
	h := newHost("")
	switch sub {
	case "":
		return printVoices(h.voicesInfo())
	case "baixar":
		fmt.Fprintf(os.Stderr, "baixando o modelo de vozes (%d MB)…\n", wespeaker.ModelBytes>>20)
		info, err := h.Voices(context.Background(), api.VoicesDownload)
		if err != nil {
			return err
		}
		return printVoices(info)
	case "esquecer":
		_, err := h.Voices(context.Background(), api.VoicesForget)
		if err == nil {
			fmt.Println("vozes conhecidas apagadas")
		}
		return err
	case "testar":
		if len(args) != 1 {
			return errors.New("uso: soprin vozes testar PASTA_DA_REUNIAO")
		}
		return trySeparating(h, args[0])
	}
	return errors.New("uso: soprin vozes [baixar|esquecer|testar PASTA]")
}

func printVoices(v api.VoicesInfo) error {
	state := "pronto: as falas de Outros saem como Pessoa 1, Pessoa 2…"
	switch {
	case !v.Model:
		state = fmt.Sprintf("falta o modelo (%d MB): soprin vozes baixar", v.ModelMB)
	case !v.Ready:
		state = "não funciona: " + v.Error
	}
	fmt.Println("separar vozes:", state)
	if v.Runtime != "" {
		fmt.Println("onnxruntime:  ", v.Runtime)
	}
	if len(v.Known) > 0 {
		fmt.Println("conhecidas:   ", strings.Join(v.Known, ", "))
	}
	fmt.Println("pasta:        ", voicesDir())
	return nil
}

func trySeparating(h *host, dir string) error {
	m, err := h.voices.open()
	if err != nil {
		return err
	}
	evs, err := store.ReadEvents(dir)
	if err != nil {
		return err
	}
	var us []events.Utterance
	seen := map[string]bool{}
	for _, e := range evs {
		if u := e.Utterance; u != nil && u.Speaker == events.Others && !seen[u.Chunk] {
			seen[u.Chunk] = true
			us = append(us, *u)
		}
	}
	sort.SliceStable(us, func(i, j int) bool { return us[i].Start < us[j].Start })
	timed := &timedEmbedder{m: m, clk: h.clk}
	id := voice.NewIdentifier(timed, voice.DefaultConfig(), readKnown())
	type group struct {
		lines   []events.Utterance
		seconds float64
	}
	groups := map[string]*group{}
	var order []string
	for _, u := range us {
		samples, err := readChunk(filepath.Join(dir, "chunks", u.Chunk))
		if err != nil {
			return err
		}
		p, err := id.Identify(context.Background(), samples)
		if err != nil {
			return err
		}
		key := p.Label()
		if key == "" {
			key = "Outros (sem certeza)"
		}
		if groups[key] == nil {
			groups[key] = &group{}
			order = append(order, key)
		}
		groups[key].lines = append(groups[key].lines, u)
		groups[key].seconds += u.End - u.Start
	}
	fmt.Printf("%d falas de Outros; modelo: mediana %s, máximo %s por trecho\n", len(us), timed.median(), timed.max())
	for _, k := range order {
		g := groups[k]
		fmt.Printf("\n%s: %d falas, %.0f s\n", k, len(g.lines), g.seconds)
		sorted := append([]events.Utterance(nil), g.lines...)
		sort.SliceStable(sorted, func(i, j int) bool { return len(sorted[i].Text) > len(sorted[j].Text) })
		for _, u := range sorted[:min(len(sorted), 4)] {
			text := []rune(u.Text)
			if len(text) > 100 {
				text = append(text[:100], '…')
			}
			fmt.Printf("  [%02d:%02d] %s\n", int(u.Start)/60, int(u.Start)%60, string(text))
		}
	}
	return nil
}

type timedEmbedder struct {
	m     voice.Embedder
	clk   clock.Clock
	times []time.Duration
}

func (t *timedEmbedder) Embed(ctx context.Context, s []int16) ([]float32, error) {
	t0 := t.clk.Now()
	p, err := t.m.Embed(ctx, s)
	t.times = append(t.times, t.clk.Now().Sub(t0))
	return p, err
}

func (t *timedEmbedder) sorted() []time.Duration {
	s := append([]time.Duration(nil), t.times...)
	sort.Slice(s, func(i, j int) bool { return s[i] < s[j] })
	return s
}

func (t *timedEmbedder) median() time.Duration {
	if s := t.sorted(); len(s) > 0 {
		return s[len(s)/2].Round(time.Millisecond)
	}
	return 0
}

func (t *timedEmbedder) max() time.Duration {
	if s := t.sorted(); len(s) > 0 {
		return s[len(s)-1].Round(time.Millisecond)
	}
	return 0
}

func nomear(args []string) error {
	fs := flag.NewFlagSet("nomear", flag.ExitOnError)
	dir := fs.String("dir", "", "pasta da reunião; vazio = a que está gravando")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() < 1 {
		return errors.New("uso: soprin nomear [-dir PASTA] p1 [NOME]  (sem nome volta a Pessoa 1)")
	}
	person, name := fs.Arg(0), strings.Join(fs.Args()[1:], " ")
	if *dir != "" {
		if abs, err := filepath.Abs(*dir); err == nil {
			*dir = abs
		}
	}
	_, err := call(api.Request{Cmd: api.CmdRename, Dir: *dir, Person: person, Name: name}, time.Minute)
	if errors.Is(err, unixsock.ErrNotRunning) && *dir != "" {
		base, berr := baseDir()
		if berr != nil {
			return berr
		}
		err = newHost(base).Rename(context.Background(), *dir, person, name)
	}
	return err
}

func readChunk(path string) ([]int16, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	return audio.ReadWAV(bufio.NewReader(f))
}

func applyNames(dir string, lines []assist.Line) []assist.Line {
	return assist.Named(lines, readNames(dir))
}
