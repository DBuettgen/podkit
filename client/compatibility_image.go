package client

import (
	"context"

	"github.com/dbuettgen/podkit/api/types/image"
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
