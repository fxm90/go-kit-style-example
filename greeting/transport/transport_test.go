package transport_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go-kit-style-example/greeting/endpoint"
	"go-kit-style-example/greeting/service"
	"go-kit-style-example/greeting/transport"
)

func TestGreet(t *testing.T) {
	handler := transport.NewHandler(endpoint.MakeGreetEndpoint(service.New()))

	tests := []struct {
		name       string
		body       string
		wantStatus int
		wantBody   string
	}{
		{
			name:       "greets by name",
			body:       `{"name":"Felix"}`,
			wantStatus: http.StatusOK,
			wantBody:   `{"greeting":"Hello, Felix!"}`,
		},
		{
			name:       "rejects malformed JSON",
			body:       `{`,
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"error":"decode request body: unexpected EOF"}`,
		},
		{
			name:       "rejects empty name",
			body:       `{"name":"  "}`,
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"error":"name is empty"}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/greetings", strings.NewReader(tt.body)))

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}

			if got := strings.TrimSpace(rec.Body.String()); got != tt.wantBody {
				t.Errorf("body = %s, want %s", got, tt.wantBody)
			}
		})
	}
}
