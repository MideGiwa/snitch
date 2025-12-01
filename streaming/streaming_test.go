package streaming

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/midegiwa/snitch/logger"
	"github.com/midegiwa/snitch/storage"
)

func TestServeTail(t *testing.T) {
	rb := storage.NewRingBuffer(10)
	rb.Add(&logger.LogEntry{Message: "1"})
	rb.Add(&logger.LogEntry{Message: "2"})

	handler := ServeTail(rb)
	req := httptest.NewRequest("GET", "/logs?lines=2", nil)
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rr.Code)
	}

	var logs []*logger.LogEntry
	json.Unmarshal(rr.Body.Bytes(), &logs)
	if len(logs) != 2 {
		t.Errorf("expected 2 logs, got %d", len(logs))
	}
}

func TestServeSSE(t *testing.T) {
	rb := storage.NewRingBuffer(10)
	handler := ServeSSE(rb)

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	req := httptest.NewRequest("GET", "/logs/live", nil).WithContext(ctx)
	rr := httptest.NewRecorder()

	// Start handler in goroutine because it blocks
	go handler.ServeHTTP(rr, req)

	// Give it time to connect
	time.Sleep(50 * time.Millisecond)

	// Add log
	rb.Add(&logger.LogEntry{Message: "live"})

	// Wait for timeout
	<-ctx.Done()

	body := rr.Body.String()
	if !strings.Contains(body, "data:") {
		t.Error("expected SSE data")
	}
	if !strings.Contains(body, "live") {
		t.Error("expected log message 'live'")
	}
}
