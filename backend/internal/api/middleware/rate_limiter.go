package middleware

import (
	"log/slog"
	"net/http"
)

// RateLimitConfig configures the rate limiter
type RateLimitConfig struct {
	Enabled           bool
	RequestsPerMinute int
}

// RateLimiter is a no-op stub.
// TODO: plug in a token-bucket implementation per org:
//   - Use go.uber.org/ratelimit for in-process limiting
//   - Use Redis with a sliding-window counter for distributed limiting
//   - Key by GetOrgID(ctx) or X-API-Key header
func RateLimiter(cfg RateLimitConfig, logger *slog.Logger) func(http.Handler) http.Handler {
	if !cfg.Enabled {
		logger.Info("rate limiting disabled")
		return func(next http.Handler) http.Handler { return next }
	}

	// TODO: return a real token-bucket middleware here
	logger.Warn("rate limiter configured but not yet implemented; requests will not be throttled")
	return func(next http.Handler) http.Handler { return next }
}
