// Package transport exposes the endpoints over HTTP.
package transport

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"go-kit-style-example/greeting/endpoint"
	"go-kit-style-example/greeting/service"
)

func NewHandler(greet endpoint.Endpoint) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("POST /greetings", newServer(greet, decodeGreetRequest))

	return mux
}

type decodeFunc func(*http.Request) (any, error)

// newServer is the standard library counterpart of Go kit's httptransport.Server:
// decode the request, call the endpoint, encode the response.
func newServer(e endpoint.Endpoint, decode decodeFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		request, err := decode(r)
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}

		response, err := e(r.Context(), request)
		if err != nil {
			writeError(w, statusCode(err), err)
			return
		}

		writeSuccess(w, response)
	})
}

func decodeGreetRequest(r *http.Request) (any, error) {
	var req endpoint.GreetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return nil, fmt.Errorf("decode request body: %w", err)
	}

	return req, nil
}

// statusCode maps an error returned by an endpoint to an HTTP status code.
func statusCode(err error) int {
	if errors.Is(err, service.ErrEmptyName) {
		return http.StatusBadRequest
	}

	return http.StatusInternalServerError
}

type errorResponse struct {
	Error string `json:"error"`
}

func writeError(w http.ResponseWriter, status int, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	response := errorResponse{Error: err.Error()}
	_ = json.NewEncoder(w).Encode(response)
}

func writeSuccess(w http.ResponseWriter, response any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	_ = json.NewEncoder(w).Encode(response)
}
