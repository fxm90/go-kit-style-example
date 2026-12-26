package service_test

import (
	"errors"
	"testing"

	"go-kit-style-example/greeting/service"
)

func TestGreet(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr error
	}{
		{name: "greets by name", input: "Felix", want: "Hello, Felix!"},
		{name: "trims spaces", input: " Felix ", want: "Hello, Felix!"},
		{name: "trims tabs and newlines", input: "\tFelix\n", want: "Hello, Felix!"},
		{name: "rejects empty name", input: "", wantErr: service.ErrEmptyName},
		{name: "rejects whitespace-only name", input: " \t\n", wantErr: service.ErrEmptyName},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := service.New().Greet(t.Context(), tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}

			if got != tt.want {
				t.Errorf("greeting = %q, want %q", got, tt.want)
			}
		})
	}
}
