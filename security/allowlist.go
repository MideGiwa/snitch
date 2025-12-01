package security

import (
	"fmt"
	"net"
	"net/http"
	"strings"

	"github.com/midegiwa/snitch/config"
)

// AllowlistMiddleware enforces IP, Origin, and API Key restrictions.
type AllowlistMiddleware struct {
	cfg config.AllowlistConfig
}

// NewAllowlistMiddleware creates a new middleware.
func NewAllowlistMiddleware(cfg config.AllowlistConfig) *AllowlistMiddleware {
	return &AllowlistMiddleware{cfg: cfg}
}

// Handler wraps an http.Handler with allowlist checks.
func (m *AllowlistMiddleware) Handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 1. Check API Key (if configured)
		if m.cfg.APIKey != "" {
			key := r.Header.Get("X-API-Key")
			if key == "" {
				key = r.URL.Query().Get("key")
			}
			if key != m.cfg.APIKey {
				http.Error(w, "Forbidden: Invalid API Key", http.StatusForbidden)
				return
			}
		}

		// 2. Check IP (if configured)
		if len(m.cfg.IPs) > 0 {
			ip, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				// Fallback if no port
				ip = r.RemoteAddr
			}
			// Handle X-Forwarded-For if behind proxy (optional, but good for real usage)
			if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
				ip = strings.Split(forwarded, ",")[0]
			}

			allowed := false
			for _, allowedIP := range m.cfg.IPs {
				if ip == strings.TrimSpace(allowedIP) {
					allowed = true
					break
				}
			}
			if !allowed {
				http.Error(w, fmt.Sprintf("Forbidden: IP %s not allowed", ip), http.StatusForbidden)
				return
			}
		}

		// 3. Check Origin (if configured)
		if len(m.cfg.Origins) > 0 {
			origin := r.Header.Get("Origin")
			if origin == "" {
				// Some clients don't send Origin for GET, maybe check Referer or just allow if empty?
				// Strict mode: block if empty and origins are restricted.
				// But curl/browsers direct access might have empty origin.
				// Let's assume strict for now if origins are explicitly listed.
			}

			allowed := false
			for _, allowedOrigin := range m.cfg.Origins {
				if origin == strings.TrimSpace(allowedOrigin) {
					allowed = true
					break
				}
			}
			if !allowed {
				http.Error(w, fmt.Sprintf("Forbidden: Origin %s not allowed", origin), http.StatusForbidden)
				return
			}
		}

		next.ServeHTTP(w, r)
	})
}
