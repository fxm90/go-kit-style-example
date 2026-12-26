package endpoint

import (
	"context"
	"log/slog"
	"time"
)

// Middleware wraps an Endpoint.
// Thanks to the generic signature, one middleware fits every operation.
type Middleware func(Endpoint) Endpoint

func LoggingMiddleware(logger *slog.Logger) Middleware {
	logger = logger.With("layer", "endpoint")

	return func(next Endpoint) Endpoint {
		return func(ctx context.Context, request any) (any, error) {
			start := time.Now()
			response, err := next(ctx, request)
			end := time.Now()

			level := slog.LevelInfo
			if err != nil {
				level = slog.LevelWarn
			}

			logger.LogAttrs(ctx, level, "called",
				slog.Any("request", request),
				slog.Any("response", response),
				slog.Any("err", err),
				slog.Duration("duration", end.Sub(start)),
			)

			return response, err
		}
	}
}
