package config

import (
	"os"
	"strings"
)

// LoggerConfig holds the configuration for the Snitch logger.
type LoggerConfig struct {
	Level       string
	ServiceName string
	Format      string // "json", "pretty", "xml"
	Debug       bool
	Transports  TransportsConfig
	Storage     StorageConfig
	Streaming   StreamingConfig
	Allowlist   AllowlistConfig
}

type TransportsConfig struct {
	Console bool
	File    FileTransportConfig
	Remote  RemoteTransportConfig
}

type FileTransportConfig struct {
	Enabled bool
	Path    string
	Rotate  RotateConfig
}

type RotateConfig struct {
	MaxSizeMB  int
	MaxAgeDays int
	MaxBackups int
	Compress   bool
	TimeBased  bool // daily rotation flag
}

type RemoteTransportConfig struct {
	Enabled   bool
	URL       string
	AuthToken string
}

type StorageConfig struct {
	RingBufferSize int // default 1000
}

type StreamingConfig struct {
	Enabled  bool
	Endpoint string // "/logs/live"
	Mode     string // "sse", "ws", "http"
}

type AllowlistConfig struct {
	IPs     []string
	Origins []string
	APIKey  string
}

// LoadFromEnv overrides configuration with environment variables.
// This is a helper to allow easy env-based config.
func (c *LoggerConfig) LoadFromEnv() {
	if val := os.Getenv("LOG_LEVEL"); val != "" {
		c.Level = val
	}
	if val := os.Getenv("LOG_SERVICE_NAME"); val != "" {
		c.ServiceName = val
	}
	if val := os.Getenv("LOG_FORMAT"); val != "" {
		c.Format = val
	}
	if val := os.Getenv("LOG_DEBUG"); val != "" {
		c.Debug = (val == "true" || val == "1")
	}

	// Allowlist
	if val := os.Getenv("LOG_ALLOW_IPS"); val != "" {
		c.Allowlist.IPs = strings.Split(val, ",")
	}
	if val := os.Getenv("LOG_ALLOW_ORIGINS"); val != "" {
		c.Allowlist.Origins = strings.Split(val, ",")
	}
	if val := os.Getenv("LOG_ALLOW_API_KEY"); val != "" {
		c.Allowlist.APIKey = val
	}

	// Streaming
	if val := os.Getenv("LOG_STREAM_ENABLED"); val != "" {
		c.Streaming.Enabled = (val == "true" || val == "1")
	}
	if val := os.Getenv("LOG_STREAM_MODE"); val != "" {
		c.Streaming.Mode = val
	}
}

// DefaultConfig returns a safe default configuration.
func DefaultConfig() LoggerConfig {
	return LoggerConfig{
		Level:       "info",
		ServiceName: "snitch-service",
		Format:      "json",
		Transports: TransportsConfig{
			Console: true,
			File: FileTransportConfig{
				Rotate: RotateConfig{
					MaxSizeMB:  10,
					MaxAgeDays: 28,
					MaxBackups: 7,
					Compress:   true,
				},
			},
		},
		Storage: StorageConfig{
			RingBufferSize: 1000,
		},
		Streaming: StreamingConfig{
			Endpoint: "/logs/live",
			Mode:     "sse",
		},
	}
}
