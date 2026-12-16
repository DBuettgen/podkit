package images

import (
	"context"
	"net/http"
	"net/url"

	"github.com/dbuettgen/podkit/api/types/image"
	"github.com/dbuettgen/podkit/internal/apiclient"
	"github.com/dbuettgen/podkit/internal/query"
)

// List returns locally available images matching the given options.
func (c *Client) List(
	ctx context.Context,
	opts image.ListOptions,
) ([]image.Summary, error) {
	q := url.Values{}

	query.SetBool(q, "all", opts.All)

	if err := query.SetFilters(q, opts.Filters); err != nil {
		return nil, err
	}

	resp, err := c.backend.Get(ctx, "/libpod/images/json", q)
	if err != nil {
		return nil, err
	}

	var images []image.Summary

	if err := c.backend.DecodeResponse(resp, &images); err != nil {
		return nil, err
	}

	return images, nil
}

// Inspect returns detailed metadata for a locally available image.
// The image can be identified by name, ID, or digest reference.
func (c *Client) Inspect(
	ctx context.Context,
	name string,
) (image.Inspect, error) {
	path := "/libpod/images/" + apiclient.EscapePath(name) + "/json"

	resp, err := c.backend.Get(ctx, path, nil)
	if err != nil {
		return image.Inspect{}, err
	}

	var result image.Inspect

	if err := c.backend.DecodeResponse(resp, &result); err != nil {
		return image.Inspect{}, err
	}

	return result, nil
}

// Exists reports whether an image is available in local storage.
// The image can be identified by name, ID, or digest reference.
// A missing image is not considered an error.
func (c *Client) Exists(
	ctx context.Context,
	name string,
) (bool, error) {
	path := "/libpod/images/" + apiclient.EscapePath(name) + "/exists"

	resp, err := c.backend.Get(ctx, path, nil)
	if err != nil {
		return false, err
	}

	if resp.StatusCode == http.StatusNotFound {
		resp.Body.Close()
		return false, nil
	}

	if err := c.backend.CloseResponse(resp); err != nil {
		return false, err
	}

	return true, nil
}
