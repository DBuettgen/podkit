package containers

import (
	"context"

	"github.com/dbuettgen/podkit/api/types/container"
	"github.com/dbuettgen/podkit/internal/apiclient"
)

// HealthCheck executes the configured health check of a container.
// A failed health check is returned as a result rather than an API error.
func (c *Client) HealthCheck(
	ctx context.Context,
	id string,
) (container.HealthCheckResult, error) {
	path := "/libpod/containers/" +
		apiclient.EscapePath(id) +
		"/healthcheck"

	resp, err := c.backend.Get(ctx, path, nil)
	if err != nil {
		return container.HealthCheckResult{}, err
	}

	var result container.HealthCheckResult

	if err := c.backend.DecodeResponse(resp, &result); err != nil {
		return container.HealthCheckResult{}, err
	}

	return result, nil
}
