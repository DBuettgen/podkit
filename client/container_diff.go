package client

import (
	"context"

	"github.com/dbuettgen/podkit/api/types/container"
)

// ContainerDiff returns filesystem changes relative to the
// container's underlying image.
func (c *Client) ContainerDiff(
	ctx context.Context,
	id string,
) ([]container.Change, error) {
	path := "/libpod/containers/" +
		escapePath(id) +
		"/changes"

	resp, err := c.get(ctx, path, nil)
	if err != nil {
		return nil, err
	}

	var changes []container.Change

	if err := decodeResponse(resp, &changes); err != nil {
		return nil, err
	}

	return changes, nil
}
