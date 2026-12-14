package client

import (
	"context"
	"fmt"
	"strings"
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

	version := strings.TrimPrefix(
		strings.TrimSpace(ping.LibpodAPIVersion),
		"v",
	)

	if version == "" {
		return fmt.Errorf("server did not advertise a Libpod API version")
	}

	c.version = version
	c.negotiated = true

	return nil
}
