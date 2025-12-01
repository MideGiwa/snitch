package streaming

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/midegiwa/snitch/storage"
)

// ServeTail handles HTTP requests for recent logs.
func ServeTail(rb *storage.RingBuffer) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		linesStr := r.URL.Query().Get("lines")
		lines := 100
		if linesStr != "" {
			if n, err := strconv.Atoi(linesStr); err == nil && n > 0 {
				lines = n
			}
		}

		// Get snapshot
		logs := rb.Snapshot()

		// Filter last N
		if len(logs) > lines {
			logs = logs[len(logs)-lines:]
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(logs)
	}
}
