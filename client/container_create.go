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
	var result container.CreateResponse

	resp, err := c.post(
		ctx,
		"/libpod/containers/create",
		nil,
		spec,
	)
	if err != nil {
		return result, err
	}

	if err := decodeResponse(resp, &result); err != nil {
		return container.CreateResponse{}, err
	}

	return result, nil
}
