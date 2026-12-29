package voice

import (
	"context"
	"math"
	"strconv"
	"strings"
	"sync"
	"time"

	"soprin/internal/core/audio"
)

type Embedder interface {
	Embed(ctx context.Context, samples []int16) ([]float32, error)
}

type Config struct {
	Join       float64
	Sure       float64
	ShortBelow time.Duration
	NewAfter   time.Duration
	MinLength  time.Duration
}

// WHY: tuned by replaying a real 35-minute call with four voices online, one stretch at a time, against clustering the whole call at once (adjusted Rand index 0.95).
func DefaultConfig() Config {
	return Config{Join: 0.40, Sure: 0.55, ShortBelow: 2 * time.Second, NewAfter: 2 * time.Second, MinLength: time.Second}
}

type Known struct {
	Name  string    `json:"name"`
	Print []float32 `json:"print"`
}

type Person struct {
	ID   string
	Name string
}

func (p Person) Label() string {
	if p.Name != "" {
		return p.Name
	}
	if n, ok := strings.CutPrefix(p.ID, "p"); ok {
		return "Pessoa " + n
	}
	return ""
}

type cluster struct {
	id    string
	name  string
	sum   []float64
	count int
}

type Identifier struct {
	emb Embedder
	cfg Config

	mu       sync.Mutex
	clusters []*cluster
	numbered int
}

func NewIdentifier(emb Embedder, cfg Config, known []Known) *Identifier {
	id := &Identifier{emb: emb, cfg: cfg}
	for _, k := range known {
		if len(k.Print) == 0 || k.Name == "" {
			continue
		}
		c := &cluster{name: k.Name, sum: unit(k.Print), count: 1}
		id.clusters = append(id.clusters, c)
	}
	return id
}

func (id *Identifier) Identify(ctx context.Context, samples []int16) (Person, error) {
	length := audio.Duration(len(samples))
	if length < id.cfg.MinLength {
		return Person{}, nil
	}
	print, err := id.emb.Embed(ctx, samples)
	if err != nil {
		return Person{}, err
	}
	v := unit(print)
	if v == nil {
		return Person{}, nil
	}

	id.mu.Lock()
	defer id.mu.Unlock()
	best, sim := id.closest(v)
	need := id.cfg.Join
	if length < id.cfg.ShortBelow {
		need = id.cfg.Sure
	}
	switch {
	case best != nil && sim >= need:
		add(best.sum, v)
		best.count++
		return id.confirm(best), nil
	case length >= id.cfg.NewAfter:
		id.clusters = append(id.clusters, &cluster{sum: v, count: 1})
	}
	return Person{}, nil
}

// WHY: a voice heard once is often noise or a voice the model split; it gets a number only when it comes back, so the numbers stay few and in order.
func (id *Identifier) confirm(c *cluster) Person {
	if c.id == "" && (c.name != "" || c.count >= 2) {
		id.numbered++
		c.id = "p" + strconv.Itoa(id.numbered)
	}
	if c.id == "" {
		return Person{}
	}
	return Person{ID: c.id, Name: c.name}
}

func (id *Identifier) Print(personID string) []float32 {
	id.mu.Lock()
	defer id.mu.Unlock()
	for _, c := range id.clusters {
		if c.id == personID && personID != "" {
			return Average([][]float32{toFloat32(c.sum)})
		}
	}
	return nil
}

func (id *Identifier) closest(v []float64) (*cluster, float64) {
	var best *cluster
	bestSim := -2.0
	for _, c := range id.clusters {
		if s := dot(v, c.sum) / norm(c.sum); s > bestSim {
			best, bestSim = c, s
		}
	}
	return best, bestSim
}

func Average(prints [][]float32) []float32 {
	var sum []float64
	for _, p := range prints {
		v := unit(p)
		if v == nil {
			continue
		}
		if sum == nil {
			sum = make([]float64, len(v))
		}
		if len(v) == len(sum) {
			add(sum, v)
		}
	}
	if sum == nil {
		return nil
	}
	return toFloat32(scale(sum, 1/norm(sum)))
}

func unit(p []float32) []float64 {
	v := make([]float64, len(p))
	for i, x := range p {
		v[i] = float64(x)
	}
	n := norm(v)
	if n == 0 || math.IsNaN(n) {
		return nil
	}
	return scale(v, 1/n)
}

func scale(v []float64, k float64) []float64 {
	for i := range v {
		v[i] *= k
	}
	return v
}

func add(dst, v []float64) {
	for i := range dst {
		dst[i] += v[i]
	}
}

func dot(a, b []float64) float64 {
	var s float64
	for i := range a {
		s += a[i] * b[i]
	}
	return s
}

func norm(v []float64) float64 { return math.Sqrt(dot(v, v)) }

func toFloat32(v []float64) []float32 {
	out := make([]float32, len(v))
	for i, x := range v {
		out[i] = float32(x)
	}
	return out
}
