package client

import (
	"context"
	"net/http"
)

// ImageExists reports whether an image is available in local storage.
// The image can be identified by name, ID, or digest reference.
// A missing image is not considered an error.
func (c *Client) ImageExists(
	ctx context.Context,
	name string,
) (bool, error) {
	path := "/libpod/images/" + escapePath(name) + "/exists"

	resp, err := c.get(ctx, path, nil)
	if err != nil {
		return false, err
	}

	if resp.StatusCode == http.StatusNotFound {
		resp.Body.Close()
		return false, nil
	}

	if err := closeResponse(resp); err != nil {
		return false, err
	}

	return true, nil
}
