package client

import "context"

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
