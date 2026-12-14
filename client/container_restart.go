package client

import (
	"context"
	"net/url"

	"github.com/dbuettgen/podkit/api/types/container"
	"github.com/dbuettgen/podkit/internal/query"
)

// RestartContainer restarts an existing container.
func (c *Client) RestartContainer(
	ctx context.Context,
	id string,
	opts container.RestartOptions,
) error {
	q := url.Values{}

	query.SetOptionalUint64(q, "t", opts.Timeout)

	path := "/libpod/containers/" + escapePath(id) + "/restart"

	resp, err := c.post(ctx, path, q, nil)
	if err != nil {
		return err
	}

	return closeResponse(resp)
}
