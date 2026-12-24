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

type Provider interface {
	Agent
	Account
}
