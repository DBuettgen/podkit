package client

import (
	"context"
	"net/url"
	"strings"

	"github.com/dbuettgen/podkit/api/types/container"
	"github.com/dbuettgen/podkit/internal/query"
)

// ContainerTop returns the processes running inside a container.
func (c *Client) ContainerTop(
	ctx context.Context,
	id string,
	opts container.TopOptions,
) (container.TopResponse, error) {
	q := url.Values{}

	query.SetBool(q, "stream", false)

	query.SetString(
		q,
		"ps_args",
		strings.Join(opts.Descriptors, ","),
	)

	path := "/libpod/containers/" +
		escapePath(id) +
		"/top"

	resp, err := c.get(ctx, path, q)
	if err != nil {
		return container.TopResponse{}, err
	}

	var result container.TopResponse

	if err := decodeResponse(resp, &result); err != nil {
		return container.TopResponse{}, err
	}

	return result, nil
}
