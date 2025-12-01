package logger

import (
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/midegiwa/snitch/config"
)

// LogEntry represents a single log message.
type LogEntry struct {
	Timestamp   time.Time              `json:"timestamp" xml:"timestamp"`
	Level       string                 `json:"level" xml:"level"`
	Message     string                 `json:"message" xml:"message"`
	ServiceName string                 `json:"service_name" xml:"service_name"`
	File        string                 `json:"file" xml:"file"`
	Line        int                    `json:"line" xml:"line"`
	Function    string                 `json:"function" xml:"function"`
	Stack       string                 `json:"stack,omitempty" xml:"stack,omitempty"`
	Meta        map[string]interface{} `json:"meta,omitempty" xml:"meta,omitempty"`
}

// Transport defines the interface for log destinations.
type Transport interface {
	Write(entry *LogEntry) error
}

// Logger is the main logger struct.
type Logger struct {
	cfg        config.LoggerConfig
	transports []Transport
	mu         sync.RWMutex
	formatter  Formatter
}

// NewLogger creates a new Logger instance.
func NewLogger(cfg config.LoggerConfig, transports []Transport) *Logger {
	return &Logger{
		cfg:        cfg,
		transports: transports,
		formatter:  GetFormatter(cfg.Format),
	}
}

// Log logs a message with the given level and metadata.
func (l *Logger) Log(level string, msg string, meta map[string]interface{}) {
	// 1. Capture trace (skip 2 frames: Log -> captureTrace)
	trace := captureTrace(3)

	// 2. Create entry
	entry := &LogEntry{
		Timestamp:   time.Now(),
		Level:       level,
		Message:     msg,
		ServiceName: l.cfg.ServiceName,
		File:        trace.File,
		Line:        trace.Line,
		Function:    trace.Function,
		Meta:        meta,
	}

	// 3. Add stack trace for errors/fatal
	if level == "error" || level == "fatal" {
		entry.Stack = captureStack()
	}

	// 4. Dispatch to transports
	l.dispatch(entry)

	// 5. Handle fatal
	if level == "fatal" {
		os.Exit(1)
	}
}

func (l *Logger) dispatch(entry *LogEntry) {
	l.mu.RLock()
	defer l.mu.RUnlock()

	for _, t := range l.transports {
		// Errors in transport writing should not crash the app,
		// but we might want to log them to stderr if it's not the console transport.
		if err := t.Write(entry); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to write to transport: %v\n", err)
		}
	}
}

// Convenience methods

func (l *Logger) Info(msg string, meta map[string]interface{}) {
	l.Log("info", msg, meta)
}

func (l *Logger) Debug(msg string, meta map[string]interface{}) {
	l.Log("debug", msg, meta)
}

func (l *Logger) Warn(msg string, meta map[string]interface{}) {
	l.Log("warn", msg, meta)
}

func (l *Logger) Error(msg string, meta map[string]interface{}) {
	l.Log("error", msg, meta)
}

func (l *Logger) Fatal(msg string, meta map[string]interface{}) {
	l.Log("fatal", msg, meta)
}
