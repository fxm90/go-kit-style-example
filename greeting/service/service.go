// Package service holds the business logic. It knows nothing about HTTP or JSON.
package service

import (
	"context"
	"errors"
	"strings"
)

var ErrEmptyName = errors.New("name is empty")

// Service greets people by name.
type Service interface {
	Greet(ctx context.Context, name string) (string, error)
}

type greeter struct{}

func New() Service {
	return greeter{}
}

func (greeter) Greet(_ context.Context, name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", ErrEmptyName
	}

	return "Hello, " + name + "!", nil
}
