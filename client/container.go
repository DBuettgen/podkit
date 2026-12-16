package client

import (
	"context"

	"github.com/dbuettgen/podkit/api/types/container"
)

// CreateContainer creates a container without starting it.
func (c *Client) CreateContainer(
	ctx context.Context,
	spec container.CreateSpec,
) (container.CreateResponse, error) {
	return c.Containers().Create(ctx, spec)
}

// RemoveContainer removes a container and returns the removal reports.
func (c *Client) RemoveContainer(
	ctx context.Context,
	id string,
	opts container.RemoveOptions,
) ([]container.RemoveReport, error) {
	return c.Containers().Remove(ctx, id, opts)
}

// RenameContainer changes the name of an existing container.
func (c *Client) RenameContainer(
	ctx context.Context,
	id string,
	name string,
) error {
	return c.Containers().Rename(ctx, id, name)
}

// UpdateContainer updates the resource constraints and restart
// policy of an existing container.
func (c *Client) UpdateContainer(
	ctx context.Context,
	id string,
	opts container.UpdateOptions,
) error {
	return c.Containers().Update(ctx, id, opts)
}
