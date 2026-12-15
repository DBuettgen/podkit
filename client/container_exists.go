package client

import (
	"context"
	"net/http"
)

// ContainerExists reports whether a container exists by name or ID.
func (c *Client) ContainerExists(
	ctx context.Context,
	id string,
) (bool, error) {
	path := "/libpod/containers/" +
		escapePath(id) +
		"/exists"

	resp, err := c.get(ctx, path, nil)
	if err != nil {
		return false, err
	}

	if resp.StatusCode == http.StatusNotFound {
		resp.Body.Close()
		return false, nil
	}

	if err := closeResponse(resp); err != nil {
		return false, err
	}

	return true, nil
}
