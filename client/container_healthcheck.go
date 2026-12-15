package client

import (
	"context"

	"github.com/dbuettgen/podkit/api/types/container"
)

// ContainerHealthCheck executes the configured health check of a container.
// A failed health check is returned as a result rather than an API error.
func (c *Client) ContainerHealthCheck(
	ctx context.Context,
	id string,
) (container.HealthCheckResult, error) {
	path := "/libpod/containers/" +
		escapePath(id) +
		"/healthcheck"

	resp, err := c.get(ctx, path, nil)
	if err != nil {
		return container.HealthCheckResult{}, err
	}

	var result container.HealthCheckResult

	if err := decodeResponse(resp, &result); err != nil {
		return container.HealthCheckResult{}, err
	}

	return result, nil
}
