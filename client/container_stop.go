package client

import (
	"context"
	"net/url"

	"github.com/dbuettgen/podkit/api/types/container"
	"github.com/dbuettgen/podkit/internal/query"
)

// StopContainer stops a running container.
func (c *Client) StopContainer(
	ctx context.Context,
	id string,
	opts container.StopOptions,
) error {
	q := url.Values{}

	query.SetOptionalUint64(q, "t", opts.Timeout)

	path := "/libpod/containers/" + escapePath(id) + "/stop"

	resp, err := c.post(ctx, path, q, nil)
	if err != nil {
		return err
	}

	return closeResponse(resp)
}
