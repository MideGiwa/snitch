package logger

import (
	"encoding/json"
	"testing"

	"github.com/midegiwa/snitch/config"
)

type mockTransport struct {
	entries []*LogEntry
}

func (t *mockTransport) Write(entry *LogEntry) error {
	t.entries = append(t.entries, entry)
	return nil
}

func TestLogger(t *testing.T) {
	cfg := config.DefaultConfig()
	mock := &mockTransport{}
	l := NewLogger(cfg, []Transport{mock})

	l.Info("test info", map[string]interface{}{"foo": "bar"})

	if len(mock.entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(mock.entries))
	}

	e := mock.entries[0]
	if e.Level != "info" {
		t.Errorf("expected level info, got %s", e.Level)
	}
	if e.Message != "test info" {
		t.Errorf("expected message 'test info', got '%s'", e.Message)
	}
	if e.Meta["foo"] != "bar" {
		t.Errorf("expected meta foo=bar, got %v", e.Meta["foo"])
	}
	if e.File == "" || e.Line == 0 {
		t.Error("expected trace info to be present")
	}
}

func TestLogLevels(t *testing.T) {
	mock := &mockTransport{}
	l := NewLogger(config.DefaultConfig(), []Transport{mock})

	l.Debug("debug", nil)
	l.Warn("warn", nil)
	l.Error("error", nil)

	if len(mock.entries) != 3 {
		t.Fatalf("expected 3 entries, got %d", len(mock.entries))
	}

	if mock.entries[0].Level != "debug" {
		t.Errorf("expected debug, got %s", mock.entries[0].Level)
	}
	if mock.entries[2].Level != "error" {
		t.Errorf("expected error, got %s", mock.entries[2].Level)
	}
	if mock.entries[2].Stack == "" {
		t.Error("expected stack trace for error level")
	}
}

func TestFormatters(t *testing.T) {
	entry := &LogEntry{
		Level:   "info",
		Message: "test",
		File:    "test.go",
		Line:    10,
	}

	// JSON
	data, _ := FormatJSON(entry)
	var m map[string]interface{}
	json.Unmarshal(data, &m)
	if m["message"] != "test" {
		t.Errorf("json format failed")
	}

	// Pretty
	data, _ = FormatPretty(entry)
	s := string(data)
	if len(s) == 0 {
		t.Error("pretty format failed")
	}

	// XML
	data, _ = FormatXML(entry)
	if len(data) == 0 {
		t.Error("xml format failed")
	}
}
