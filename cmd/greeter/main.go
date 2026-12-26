package main

import (
	"log/slog"
	"net/http"
	"os"

	"go-kit-style-example/greeting/endpoint"
	"go-kit-style-example/greeting/service"
	"go-kit-style-example/greeting/transport"
)

func main() {
	logger := slog.New(
		slog.NewTextHandler(os.Stdout, nil),
	)

	// Each layer is built on the one below and wrapped in its own middleware.
	svc := service.LoggingMiddleware(logger)(service.New())
	greet := endpoint.LoggingMiddleware(logger)(endpoint.MakeGreetEndpoint(svc))
	handler := transport.LoggingMiddleware(logger)(transport.NewHandler(greet))

	const addr = ":8080"
	logger.Info("starting server", "addr", addr)

	if err := http.ListenAndServe(addr, handler); err != nil {
		logger.Error("server stopped", "err", err)
		os.Exit(1)
	}
}
