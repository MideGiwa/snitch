# Snitch Logger

Snitch is a powerful, production-ready Golang logging package designed for modern applications. It features a core logger with configurable transports, a robust log storage backend, an optional live-streaming layer (SSE/WebSocket), and built-in security.

## Features

- **Core Logger**: Supports console, rotating file, and remote transports.
- **Log Levels**: Info, Debug, Warn, Error, Fatal, and custom levels.
- **Trace Metadata**: Automatically captures file, line, function, and optional stack traces.
- **Flexible Formats**: JSON (default), Pretty-print, and XML.
- **Storage Backends**:
  - **File Storage**: Hybrid rotation based on size and time (daily).
  - **Ring Buffer**: In-memory buffer for high-speed live streaming.
- **Live Streaming**:
  - **SSE**: Server-Sent Events for real-time log viewing (default).
  - **WebSocket**: Optional WebSocket support.
  - **HTTP Tail**: Fetch recent logs via simple HTTP requests.
- **Security**:
  - **Allowlist**: Restrict access by IP, Origin, and API Key.
  - **CORS Integration**: Respects system-level CORS settings.

## Installation

```bash
go get github.com/midegiwa/snitch
```

## Usage

### Basic Initialization

```go
package main

import (
    "github.com/midegiwa/snitch"
    "github.com/midegiwa/snitch/config"
)

func main() {
    cfg := config.LoggerConfig{
        Level: "info",
        ServiceName: "payment-svc",
        Transports: config.TransportsConfig{
            Console: true,
        },
    }

    log, err := snitch.InitLogger(cfg)
    if err != nil {
        panic(err)
    }

    log.Info("Application started", map[string]interface{}{"env": "production"})
}
```

### Configuration

Snitch is highly configurable. You can set up file rotation, streaming, and security via the `LoggerConfig` struct.

```go
cfg := config.LoggerConfig{
    // ...
    Streaming: config.StreamingConfig{
        Enabled: true,
        Endpoint: "/logs/live",
        Mode: "sse",
    },
    Allowlist: config.AllowlistConfig{
        IPs: []string{"127.0.0.1"},
        APIKey: "secret-key",
    },
}
```

## Contributing

We welcome contributions! Please see [CONTRIBUTING.md](CONTRIBUTING.md) for details.

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
