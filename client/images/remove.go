package images

import (
	"context"
	"net/http"
	"net/url"

	"github.com/dbuettgen/podkit/api/types/image"
	"github.com/dbuettgen/podkit/internal/apiclient"
	"github.com/dbuettgen/podkit/internal/query"
)

// Remove removes an image by name or ID using the native Libpod API.
// Forced removal may also remove containers associated with the image.
// The returned report may not include every image removed by the server.
func (c *Client) Remove(
	ctx context.Context,
	name string,
	opts image.RemoveOptions,
) (image.RemoveReport, error) {
	q := make(url.Values)

	query.SetOptionalBool(q, "force", opts.Force)
	query.SetOptionalBool(q, "ignore", opts.Ignore)
	query.SetOptionalBool(q, "lookupManifest", opts.LookupManifest)

	path := "/libpod/images/" + apiclient.EscapePath(name)

	resp, err := c.backend.DoJSON(ctx, http.MethodDelete, path, q, nil)
	if err != nil {
		return image.RemoveReport{}, err
	}

	var report image.RemoveReport

	if err := c.backend.DecodeResponse(resp, &report); err != nil {
		return image.RemoveReport{}, err
	}

	return report, nil
}
