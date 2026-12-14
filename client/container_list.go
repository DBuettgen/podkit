package client

import (
	"context"
	"net/url"

	"github.com/dbuettgen/podkit/api/types/container"
	"github.com/dbuettgen/podkit/internal/query"
)

// ListContainers returns containers matching the specified options.
func (c *Client) ListContainers(
	ctx context.Context,
	opts container.ListOptions,
) ([]container.Summary, error) {
	q := url.Values{}

	query.SetBool(q, "all", opts.All)
	query.SetBool(q, "size", opts.Size)
	query.SetBool(q, "sync", opts.Sync)

	if opts.Limit != 0 {
		query.SetInt(q, "limit", opts.Limit)
	}

	if err := query.SetFilters(q, opts.Filters); err != nil {
		return nil, err
	}

	resp, err := c.get(ctx, "/libpod/containers/json", q)
	if err != nil {
		return nil, err
	}

	var result []container.Summary

	if err := decodeResponse(resp, &result); err != nil {
		return nil, err
	}

	return result, nil
}
