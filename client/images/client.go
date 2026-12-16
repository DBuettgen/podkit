package images

import "github.com/dbuettgen/podkit/internal/apiclient"

// Client provides access to the native Libpod image API.
type Client struct {
	backend apiclient.Backend
}

// New creates an image client backed by shared HTTP infrastructure.
func New(backend apiclient.Backend) *Client {
	return &Client{
		backend: backend,
	}
}
