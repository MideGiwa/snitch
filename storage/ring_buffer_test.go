package storage

import (
	"testing"
	"time"

	"github.com/midegiwa/snitch/logger"
)

func TestRingBuffer(t *testing.T) {
	rb := NewRingBuffer(3)

	e1 := &logger.LogEntry{Message: "1"}
	e2 := &logger.LogEntry{Message: "2"}
	e3 := &logger.LogEntry{Message: "3"}
	e4 := &logger.LogEntry{Message: "4"}

	rb.Add(e1)
	rb.Add(e2)
	rb.Add(e3)

	snap := rb.Snapshot()
	if len(snap) != 3 {
		t.Fatalf("expected 3 entries, got %d", len(snap))
	}
	if snap[0].Message != "1" || snap[2].Message != "3" {
		t.Error("snapshot order incorrect")
	}

	// Overwrite
	rb.Add(e4)
	snap = rb.Snapshot()
	if len(snap) != 3 {
		t.Fatalf("expected 3 entries after overwrite, got %d", len(snap))
	}
	if snap[0].Message != "2" || snap[2].Message != "4" {
		t.Error("snapshot order incorrect after overwrite")
	}
}

func TestRingBufferSubscribe(t *testing.T) {
	rb := NewRingBuffer(10)
	ch := rb.Subscribe()

	e1 := &logger.LogEntry{Message: "test"}
	rb.Add(e1)

	select {
	case received := <-ch:
		if received.Message != "test" {
			t.Error("received wrong message")
		}
	case <-time.After(1 * time.Second):
		t.Error("timeout waiting for message")
	}
}
