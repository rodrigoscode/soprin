//go:build !linux

package wespeaker

import (
	"context"
	"errors"
)

var errUnsupported = errors.New("separar as vozes ainda só funciona no Linux")

type Model struct{}

func Open(string) (*Model, error) { return nil, errUnsupported }

func (*Model) Embed(context.Context, []int16) ([]float32, error) { return nil, errUnsupported }

func (*Model) Close() error { return nil }
