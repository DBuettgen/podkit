package images

import (
	"context"
	"errors"
	"net/url"
	"strings"

	"github.com/dbuettgen/podkit/api/types/image"
	"github.com/dbuettgen/podkit/internal/apiclient"
	"github.com/dbuettgen/podkit/internal/query"
)

// Untag removes one or all names from a locally stored image.
//
// Removing every name requires explicit opt-in through opts.All.
func (c *Client) Untag(
	ctx context.Context,
	name string,
	opts image.UntagOptions,
) error {
	if opts.All {
		if opts.Repository != "" || opts.Tag != "" {
			return errors.New(
				"untag: All cannot be combined with repository or tag",
			)
		}
	} else if strings.TrimSpace(opts.Repository) == "" {
		return errors.New(
			"untag: repository is required unless All is true",
		)
	}

	q := make(url.Values)

	if !opts.All {
		q.Set("repo", opts.Repository)
		query.SetString(q, "tag", opts.Tag)
	}

	path := "/libpod/images/" +
		apiclient.EscapePath(name) +
		"/untag"

	resp, err := c.backend.Post(ctx, path, q, nil)
	if err != nil {
		return err
	}

	return c.backend.CloseResponse(resp)
}
