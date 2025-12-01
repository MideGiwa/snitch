package security

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/midegiwa/snitch/config"
)

func TestAllowlistMiddleware(t *testing.T) {
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	tests := []struct {
		name           string
		cfg            config.AllowlistConfig
		requestHeaders map[string]string
		remoteAddr     string
		expectStatus   int
	}{
		{
			name:         "No restrictions",
			cfg:          config.AllowlistConfig{},
			expectStatus: http.StatusOK,
		},
		{
			name: "IP Allowed",
			cfg: config.AllowlistConfig{
				IPs: []string{"127.0.0.1"},
			},
			remoteAddr:   "127.0.0.1:1234",
			expectStatus: http.StatusOK,
		},
		{
			name: "IP Denied",
			cfg: config.AllowlistConfig{
				IPs: []string{"127.0.0.1"},
			},
			remoteAddr:   "10.0.0.1:1234",
			expectStatus: http.StatusForbidden,
		},
		{
			name: "API Key Allowed",
			cfg: config.AllowlistConfig{
				APIKey: "secret",
			},
			requestHeaders: map[string]string{"X-API-Key": "secret"},
			expectStatus:   http.StatusOK,
		},
		{
			name: "API Key Denied",
			cfg: config.AllowlistConfig{
				APIKey: "secret",
			},
			requestHeaders: map[string]string{"X-API-Key": "wrong"},
			expectStatus:   http.StatusForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mw := NewAllowlistMiddleware(tt.cfg)
			handler := mw.Handler(nextHandler)

			req := httptest.NewRequest("GET", "/", nil)
			if tt.remoteAddr != "" {
				req.RemoteAddr = tt.remoteAddr
			}
			for k, v := range tt.requestHeaders {
				req.Header.Set(k, v)
			}

			rr := httptest.NewRecorder()
			handler.ServeHTTP(rr, req)

			if rr.Code != tt.expectStatus {
				t.Errorf("expected status %d, got %d", tt.expectStatus, rr.Code)
			}
		})
	}
}
