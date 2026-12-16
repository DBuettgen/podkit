package client

import (
	"context"
	"errors"
	"fmt"
	"net/url"

	"github.com/dbuettgen/podkit/api/types/container"
	"github.com/dbuettgen/podkit/internal/query"
)

// CreateContainer creates a container without starting it.
func (c *Client) CreateContainer(
	ctx context.Context,
	spec container.CreateSpec,
) (container.CreateResponse, error) {
	var result container.CreateResponse

	resp, err := c.post(
		ctx,
		"/libpod/containers/create",
		nil,
		spec,
	)
	if err != nil {
		return result, err
	}

	if err := decodeResponse(resp, &result); err != nil {
		return container.CreateResponse{}, err
	}

	return result, nil
}

// RemoveContainer removes a container and returns the removal reports.
func (c *Client) RemoveContainer(
	ctx context.Context,
	id string,
	opts container.RemoveOptions,
) ([]container.RemoveReport, error) {
	q := url.Values{}

	query.SetBool(q, "force", opts.Force)
	query.SetBool(q, "v", opts.Volumes)
	query.SetOptionalUint64(q, "timeout", opts.Timeout)

	path := "/libpod/containers/" + escapePath(id)

	resp, err := c.delete(ctx, path, q)
	if err != nil {
		return nil, err
	}

	var reports []container.RemoveReport

	if err := decodeResponse(resp, &reports); err != nil {
		return nil, err
	}

	var removeErrors []error

	for _, report := range reports {
		if report.Error != "" {
			removeErrors = append(
				removeErrors,
				fmt.Errorf(
					"remove container %q: %s",
					report.ID,
					report.Error,
				),
			)
		}
	}

	return reports, errors.Join(removeErrors...)
}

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

// UpdateContainer updates the resource constraints and restart
// policy of an existing container.
func (c *Client) UpdateContainer(
	ctx context.Context,
	id string,
	opts container.UpdateOptions,
) error {
	q := url.Values{}

	query.SetString(
		q,
		"restartPolicy",
		opts.RestartPolicy,
	)

	query.SetOptionalUint64(
		q,
		"restartRetries",
		opts.RestartRetries,
	)

	resources := opts.Resources
	if resources == nil {
		resources = &container.ResourceLimits{}
	}

	path := "/libpod/containers/" +
		escapePath(id) +
		"/update"

	resp, err := c.post(
		ctx,
		path,
		q,
		resources,
	)
	if err != nil {
		return err
	}

	return closeResponse(resp)
}
