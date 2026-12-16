package client

import (
	"github.com/dbuettgen/podkit/client/containers"
	"github.com/dbuettgen/podkit/client/images"
)

// Containers returns a container API client using the shared
// connection and configuration of the parent client.
func (c *Client) Containers() *containers.Client {
	return containers.New(c.resourceBackend())
}

// Images returns an image API client using the shared
// connection and configuration of the parent client.
func (c *Client) Images() *images.Client {
	return images.New(c.resourceBackend())
}
