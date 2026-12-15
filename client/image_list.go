package client

import (
	"context"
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
