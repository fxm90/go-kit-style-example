// Package endpoint adapts each service method to a protocol-independent Endpoint.
package endpoint

import (
	"context"

	"go-kit-style-example/greeting/service"
)

// Endpoint is one operation with a generic signature, as in Go kit.
type Endpoint func(ctx context.Context, request any) (response any, err error)

type GreetRequest struct {
	Name string `json:"name"`
}

type GreetResponse struct {
	Greeting string `json:"greeting"`
}

// MakeGreetEndpoint returns business errors as the error, for the transport to map.
func MakeGreetEndpoint(s service.Service) Endpoint {
	return func(ctx context.Context, request any) (any, error) {
		req := request.(GreetRequest)
		greeting, err := s.Greet(ctx, req.Name)
		if err != nil {
			return nil, err
		}

		return GreetResponse{Greeting: greeting}, nil
	}
}
