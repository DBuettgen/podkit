package containers

import (
	"context"
	"errors"
	"fmt"
	"net/url"

	"github.com/dbuettgen/podkit/api/types/container"
	"github.com/dbuettgen/podkit/internal/apiclient"
	"github.com/dbuettgen/podkit/internal/query"
)

// Create creates a container without starting it.
func (c *Client) Create(
	ctx context.Context,
	spec container.CreateSpec,
) (container.CreateResponse, error) {
	var result container.CreateResponse

	resp, err := c.backend.Post(
		ctx,
		"/libpod/containers/create",
		nil,
		spec,
	)
	if err != nil {
		return result, err
	}

	if err := c.backend.DecodeResponse(resp, &result); err != nil {
		return container.CreateResponse{}, err
	}

	return result, nil
}

// Remove removes a container and returns the removal reports.
func (c *Client) Remove(
	ctx context.Context,
	id string,
	opts container.RemoveOptions,
) ([]container.RemoveReport, error) {
	q := url.Values{}

	query.SetBool(q, "force", opts.Force)
	query.SetBool(q, "v", opts.Volumes)
	query.SetOptionalUint64(q, "timeout", opts.Timeout)

	path := "/libpod/containers/" + apiclient.EscapePath(id)

	resp, err := c.backend.Delete(ctx, path, q)
	if err != nil {
		return nil, err
	}

	var reports []container.RemoveReport

	if err := c.backend.DecodeResponse(resp, &reports); err != nil {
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

// Rename changes the name of an existing container.
func (c *Client) Rename(
	ctx context.Context,
	id string,
	name string,
) error {
	q := url.Values{}
	q.Set("name", name)

	path := "/libpod/containers/" + apiclient.EscapePath(id) + "/rename"

	resp, err := c.backend.Post(ctx, path, q, nil)
	if err != nil {
		return err
	}

	return c.backend.CloseResponse(resp)
}

// Update updates the resource constraints and restart
// policy of an existing container.
func (c *Client) Update(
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
		apiclient.EscapePath(id) +
		"/update"

	resp, err := c.backend.Post(
		ctx,
		path,
		q,
		resources,
	)
	if err != nil {
		return err
	}

	return c.backend.CloseResponse(resp)
}
