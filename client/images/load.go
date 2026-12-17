package images

import (
	"context"
	"errors"
	"io"
	"net/http"

	"github.com/dbuettgen/podkit/api/types/image"
)

// Load restores images from an archive.
//
// Archive data is streamed directly to the Podman API.
// If archive implements io.Closer, the HTTP transport may close it.
//
// Canceling ctx cancels the HTTP request, but may not interrupt
// a blocking Read call on the supplied reader.
func (c *Client) Load(
	ctx context.Context,
	archive io.Reader,
) (image.LoadReport, error) {
	if archive == nil {
		return image.LoadReport{}, errors.New(
			"image load: archive reader is nil",
		)
	}

	headers := make(http.Header)
	headers.Set("Content-Type", "application/x-tar")

	resp, err := c.backend.DoRequest(
		ctx,
		http.MethodPost,
		"/libpod/images/load",
		nil,
		archive,
		headers,
		true,
	)
	if err != nil {
		return image.LoadReport{}, err
	}

	var report image.LoadReport

	if err := c.backend.DecodeResponse(resp, &report); err != nil {
		return image.LoadReport{}, err
	}

	return report, nil
}
