package client

import (
	"context"
	"net/http"
	"net/url"

	"github.com/dbuettgen/podkit/api/types/image"
	"github.com/dbuettgen/podkit/internal/query"
)

// ListImages returns locally available images matching the given options.
func (c *Client) ListImages(
	ctx context.Context,
	opts image.ListOptions,
) ([]image.Summary, error) {
	q := url.Values{}

	query.SetBool(q, "all", opts.All)

	if err := query.SetFilters(q, opts.Filters); err != nil {
		return nil, err
	}

	resp, err := c.get(ctx, "/libpod/images/json", q)
	if err != nil {
		return nil, err
	}

	var images []image.Summary

	if err := decodeResponse(resp, &images); err != nil {
		return nil, err
	}

	return images, nil
}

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
