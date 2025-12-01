package streaming

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/midegiwa/snitch/storage"
)

// ServeSSE handles Server-Sent Events for live log streaming.
func ServeSSE(rb *storage.RingBuffer) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Set headers
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")
		w.Header().Set("Access-Control-Allow-Origin", "*") // CORS handled by middleware usually, but SSE strictness sometimes needs this

		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "Streaming not supported", http.StatusInternalServerError)
			return
		}

		// Subscribe to new logs
		ch := rb.Subscribe()

		// Send initial comment to establish connection
		fmt.Fprintf(w, ": connected\n\n")
		flusher.Flush()

		// Loop
		for {
			select {
			case <-r.Context().Done():
				return
			case entry := <-ch:
				data, err := json.Marshal(entry)
				if err != nil {
					continue
				}
				fmt.Fprintf(w, "data: %s\n\n", data)
				flusher.Flush()
			}
		}
	}
}
