package streaming

import (
	"net/http"

	"github.com/midegiwa/snitch/config"
	"github.com/midegiwa/snitch/security"
	"github.com/midegiwa/snitch/storage"
)

// NewHandler creates a new http.Handler that routes streaming requests.
func NewHandler(cfg config.StreamingConfig, rb *storage.RingBuffer, auth *security.AllowlistMiddleware) http.Handler {
	mux := http.NewServeMux()

	wrap := func(h http.Handler) http.Handler {
		return auth.Handler(h)
	}

	// SSE
	if cfg.Mode == "sse" {
		mux.Handle(cfg.Endpoint, wrap(ServeSSE(rb)))
	}

	// Tail
	// If endpoint is /logs/live, tail might be /logs?lines=...
	// Let's expose tail at /logs/tail or just /logs if endpoint is different.
	// The user example: /logs?lines=200
	// We'll mount tail at /logs
	mux.Handle("/logs", wrap(ServeTail(rb)))

	// UI
	mux.Handle("/logs/ui", wrap(ServeUI(cfg.Endpoint)))

	return mux
}
