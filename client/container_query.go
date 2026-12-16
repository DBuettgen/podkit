package client

import (
	"context"

	"github.com/dbuettgen/podkit/api/types/container"
)

// ListContainers returns containers matching the specified options.
func (c *Client) ListContainers(
	ctx context.Context,
	opts container.ListOptions,
) ([]container.Summary, error) {
	return c.Containers().List(ctx, opts)
}

// InspectContainer returns detailed information about a container.
func (c *Client) InspectContainer(
	ctx context.Context,
	id string,
) (container.Inspect, error) {
	return c.Containers().Inspect(ctx, id)
}

// ContainerExists reports whether a container exists by name or ID.
func (c *Client) ContainerExists(
	ctx context.Context,
	id string,
) (bool, error) {
	return c.Containers().Exists(ctx, id)
}
