package containers

import (
	"context"
	"net/http"
	"net/url"

	"github.com/dbuettgen/podkit/api/types/container"
	"github.com/dbuettgen/podkit/internal/apiclient"
	"github.com/dbuettgen/podkit/internal/query"
)

// List returns containers matching the specified options.
func (c *Client) List(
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

	resp, err := c.backend.Get(
		ctx,
		"/libpod/containers/json",
		q,
	)
	if err != nil {
		return nil, err
	}

	var result []container.Summary

	if err := c.backend.DecodeResponse(resp, &result); err != nil {
		return nil, err
	}

	return result, nil
}

// Inspect returns detailed information about a container.
func (c *Client) Inspect(
	ctx context.Context,
	id string,
) (container.Inspect, error) {
	var result container.Inspect

	path := "/libpod/containers/" +
		apiclient.EscapePath(id) +
		"/json"

	resp, err := c.backend.Get(ctx, path, nil)
	if err != nil {
		return result, err
	}

	if err := c.backend.DecodeResponse(resp, &result); err != nil {
		return container.Inspect{}, err
	}

	return result, nil
}

// Exists reports whether a container exists by name or ID.
func (c *Client) Exists(
	ctx context.Context,
	id string,
) (bool, error) {
	path := "/libpod/containers/" +
		apiclient.EscapePath(id) +
		"/exists"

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
