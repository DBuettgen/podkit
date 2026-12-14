package client

import (
	"context"
	"errors"
	"fmt"
	"net/url"

	"github.com/dbuettgen/podkit/api/types/container"
	"github.com/dbuettgen/podkit/internal/query"
)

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
