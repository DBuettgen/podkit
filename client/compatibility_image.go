package client

import (
	"context"
	"io"

	"github.com/dbuettgen/podkit/api/types/image"
	"github.com/dbuettgen/podkit/client/images"
)

// ListImages returns locally available images matching the given options.
func (c *Client) ListImages(
	ctx context.Context,
	opts image.ListOptions,
) ([]image.Summary, error) {
	return c.Images().List(ctx, opts)
}

// InspectImage returns detailed metadata for a locally available image.
// The image can be identified by name, ID, or digest reference.
func (c *Client) InspectImage(
	ctx context.Context,
	name string,
) (image.Inspect, error) {
	return c.Images().Inspect(ctx, name)
}

// ImageExists reports whether an image is available in local storage.
// The image can be identified by name, ID, or digest reference.
// A missing image is not considered an error.
func (c *Client) ImageExists(
	ctx context.Context,
	name string,
) (bool, error) {
	return c.Images().Exists(ctx, name)
}

// RemoveImage removes an image by name or ID using the native Libpod API.
// Forced removal may also remove containers associated with the image.
// The returned report may not include every image removed by the server.
func (c *Client) RemoveImage(
	ctx context.Context,
	name string,
	opts image.RemoveOptions,
) (image.RemoveReport, error) {
	return c.Images().Remove(ctx, name, opts)
}

// ErrIncompleteBuild indicates that a build stream ended without a final image ID.
var ErrIncompleteBuild = images.ErrIncompleteBuild

// BuildError represents an error reported during an image build.
type BuildError struct {
	Message string
}

// Error returns the build error message.
func (e *BuildError) Error() string {
	return "image build: " + e.Message
}

// BuildStream reads reports from an image build.
// A BuildStream is not safe for concurrent use.
type BuildStream struct {
	stream   *images.BuildStream
	terminal error
}

// Next reads the next build report.
// It returns io.EOF after the build stream completes successfully.
func (s *BuildStream) Next() (image.BuildReport, error) {
	if s.terminal != nil {
		return image.BuildReport{}, s.terminal
	}

	report, err := s.stream.Next()

	if failure, ok := err.(*images.BuildError); ok {
		err = &BuildError{
			Message: failure.Message,
		}
	} else if err == images.ErrIncompleteBuild {
		err = ErrIncompleteBuild
	}

	if err != nil {
		s.terminal = err
	}

	return report, err
}

// ImageID returns the resulting image ID after successful stream completion.
// It returns an empty string until Next returns io.EOF.
func (s *BuildStream) ImageID() string {
	return s.stream.ImageID()
}

// Close closes the underlying build response body.
func (s *BuildStream) Close() error {
	return s.stream.Close()
}

// BuildImage builds an image from a TAR build context.
//
// The build context is streamed directly to the Podman API.
// If buildContext implements io.Closer, the HTTP transport may close it.
//
// Canceling ctx cancels the HTTP request, but may not interrupt a blocking
// Read call on the supplied reader.
//
// The caller must close the returned stream.
func (c *Client) BuildImage(
	ctx context.Context,
	buildContext io.Reader,
	opts image.BuildOptions,
) (*BuildStream, error) {
	stream, err := c.Images().Build(ctx, buildContext, opts)
	if err != nil {
		return nil, err
	}

	return &BuildStream{
		stream: stream,
	}, nil
}

// ErrIncompletePull indicates that a pull stream ended without a result.
var ErrIncompletePull = images.ErrIncompletePull

// PullError represents an error reported within an image pull stream.
type PullError struct {
	Message string
}

// Error returns the pull failure message.
func (e *PullError) Error() string {
	return "image pull: " + e.Message
}

// PullStream provides incremental access to image pull reports.
// A PullStream must be closed by its caller.
// Concurrent calls to Next are not supported.
type PullStream struct {
	stream   *images.PullStream
	terminal error
}

// Next returns the next image pull report.
// A report containing a pull failure is returned together with a PullError.
// io.EOF indicates that a completed pull stream has ended.
func (s *PullStream) Next() (image.PullReport, error) {
	if s.terminal != nil {
		return image.PullReport{}, s.terminal
	}

	report, err := s.stream.Next()

	if failure, ok := err.(*images.PullError); ok {
		err = &PullError{
			Message: failure.Message,
		}
	} else if err == images.ErrIncompletePull {
		err = ErrIncompletePull
	}

	if err != nil {
		s.terminal = err
	}

	return report, err
}

// Close releases the underlying HTTP response body.
func (s *PullStream) Close() error {
	return s.stream.Close()
}

// PullImage starts pulling an image and returns its progress stream.
// The caller must consume and close the returned stream.
// The context controls the lifetime of the HTTP request and stream.
func (c *Client) PullImage(
	ctx context.Context,
	reference string,
	opts image.PullOptions,
) (*PullStream, error) {
	stream, err := c.Images().Pull(ctx, reference, opts)
	if err != nil {
		return nil, err
	}

	return &PullStream{
		stream: stream,
	}, nil
}

// ErrIncompletePush indicates that a push ended without a manifest digest.
var ErrIncompletePush = images.ErrIncompletePush

// PushError represents a server-side error reported during an image push.
type PushError struct {
	Message string
}

// Error returns the push failure message.
func (e *PushError) Error() string {
	return "image push: " + e.Message
}

// PushStream provides incremental access to image push reports.
// Calls to Next must not be made concurrently.
type PushStream struct {
	stream   *images.PushStream
	terminal error
}

// Next returns the next push report.
// It returns io.EOF after successful completion or an error on failure.
func (s *PushStream) Next() (image.PushReport, error) {
	if s.terminal != nil {
		return image.PushReport{}, s.terminal
	}

	report, err := s.stream.Next()

	if failure, ok := err.(*images.PushError); ok {
		err = &PushError{
			Message: failure.Message,
		}
	} else if err == images.ErrIncompletePush {
		err = ErrIncompletePush
	}

	if err != nil {
		s.terminal = err
	}

	return report, err
}

// Close releases the underlying response body.
func (s *PushStream) Close() error {
	return s.stream.Close()
}

// PushImage pushes a local image to the specified destination.
// The caller must consume and close the returned stream.
func (c *Client) PushImage(
	ctx context.Context,
	source string,
	destination string,
	opts image.PushOptions,
) (*PushStream, error) {
	stream, err := c.Images().Push(
		ctx,
		source,
		destination,
		opts,
	)
	if err != nil {
		return nil, err
	}

	return &PushStream{
		stream: stream,
	}, nil
}
