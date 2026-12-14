package client

import (
	"context"
	"net/http"

	"github.com/dbuettgen/podkit/api/types/system"
)

// Ping checks whether the Podman API is reachable.
func (c *Client) Ping(ctx context.Context) (system.Ping, error) {
	resp, err := c.doRequest(
		ctx,
		http.MethodGet,
		"/_ping",
		nil,
		nil,
		nil,
		false,
	)
	if err != nil {
		return system.Ping{}, err
	}

	ping := system.Ping{
		APIVersion:       resp.Header.Get("API-Version"),
		LibpodAPIVersion: resp.Header.Get("Libpod-API-Version"),
		OSType:           resp.Header.Get("OSType"),
	}

	if err := closeResponse(resp); err != nil {
		return system.Ping{}, err
	}

	return ping, nil
}
