package containers

import (
	"context"
	"io"

	"github.com/dbuettgen/podkit/api/types/container"
	"github.com/dbuettgen/podkit/internal/apiclient"
)

// Diff returns filesystem changes relative to the
// container's underlying image.
func (c *Client) Diff(
	ctx context.Context,
	id string,
) ([]container.Change, error) {
	path := "/libpod/containers/" +
		apiclient.EscapePath(id) +
		"/changes"

	resp, err := c.backend.Get(ctx, path, nil)
	if err != nil {
		return nil, err
	}

	var changes []container.Change

	if err := c.backend.DecodeResponse(resp, &changes); err != nil {
		return nil, err
	}

	return changes, nil
}

// Export returns the container filesystem as a TAR stream.
// The caller must close the returned stream.
func (c *Client) Export(
	ctx context.Context,
	id string,
) (io.ReadCloser, error) {
	path := "/libpod/containers/" +
		apiclient.EscapePath(id) +
		"/export"

	resp, err := c.backend.Get(ctx, path, nil)
	if err != nil {
		return nil, err
	}

	if err := c.backend.CheckResponse(resp); err != nil {
		return nil, err
	}

	return resp.Body, nil
}
