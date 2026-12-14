package client

import "context"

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
