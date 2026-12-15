package client

import (
	"context"
	"io"
)

// ContainerExport returns the container filesystem as a TAR stream.
// The caller must close the returned stream.
func (c *Client) ContainerExport(
	ctx context.Context,
	id string,
) (io.ReadCloser, error) {
	path := "/libpod/containers/" +
		escapePath(id) +
		"/export"

	resp, err := c.get(ctx, path, nil)
	if err != nil {
		return nil, err
	}

	if err := checkResponse(resp); err != nil {
		return nil, err
	}

	return resp.Body, nil
}
