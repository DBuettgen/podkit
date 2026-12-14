package client

import "context"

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
