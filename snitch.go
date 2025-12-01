package snitch

import (
	"net/http"

	"github.com/midegiwa/snitch/config"
	"github.com/midegiwa/snitch/logger"
	"github.com/midegiwa/snitch/security"
	"github.com/midegiwa/snitch/storage"
	"github.com/midegiwa/snitch/streaming"
	"github.com/midegiwa/snitch/transport"
)

// SnitchLogger wraps the core logger and exposes additional functionality like streaming.
type SnitchLogger struct {
	*logger.Logger
	StreamingHandler http.Handler
}

// InitLogger initializes the logger with the given configuration.
func InitLogger(cfg config.LoggerConfig) (*SnitchLogger, error) {
	// 1. Load env overrides
	cfg.LoadFromEnv()

	// 2. Setup Transports & Storage
	var transports []logger.Transport
	var rb *storage.RingBuffer

	// Console
	if cfg.Transports.Console {
		transports = append(transports, transport.NewConsoleTransport(logger.GetFormatter(cfg.Format)))
	}

	// File
	if cfg.Transports.File.Enabled {
		fs := storage.NewFileStorage(
			cfg.Transports.File.Path,
			cfg.Transports.File.Rotate.MaxSizeMB,
			cfg.Transports.File.Rotate.MaxBackups,
			cfg.Transports.File.Rotate.MaxAgeDays,
			cfg.Transports.File.Rotate.Compress,
			cfg.Transports.File.Rotate.TimeBased,
		)
		transports = append(transports, transport.NewFileTransport(logger.GetFormatter(cfg.Format), fs))
	}

	// Remote
	if cfg.Transports.Remote.Enabled {
		transports = append(transports, transport.NewRemoteTransport(
			logger.GetFormatter(cfg.Format),
			cfg.Transports.Remote.URL,
			cfg.Transports.Remote.AuthToken,
		))
	}

	// Ring Buffer (if streaming enabled or explicitly sized)
	if cfg.Streaming.Enabled || cfg.Storage.RingBufferSize > 0 {
		rb = storage.NewRingBuffer(cfg.Storage.RingBufferSize)
		// We need a transport to write to the ring buffer!
		// But RingBuffer stores *LogEntry, not bytes.
		// So we need a RingBufferTransport.
		// Wait, I didn't create RingBufferTransport.
		// I'll create an inline one here or add it to transport package.
		// Inline is easier for now.
		transports = append(transports, &ringBufferTransport{rb: rb})
	}

	// 3. Create Logger
	coreLogger := logger.NewLogger(cfg, transports)

	// 4. Setup Streaming
	var handler http.Handler
	if cfg.Streaming.Enabled && rb != nil {
		auth := security.NewAllowlistMiddleware(cfg.Allowlist)
		handler = streaming.NewHandler(cfg.Streaming, rb, auth)
	}

	return &SnitchLogger{
		Logger:           coreLogger,
		StreamingHandler: handler,
	}, nil
}

// ringBufferTransport adapts RingBuffer to logger.Transport interface.
type ringBufferTransport struct {
	rb *storage.RingBuffer
}

func (t *ringBufferTransport) Write(entry *logger.LogEntry) error {
	t.rb.Add(entry)
	return nil
}
