package service

import (
	"context"
	"log/slog"
	"time"
)

// Middleware decorates a Service.
// It sees typed domain arguments, but must be written per interface.
type Middleware func(Service) Service

func LoggingMiddleware(logger *slog.Logger) Middleware {
	return func(next Service) Service {
		return loggingMiddleware{
			logger: logger.With("layer", "service"),
			next:   next,
		}
	}
}

type loggingMiddleware struct {
	logger *slog.Logger
	next   Service
}

func (m loggingMiddleware) Greet(ctx context.Context, name string) (string, error) {
	start := time.Now()
	greeting, err := m.next.Greet(ctx, name)
	end := time.Now()

	level := slog.LevelInfo
	if err != nil {
		level = slog.LevelWarn
	}

	m.logger.LogAttrs(ctx, level, "called",
		slog.String("operation", "greet"),
		slog.String("name", name),
		slog.String("greeting", greeting),
		slog.Any("err", err),
		slog.Duration("duration", end.Sub(start)),
	)

	return greeting, err
}
