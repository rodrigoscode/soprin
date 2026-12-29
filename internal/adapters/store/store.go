package store

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"soprin/internal/core/api"
	"soprin/internal/core/audio"
	"soprin/internal/core/events"
)

type Store struct {
	Dir        string
	statusPath string

	mu     sync.Mutex
	events *os.File
	md     *os.File
	raw    map[events.Speaker]*bufio.Writer
	rawF   []*os.File
}

var nonSlug = regexp.MustCompile(`[^\p{L}\p{N}]+`)

func DirName(now time.Time, title string) string {
	stamp := now.Format("2006-01-02_1504")
	slug := strings.Trim(nonSlug.ReplaceAllString(strings.ToLower(title), "-"), "-")
	if slug == "" {
		return stamp
	}
	return stamp + "_" + slug
}

func Create(base, title string, now time.Time, statusPath string) (*Store, error) {
	dir := filepath.Join(base, DirName(now, title))
	if err := os.MkdirAll(filepath.Join(dir, "chunks"), 0o755); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(statusPath), 0o700); err != nil {
		return nil, err
	}
	s := &Store{Dir: dir, statusPath: statusPath, raw: map[events.Speaker]*bufio.Writer{}}
	var err error
	if s.events, err = open(filepath.Join(dir, "events.jsonl")); err != nil {
		return nil, err
	}
	if s.md, err = open(filepath.Join(dir, "transcript.md")); err != nil {
		return nil, err
	}
	if _, err := fmt.Fprintf(s.md, "# %s\n\n_%s_\n\n", title, now.Format("02/01/2006 15:04")); err != nil {
		return nil, err
	}
	return s, nil
}

func open(p string) (*os.File, error) {
	return os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
}

func (s *Store) Emit(e events.Event) error {
	if e.Type.SocketOnly() {
		return fmt.Errorf("%s não vai para o events.jsonl: é só para quem assina o socket; publique no hub (hub.Publish), não num Sink que inclua o store", e.Type)
	}
	b, err := json.Marshal(e)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.events.Write(append(b, '\n')); err != nil {
		return err
	}
	if u := e.Utterance; u != nil {
		_, err = fmt.Fprintf(s.md, "**[%s] %s:** %s\n\n", hms(u.Start), u.Label, u.Text)
	}
	return err
}

func hms(sec float64) string {
	t := int(sec)
	return fmt.Sprintf("%02d:%02d:%02d", t/3600, t%3600/60, t%60)
}

func (s *Store) SaveChunk(sp events.Speaker, idx int, samples []int16) (string, error) {
	p := filepath.Join(s.Dir, "chunks", fmt.Sprintf("%s-%04d.wav", sp, idx))
	f, err := os.Create(p)
	if err != nil {
		return "", err
	}
	w := bufio.NewWriter(f)
	if err := audio.WriteWAV(w, samples); err != nil {
		_ = f.Close()
		return "", err
	}
	if err := w.Flush(); err != nil {
		_ = f.Close()
		return "", err
	}
	return p, f.Close()
}

func (s *Store) RawPath(sp events.Speaker) string {
	return filepath.Join(s.Dir, string(sp)+".pcm")
}

func (s *Store) AppendRaw(sp events.Speaker, f audio.Frame) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	w, ok := s.raw[sp]
	if !ok {
		file, err := open(s.RawPath(sp))
		if err != nil {
			return err
		}
		s.rawF = append(s.rawF, file)
		w = bufio.NewWriterSize(file, 64<<10)
		s.raw[sp] = w
	}
	return audio.WritePCM(w, f)
}

func (s *Store) WriteStatus(st events.Status) error {
	b, err := json.Marshal(st)
	if err != nil {
		return err
	}
	tmp := s.statusPath + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	// WHY: rename is atomic, so the bar never reads a half-written status.json.
	return os.Rename(tmp, s.statusPath)
}

func ReadEvents(dir string) ([]events.Event, error) {
	f, err := os.Open(filepath.Join(dir, "events.jsonl"))
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	var out []events.Event
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64<<10), 4<<20)
	for sc.Scan() {
		var e events.Event
		if json.Unmarshal(sc.Bytes(), &e) == nil {
			out = append(out, e)
		}
	}
	return out, sc.Err()
}

func List(base string) ([]api.MeetingInfo, error) {
	entries, err := os.ReadDir(base)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []api.MeetingInfo
	for _, ent := range entries {
		if !ent.IsDir() {
			continue
		}
		dir := filepath.Join(base, ent.Name())
		evs, err := ReadEvents(dir)
		if err != nil || len(evs) == 0 || evs[0].Meeting == nil {
			continue
		}
		info := api.MeetingInfo{Dir: dir, Title: evs[0].Meeting.Title, Start: evs[0].At}
		for _, e := range evs {
			info.Duration = max(info.Duration, e.T)
			if e.Utterance != nil {
				info.Lines++
			}
		}
		out = append(out, info)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Start.After(out[j].Start) })
	return out, nil
}

// WHY: the socket accepts a path from any local client; only meeting folders under base may be read.
func Inside(base, dir string) bool {
	rel, err := filepath.Rel(base, dir)
	return err == nil && rel != "." && !strings.HasPrefix(rel, "..") && !filepath.IsAbs(rel)
}

func (s *Store) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	var first error
	keep := func(err error) {
		if first == nil {
			first = err
		}
	}
	for _, w := range s.raw {
		keep(w.Flush())
	}
	for _, f := range s.rawF {
		keep(f.Close())
	}
	keep(s.events.Close())
	keep(s.md.Close())
	return first
}
