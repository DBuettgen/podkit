package client

import (
	"context"

	"github.com/dbuettgen/podkit/api/types/image"
)

// InspectImage returns detailed metadata for a locally available image.
// The image can be identified by name, ID, or digest reference.
func (c *Client) InspectImage(
	ctx context.Context,
	name string,
) (image.Inspect, error) {
	path := "/libpod/images/" + escapePath(name) + "/json"

	resp, err := c.get(ctx, path, nil)
	if err != nil {
		return image.Inspect{}, err
	}

	var result image.Inspect

	if err := decodeResponse(resp, &result); err != nil {
		return image.Inspect{}, err
	}

	return result, nil
}
