package transport

import (
	"fmt"
	"os"

	"github.com/midegiwa/snitch/logger"
)

// ConsoleTransport writes logs to stdout.
type ConsoleTransport struct {
	formatter logger.Formatter
}

// NewConsoleTransport creates a new ConsoleTransport.
func NewConsoleTransport(formatter logger.Formatter) *ConsoleTransport {
	return &ConsoleTransport{
		formatter: formatter,
	}
}

// Write writes the log entry to stdout.
func (t *ConsoleTransport) Write(entry *logger.LogEntry) error {
	data, err := t.formatter(entry)
	if err != nil {
		return err
	}
	_, err = fmt.Fprint(os.Stdout, string(data))
	return err
}
