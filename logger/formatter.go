package logger

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"time"
)

// Formatter formats a log entry into a byte slice.
type Formatter func(entry *LogEntry) ([]byte, error)

// FormatJSON formats the entry as JSON.
func FormatJSON(entry *LogEntry) ([]byte, error) {
	return json.Marshal(entry)
}

// FormatPretty formats the entry as a human-readable string.
func FormatPretty(entry *LogEntry) ([]byte, error) {
	// [TIMESTAMP] [LEVEL] MESSAGE {META} (FILE:LINE)
	ts := entry.Timestamp.Format(time.RFC3339)
	metaStr := ""
	if len(entry.Meta) > 0 {
		metaBytes, _ := json.Marshal(entry.Meta)
		metaStr = " " + string(metaBytes)
	}
	
	trace := fmt.Sprintf("(%s:%d)", entry.File, entry.Line)
	
	msg := fmt.Sprintf("[%s] [%s] %s%s %s\n", ts, entry.Level, entry.Message, metaStr, trace)
	return []byte(msg), nil
}

// FormatXML formats the entry as XML.
func FormatXML(entry *LogEntry) ([]byte, error) {
	return xml.Marshal(entry)
}

// GetFormatter returns the formatter function for the given format string.
func GetFormatter(format string) Formatter {
	switch format {
	case "json":
		return FormatJSON
	case "pretty":
		return FormatPretty
	case "xml":
		return FormatXML
	default:
		return FormatJSON
	}
}
