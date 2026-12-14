package client

import (
	"context"

	"github.com/dbuettgen/podkit/api/types/container"
)

// InspectContainer returns detailed information about a container.
func (c *Client) InspectContainer(
	ctx context.Context,
	id string,
) (container.Inspect, error) {
	var result container.Inspect

	path := "/libpod/containers/" + escapePath(id) + "/json"

	resp, err := c.get(ctx, path, nil)
	if err != nil {
		return result, err
	}

	if err := decodeResponse(resp, &result); err != nil {
		return container.Inspect{}, err
	}

	return result, nil
}
