package images

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/dbuettgen/podkit/api/types/image"
	"github.com/dbuettgen/podkit/internal/query"
)

// Prune removes unused images and optionally persistent build cache.
//
// This destructive operation requires explicit confirmation.
// Filters restrict image selection but must not be assumed to
// restrict build cache removal.
//
// Individual report errors are returned together with the reports.
func (c *Client) Prune(
	ctx context.Context,
	opts image.PruneOptions,
) ([]image.PruneReport, error) {
	if !opts.Confirm {
		return nil, errors.New(
			"image prune: explicit confirmation required",
		)
	}

	for key, values := range opts.Filters {
		switch key {
		case "all", "dangling":
			return nil, fmt.Errorf(
				"image prune: use All instead of filter %q",
				key,
			)
		}

		if strings.TrimSpace(key) == "" ||
			len(values) != 1 ||
			strings.TrimSpace(values[0]) == "" {
			return nil, fmt.Errorf(
				"image prune: filter %q requires exactly one non-empty value",
				key,
			)
		}
	}

	q := make(url.Values)

	query.SetOptionalBool(q, "all", opts.All)
	query.SetOptionalBool(q, "external", opts.External)
	query.SetOptionalBool(q, "buildcache", opts.BuildCache)

	if err := query.SetFilters(q, opts.Filters); err != nil {
		return nil, err
	}

	resp, err := c.backend.Post(
		ctx,
		"/libpod/images/prune",
		q,
		nil,
	)
	if err != nil {
		return nil, err
	}

	var reports []image.PruneReport

	if err := c.backend.DecodeResponse(resp, &reports); err != nil {
		return nil, err
	}

	var pruneErrors []error

	for _, report := range reports {
		if report.Error != "" {
			pruneErrors = append(
				pruneErrors,
				fmt.Errorf(
					"prune resource %q: %s",
					report.ID,
					report.Error,
				),
			)
		}
	}

	return reports, errors.Join(pruneErrors...)
}
