package client

import (
	"context"
	"io"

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
