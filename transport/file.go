package transport

import (
	"github.com/midegiwa/snitch/logger"
	"github.com/midegiwa/snitch/storage"
)

// FileTransport writes logs to a rotating file.
type FileTransport struct {
	formatter logger.Formatter
	storage   *storage.FileStorage
}

// NewFileTransport creates a new FileTransport.
func NewFileTransport(formatter logger.Formatter, storage *storage.FileStorage) *FileTransport {
	return &FileTransport{
		formatter: formatter,
		storage:   storage,
	}
}

// Write writes the log entry to the file storage.
func (t *FileTransport) Write(entry *logger.LogEntry) error {
	data, err := t.formatter(entry)
	if err != nil {
		return err
	}
	_, err = t.storage.Write(data)
	return err
}
