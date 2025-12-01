package transport

import (
	"bytes"
	"fmt"
	"net/http"
	"time"

	"github.com/midegiwa/snitch/logger"
)

// RemoteTransport sends logs to a remote URL.
type RemoteTransport struct {
	formatter logger.Formatter
	url       string
	authToken string
	client    *http.Client
}

// NewRemoteTransport creates a new RemoteTransport.
func NewRemoteTransport(formatter logger.Formatter, url, authToken string) *RemoteTransport {
	return &RemoteTransport{
		formatter: formatter,
		url:       url,
		authToken: authToken,
		client: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

// Write sends the log entry to the remote URL.
func (t *RemoteTransport) Write(entry *logger.LogEntry) error {
	data, err := t.formatter(entry)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("POST", t.url, bytes.NewBuffer(data))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	if t.authToken != "" {
		req.Header.Set("Authorization", "Bearer "+t.authToken)
	}

	resp, err := t.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("remote logging failed with status: %d", resp.StatusCode)
	}

	return nil
}
