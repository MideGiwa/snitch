package storage

import (
	"sync"
	"time"

	"gopkg.in/natefinch/lumberjack.v2"
)

// FileStorage implements a rotating file writer with hybrid rotation (size + time).
type FileStorage struct {
	*lumberjack.Logger
	lastCheck time.Time
	timeBased bool
	mu        sync.Mutex
}

// NewFileStorage creates a new FileStorage.
func NewFileStorage(path string, maxSizeMB, maxBackups, maxAgeDays int, compress, timeBased bool) *FileStorage {
	return &FileStorage{
		Logger: &lumberjack.Logger{
			Filename:   path,
			MaxSize:    maxSizeMB,
			MaxBackups: maxBackups,
			MaxAge:     maxAgeDays,
			Compress:   compress,
		},
		lastCheck: time.Now(),
		timeBased: timeBased,
	}
}

// Write writes data to the file, checking for time-based rotation first.
func (fs *FileStorage) Write(p []byte) (n int, err error) {
	if fs.timeBased {
		fs.mu.Lock()
		now := time.Now()
		// Check if day has changed
		if now.Year() != fs.lastCheck.Year() || now.YearDay() != fs.lastCheck.YearDay() {
			// Rotate
			_ = fs.Logger.Rotate()
			fs.lastCheck = now
		}
		fs.mu.Unlock()
	}
	return fs.Logger.Write(p)
}
