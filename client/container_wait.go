package client

import (
	"context"
	"fmt"
	"net/url"

	"github.com/dbuettgen/podkit/api/types/container"
	"github.com/dbuettgen/podkit/internal/query"
)

// WaitContainer blocks until a requested container condition is met.
// It returns the exit code or a server-defined status value.
func (c *Client) WaitContainer(
	ctx context.Context,
	id string,
	opts container.WaitOptions,
) (int32, error) {
	if opts.Interval < 0 {
		return -1, fmt.Errorf("wait interval must not be negative")
	}

	q := url.Values{}

	for _, condition := range opts.Conditions {
		q.Add("condition", string(condition))
	}

	if opts.Interval > 0 {
		query.SetString(q, "interval", opts.Interval.String())
	}

	path := "/libpod/containers/" + escapePath(id) + "/wait"

	resp, err := c.post(ctx, path, q, nil)
	if err != nil {
		return -1, err
	}

	var exitCode int32

	if err := decodeResponse(resp, &exitCode); err != nil {
		return -1, err
	}

	return exitCode, nil
}
