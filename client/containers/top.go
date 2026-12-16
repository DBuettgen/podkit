package containers

import (
	"context"
	"net/url"
	"strings"

	"github.com/dbuettgen/podkit/api/types/container"
	"github.com/dbuettgen/podkit/internal/apiclient"
	"github.com/dbuettgen/podkit/internal/query"
)

// Top returns the processes running inside a container.
func (c *Client) Top(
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
		apiclient.EscapePath(id) +
		"/top"

	resp, err := c.backend.Get(ctx, path, q)
	if err != nil {
		return container.TopResponse{}, err
	}

	var result container.TopResponse

	if err := c.backend.DecodeResponse(resp, &result); err != nil {
		return container.TopResponse{}, err
	}

	return result, nil
}
