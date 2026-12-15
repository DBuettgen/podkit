package client

import (
	"context"
	"net/url"

	"github.com/dbuettgen/podkit/api/types/container"
	"github.com/dbuettgen/podkit/internal/query"
)

// UpdateContainer updates the resource constraints and restart
// policy of an existing container.
func (c *Client) UpdateContainer(
	ctx context.Context,
	id string,
	opts container.UpdateOptions,
) error {
	q := url.Values{}

	query.SetString(
		q,
		"restartPolicy",
		opts.RestartPolicy,
	)

	query.SetOptionalUint64(
		q,
		"restartRetries",
		opts.RestartRetries,
	)

	resources := opts.Resources
	if resources == nil {
		resources = &container.ResourceLimits{}
	}

	path := "/libpod/containers/" +
		escapePath(id) +
		"/update"

	resp, err := c.post(
		ctx,
		path,
		q,
		resources,
	)
	if err != nil {
		return err
	}

	return closeResponse(resp)
}
