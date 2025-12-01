package storage

import (
	"sync"

	"github.com/midegiwa/snitch/logger"
)

// RingBuffer is a thread-safe circular buffer for log entries.
type RingBuffer struct {
	buffer    []*logger.LogEntry
	size      int
	head      int
	count     int
	listeners []chan *logger.LogEntry
	mu        sync.RWMutex
}

// NewRingBuffer creates a new RingBuffer with the given size.
func NewRingBuffer(size int) *RingBuffer {
	if size <= 0 {
		size = 1000
	}
	return &RingBuffer{
		buffer: make([]*logger.LogEntry, size),
		size:   size,
	}
}

// Add adds a new entry to the buffer, overwriting the oldest if full.
func (rb *RingBuffer) Add(entry *logger.LogEntry) {
	rb.mu.Lock()
	defer rb.mu.Unlock()

	rb.buffer[rb.head] = entry
	rb.head = (rb.head + 1) % rb.size
	if rb.count < rb.size {
		rb.count++
	}

	// Broadcast to listeners
	for _, ch := range rb.listeners {
		select {
		case ch <- entry:
		default:
			// Drop if channel is full
		}
	}
}

// Subscribe returns a channel that receives new log entries.
func (rb *RingBuffer) Subscribe() <-chan *logger.LogEntry {
	rb.mu.Lock()
	defer rb.mu.Unlock()
	ch := make(chan *logger.LogEntry, 100)
	rb.listeners = append(rb.listeners, ch)
	return ch
}

// Snapshot returns a copy of the current entries in chronological order.
func (rb *RingBuffer) Snapshot() []*logger.LogEntry {
	rb.mu.RLock()
	defer rb.mu.RUnlock()

	result := make([]*logger.LogEntry, rb.count)
	if rb.count < rb.size {
		// Buffer not full, simple copy
		copy(result, rb.buffer[:rb.count])
	} else {
		// Buffer full, read from head to end, then start to head
		// head points to the *next* write position, which is also the *oldest* entry when full
		copy(result, rb.buffer[rb.head:])
		copy(result[rb.size-rb.head:], rb.buffer[:rb.head])
	}
	return result
}
