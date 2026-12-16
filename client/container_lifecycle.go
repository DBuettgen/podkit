package client

import (
	"context"
	"fmt"
	"net/url"

	"github.com/dbuettgen/podkit/api/types/container"
	"github.com/dbuettgen/podkit/internal/query"
)

// StartContainer starts an existing container.
func (c *Client) StartContainer(
	ctx context.Context,
	id string,
) error {
	path := "/libpod/containers/" + escapePath(id) + "/start"

	resp, err := c.post(ctx, path, nil, nil)
	if err != nil {
		return err
	}

	return closeResponse(resp)
}

// StopContainer stops a running container.
func (c *Client) StopContainer(
	ctx context.Context,
	id string,
	opts container.StopOptions,
) error {
	q := url.Values{}

	query.SetOptionalUint64(q, "t", opts.Timeout)

	path := "/libpod/containers/" + escapePath(id) + "/stop"

	resp, err := c.post(ctx, path, q, nil)
	if err != nil {
		return err
	}

	return closeResponse(resp)
}

// RestartContainer restarts an existing container.
func (c *Client) RestartContainer(
	ctx context.Context,
	id string,
	opts container.RestartOptions,
) error {
	q := url.Values{}

	query.SetOptionalUint64(q, "t", opts.Timeout)

	path := "/libpod/containers/" + escapePath(id) + "/restart"

	resp, err := c.post(ctx, path, q, nil)
	if err != nil {
		return err
	}

	return closeResponse(resp)
}

// KillContainer sends a signal to a container.
func (c *Client) KillContainer(
	ctx context.Context,
	id string,
	opts container.KillOptions,
) error {
	q := url.Values{}

	query.SetString(q, "signal", opts.Signal)

	path := "/libpod/containers/" + escapePath(id) + "/kill"

	resp, err := c.post(ctx, path, q, nil)
	if err != nil {
		return err
	}

	return closeResponse(resp)
}

// PauseContainer suspends the processes of a running container.
func (c *Client) PauseContainer(
	ctx context.Context,
	id string,
) error {
	path := "/libpod/containers/" + escapePath(id) + "/pause"

	resp, err := c.post(ctx, path, nil, nil)
	if err != nil {
		return err
	}

	return closeResponse(resp)
}

// UnpauseContainer resumes the processes of a paused container.
func (c *Client) UnpauseContainer(
	ctx context.Context,
	id string,
) error {
	path := "/libpod/containers/" + escapePath(id) + "/unpause"

	resp, err := c.post(ctx, path, nil, nil)
	if err != nil {
		return err
	}

	return closeResponse(resp)
}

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
