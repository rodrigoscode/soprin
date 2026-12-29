package agent

import (
	"context"
	"errors"
	"io"
)

var (
	ErrNotInstalled = errors.New("não está instalado")
	ErrNoLogout     = errors.New("não tem logout pela linha de comando")
)

type Prompt struct {
	System string
	User   string
}

type Agent interface {
	Name() string
	Ask(ctx context.Context, p Prompt) (string, error)
}

type AuthStatus struct {
	LoggedIn bool
	Detail   string
}

type Terminal struct {
	In  io.Reader
	Out io.Writer
}

type Account interface {
	Name() string
	Status(ctx context.Context) (AuthStatus, error)
	Login(ctx context.Context, term Terminal) error
	Logout(ctx context.Context) error
}

type Speed string

const (
	SpeedFast     Speed = "fast"
	SpeedBalanced Speed = "balanced"
	SpeedSlow     Speed = "slow"
)

type Model struct {
	ID          string
	Label       string
	Speed       Speed
	Note        string
	Recommended bool
}

type Catalog interface {
	Models() []Model
}

type Provider interface {
	Agent
	Account
	Catalog
}

// WHY: with no model marked, the first one listed wins, and with no catalog "" keeps the CLI's own default.
func Recommended(models []Model) string {
	for _, m := range models {
		if m.Recommended {
			return m.ID
		}
	}
	if len(models) > 0 {
		return models[0].ID
	}
	return ""
}
