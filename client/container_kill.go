package client

import (
	"context"
	"net/url"

	"github.com/dbuettgen/podkit/api/types/container"
	"github.com/dbuettgen/podkit/internal/query"
)

// KillContainer sends a signal to a container.
func (c *Client) KillContainer(
	ctx context.Context,
	id string,
	opts container.KillOptions,
) error {
	q := url.Values{}

	query.SetString(q, "signal", opts.Signal)

	path := "/libpod/containers/" + escapePath(id) + "/kill"

	resp, err := c.post(ctx, path, q, nil)
	if err != nil {
		return err
	}

	return closeResponse(resp)
}
