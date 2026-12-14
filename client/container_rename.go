package client

import (
	"context"
	"net/url"
)

// RenameContainer changes the name of an existing container.
func (c *Client) RenameContainer(
	ctx context.Context,
	id string,
	name string,
) error {
	q := url.Values{}
	q.Set("name", name)

	path := "/libpod/containers/" + escapePath(id) + "/rename"

	resp, err := c.post(ctx, path, q, nil)
	if err != nil {
		return err
	}

	return closeResponse(resp)
}
