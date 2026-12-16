package client

import (
	"context"

	"github.com/dbuettgen/podkit/api/types/container"
)

// StartContainer starts an existing container.
func (c *Client) StartContainer(
	ctx context.Context,
	id string,
) error {
	return c.Containers().Start(ctx, id)
}

// StopContainer stops a running container.
func (c *Client) StopContainer(
	ctx context.Context,
	id string,
	opts container.StopOptions,
) error {
	return c.Containers().Stop(ctx, id, opts)
}

// RestartContainer restarts an existing container.
func (c *Client) RestartContainer(
	ctx context.Context,
	id string,
	opts container.RestartOptions,
) error {
	return c.Containers().Restart(ctx, id, opts)
}

// KillContainer sends a signal to a container.
func (c *Client) KillContainer(
	ctx context.Context,
	id string,
	opts container.KillOptions,
) error {
	return c.Containers().Kill(ctx, id, opts)
}

// PauseContainer suspends the processes of a running container.
func (c *Client) PauseContainer(
	ctx context.Context,
	id string,
) error {
	return c.Containers().Pause(ctx, id)
}

// UnpauseContainer resumes the processes of a paused container.
func (c *Client) UnpauseContainer(
	ctx context.Context,
	id string,
) error {
	return c.Containers().Unpause(ctx, id)
}

// WaitContainer blocks until a requested container condition is met.
// It returns the exit code or a server-defined status value.
func (c *Client) WaitContainer(
	ctx context.Context,
	id string,
	opts container.WaitOptions,
) (int32, error) {
	return c.Containers().Wait(ctx, id, opts)
}
