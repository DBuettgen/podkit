package client

import (
	"context"
	"net/http"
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

// InspectContainer returns detailed information about a container.
func (c *Client) InspectContainer(
	ctx context.Context,
	id string,
) (container.Inspect, error) {
	var result container.Inspect

	path := "/libpod/containers/" + escapePath(id) + "/json"

	resp, err := c.get(ctx, path, nil)
	if err != nil {
		return result, err
	}

	if err := decodeResponse(resp, &result); err != nil {
		return container.Inspect{}, err
	}

	return result, nil
}

// ContainerExists reports whether a container exists by name or ID.
func (c *Client) ContainerExists(
	ctx context.Context,
	id string,
) (bool, error) {
	path := "/libpod/containers/" +
		escapePath(id) +
		"/exists"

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
