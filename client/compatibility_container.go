package client

import (
	"context"
	"io"

	"github.com/dbuettgen/podkit/api/types/container"
	"github.com/dbuettgen/podkit/client/containers"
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

// ContainerDiff returns filesystem changes relative to the
// container's underlying image.
func (c *Client) ContainerDiff(
	ctx context.Context,
	id string,
) ([]container.Change, error) {
	return c.Containers().Diff(ctx, id)
}

// ContainerExport returns the container filesystem as a TAR stream.
// The caller must close the returned stream.
func (c *Client) ContainerExport(
	ctx context.Context,
	id string,
) (io.ReadCloser, error) {
	return c.Containers().Export(ctx, id)
}

// ContainerLogs returns the raw container log stream.
// The caller must close the returned stream.
func (c *Client) ContainerLogs(
	ctx context.Context,
	id string,
	opts container.LogsOptions,
) (io.ReadCloser, error) {
	return c.Containers().Logs(ctx, id, opts)
}

// ContainerTop returns the processes running inside a container.
func (c *Client) ContainerTop(
	ctx context.Context,
	id string,
	opts container.TopOptions,
) (container.TopResponse, error) {
	return c.Containers().Top(ctx, id, opts)
}

// ContainerHealthCheck executes the configured health check of a container.
// A failed health check is returned as a result rather than an API error.
func (c *Client) ContainerHealthCheck(
	ctx context.Context,
	id string,
) (container.HealthCheckResult, error) {
	return c.Containers().HealthCheck(ctx, id)
}

// StatsStream reads sequential container statistics reports.
// Next must not be called concurrently.
type StatsStream struct {
	stream *containers.StatsStream
}

// Next reads the next statistics report.
// It returns io.EOF when the stream is exhausted.
func (s *StatsStream) Next() (container.StatsReport, error) {
	return s.stream.Next()
}

// Close closes the underlying statistics stream.
func (s *StatsStream) Close() error {
	return s.stream.Close()
}

// ContainerStats opens a stream of native container statistics.
// The caller must close the returned stream.
func (c *Client) ContainerStats(
	ctx context.Context,
	opts container.StatsOptions,
) (*StatsStream, error) {
	stream, err := c.Containers().Stats(ctx, opts)
	if err != nil {
		return nil, err
	}

	return &StatsStream{
		stream: stream,
	}, nil
}
