package containers

import (
	"context"
	"fmt"
	"net/url"

	"github.com/dbuettgen/podkit/api/types/container"
	"github.com/dbuettgen/podkit/internal/apiclient"
	"github.com/dbuettgen/podkit/internal/query"
)

// Start starts an existing container.
func (c *Client) Start(
	ctx context.Context,
	id string,
) error {
	path := "/libpod/containers/" + apiclient.EscapePath(id) + "/start"

	resp, err := c.backend.Post(ctx, path, nil, nil)
	if err != nil {
		return err
	}

	return c.backend.CloseResponse(resp)
}

// Stop stops a running container.
func (c *Client) Stop(
	ctx context.Context,
	id string,
	opts container.StopOptions,
) error {
	q := url.Values{}

	query.SetOptionalUint64(q, "t", opts.Timeout)

	path := "/libpod/containers/" + apiclient.EscapePath(id) + "/stop"

	resp, err := c.backend.Post(ctx, path, q, nil)
	if err != nil {
		return err
	}

	return c.backend.CloseResponse(resp)
}

// Restart restarts an existing container.
func (c *Client) Restart(
	ctx context.Context,
	id string,
	opts container.RestartOptions,
) error {
	q := url.Values{}

	query.SetOptionalUint64(q, "t", opts.Timeout)

	path := "/libpod/containers/" + apiclient.EscapePath(id) + "/restart"

	resp, err := c.backend.Post(ctx, path, q, nil)
	if err != nil {
		return err
	}

	return c.backend.CloseResponse(resp)
}

// Kill sends a signal to a container.
func (c *Client) Kill(
	ctx context.Context,
	id string,
	opts container.KillOptions,
) error {
	q := url.Values{}

	query.SetString(q, "signal", opts.Signal)

	path := "/libpod/containers/" + apiclient.EscapePath(id) + "/kill"

	resp, err := c.backend.Post(ctx, path, q, nil)
	if err != nil {
		return err
	}

	return c.backend.CloseResponse(resp)
}

// Pause suspends the processes of a running container.
func (c *Client) Pause(
	ctx context.Context,
	id string,
) error {
	path := "/libpod/containers/" + apiclient.EscapePath(id) + "/pause"

	resp, err := c.backend.Post(ctx, path, nil, nil)
	if err != nil {
		return err
	}

	return c.backend.CloseResponse(resp)
}

// Unpause resumes the processes of a paused container.
func (c *Client) Unpause(
	ctx context.Context,
	id string,
) error {
	path := "/libpod/containers/" + apiclient.EscapePath(id) + "/unpause"

	resp, err := c.backend.Post(ctx, path, nil, nil)
	if err != nil {
		return err
	}

	return c.backend.CloseResponse(resp)
}

// Wait blocks until a requested container condition is met.
// It returns the exit code or a server-defined status value.
func (c *Client) Wait(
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

	path := "/libpod/containers/" + apiclient.EscapePath(id) + "/wait"

	resp, err := c.backend.Post(ctx, path, q, nil)
	if err != nil {
		return -1, err
	}

	var exitCode int32

	if err := c.backend.DecodeResponse(resp, &exitCode); err != nil {
		return -1, err
	}

	return exitCode, nil
}
