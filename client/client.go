package client

import (
	"net/http"
	"net/url"
	"sync"
)

const (
	DefaultHost       = "unix:///run/podman/podman.sock"
	DefaultAPIVersion = "5.0.0"
)

// Client communicates with the native Podman API.
//
// A Client should be reused across multiple API calls.
type Client struct {
	host       string
	baseURL    *url.URL
	httpClient *http.Client

	versionMu sync.RWMutex
	version   string

	manualVersion bool
	negotiate     bool
	negotiated    bool
}

// New creates a new Podman API client.
func New(opts ...Option) (*Client, error) {
	c := &Client{
		host:    DefaultHost,
		version: DefaultAPIVersion,
	}

	for _, opt := range opts {
		if err := opt(c); err != nil {
			return nil, err
		}
	}

	if err := c.configureTransport(); err != nil {
		return nil, err
	}

	return c, nil
}

// Host returns the configured Podman endpoint.
func (c *Client) Host() string {
	return c.host
}

// ClientVersion returns the configured API version.
func (c *Client) ClientVersion() string {
	c.versionMu.RLock()
	defer c.versionMu.RUnlock()

	return c.version
}

// Close releases idle HTTP connections.
func (c *Client) Close() error {
	c.httpClient.CloseIdleConnections()
	return nil
}
