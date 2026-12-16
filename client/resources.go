package client

import "github.com/dbuettgen/podkit/client/containers"

// Containers returns a container API client using the shared
// connection and configuration of the parent client.
func (c *Client) Containers() *containers.Client {
	return containers.New(c.resourceBackend())
}
