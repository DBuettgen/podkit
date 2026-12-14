package client

import (
	"context"
	"fmt"

	"github.com/dbuettgen/podkit/api/version"
)

// NegotiateAPIVersion selects the native API version advertised
// by the server unless a fixed version has been configured.
func (c *Client) NegotiateAPIVersion(ctx context.Context) error {
	c.versionMu.Lock()
	defer c.versionMu.Unlock()

	if c.manualVersion || c.negotiated {
		return nil
	}

	ping, err := c.Ping(ctx)
	if err != nil {
		return fmt.Errorf("negotiate API version: %w", err)
	}

	if ping.LibpodAPIVersion == "" {
		return fmt.Errorf("server did not advertise a Libpod API version")
	}

	v, err := version.Parse(ping.LibpodAPIVersion)
	if err != nil {
		return fmt.Errorf("negotiate API version: %w", err)
	}

	c.version = v.String()
	c.negotiated = true

	return nil
}
