package images

import (
	"context"
	"io"
	"net/url"

	"github.com/dbuettgen/podkit/api/types/image"
	"github.com/dbuettgen/podkit/internal/apiclient"
	"github.com/dbuettgen/podkit/internal/query"
)

// Save exports a locally stored image as an archive.
//
// The caller must close the returned stream.
// The context controls the lifetime of the HTTP request.
func (c *Client) Save(
	ctx context.Context,
	name string,
	opts image.SaveOptions,
) (io.ReadCloser, error) {
	path := "/libpod/images/" +
		apiclient.EscapePath(name) +
		"/get"

	return c.saveStream(ctx, path, saveQuery(opts))
}

// SaveMany exports multiple locally stored images into one archive.
//
// Multiple images require the docker-archive format.
// The caller must close the returned stream.
func (c *Client) SaveMany(
	ctx context.Context,
	references []string,
	opts image.SaveManyOptions,
) (io.ReadCloser, error) {
	q := saveQuery(opts.SaveOptions)

	query.SetStrings(q, "references", references)
	query.SetOptionalBool(
		q,
		"ociAcceptUncompressedLayers",
		opts.OCIAcceptUncompressedLayers,
	)

	return c.saveStream(ctx, "/libpod/images/export", q)
}

func saveQuery(opts image.SaveOptions) url.Values {
	q := make(url.Values)

	query.SetString(q, "format", string(opts.Format))
	query.SetOptionalBool(q, "compress", opts.Compress)

	return q
}

func (c *Client) saveStream(
	ctx context.Context,
	path string,
	q url.Values,
) (io.ReadCloser, error) {
	resp, err := c.backend.Get(ctx, path, q)
	if err != nil {
		return nil, err
	}

	if err := c.backend.CheckResponse(resp); err != nil {
		return nil, err
	}

	return resp.Body, nil
}
