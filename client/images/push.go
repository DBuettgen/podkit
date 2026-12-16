package images

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/dbuettgen/podkit/api/types/image"
	"github.com/dbuettgen/podkit/internal/apiclient"
	"github.com/dbuettgen/podkit/internal/query"
	"github.com/dbuettgen/podkit/internal/registryauth"
	"github.com/dbuettgen/podkit/pkg/jsonstream"
)

// Push pushes a local image to the specified destination.
// The caller must consume and close the returned stream.
func (c *Client) Push(
	ctx context.Context,
	source string,
	destination string,
	opts image.PushOptions,
) (*PushStream, error) {
	if strings.TrimSpace(source) == "" {
		return nil, errors.New("image push source must not be empty")
	}

	if strings.TrimSpace(destination) == "" {
		return nil, errors.New("image push destination must not be empty")
	}

	if opts.RetryDelay < 0 {
		return nil, errors.New("image push retry delay must not be negative")
	}

	q := url.Values{}

	query.SetString(q, "destination", destination)
	query.SetString(q, "format", string(opts.Format))
	query.SetString(
		q,
		"compressionFormat",
		string(opts.CompressionFormat),
	)

	query.SetOptionalInt(
		q,
		"compressionLevel",
		opts.CompressionLevel,
	)

	query.SetOptionalBool(
		q,
		"forceCompressionFormat",
		opts.ForceCompressionFormat,
	)

	query.SetOptionalBool(
		q,
		"removeSignatures",
		opts.RemoveSignatures,
	)

	query.SetOptionalBool(q, "tlsVerify", opts.TLSVerify)
	query.SetOptionalUint64(q, "retry", opts.Retry)

	if opts.RetryDelay > 0 {
		query.SetString(q, "retryDelay", opts.RetryDelay.String())
	}

	query.SetBool(q, "quiet", false)

	headers := make(http.Header)
	headers.Set("Accept", "application/json")

	auth, err := registryauth.Encode(opts.Auth)
	if err != nil {
		return nil, err
	}

	if auth != "" {
		headers.Set(registryauth.HeaderName, auth)
	}

	path := "/libpod/images/" + apiclient.EscapePath(source) + "/push"

	resp, err := c.backend.DoRequest(
		ctx,
		http.MethodPost,
		path,
		q,
		nil,
		headers,
		true,
	)
	if err != nil {
		return nil, err
	}

	if err := c.backend.CheckResponse(resp); err != nil {
		return nil, err
	}

	return newPushStream(resp.Body), nil
}

// ErrIncompletePush indicates that a push ended without a manifest digest.
var ErrIncompletePush = errors.New(
	"image push ended without a completion report",
)

// PushError represents a server-side error reported during an image push.
type PushError struct {
	Message string
}

// Error returns the push failure message.
func (e *PushError) Error() string {
	return "image push: " + e.Message
}

// PushStream provides incremental access to image push reports.
// Calls to Next must not be made concurrently.
type PushStream struct {
	body     io.ReadCloser
	decoder  *jsonstream.Decoder[image.PushReport]
	complete bool
	terminal error
}

func newPushStream(body io.ReadCloser) *PushStream {
	return &PushStream{
		body:    body,
		decoder: jsonstream.NewDecoder[image.PushReport](body),
	}
}

// Next returns the next push report.
// It returns io.EOF after successful completion or an error on failure.
func (s *PushStream) Next() (image.PushReport, error) {
	if s.terminal != nil {
		return image.PushReport{}, s.terminal
	}

	report, err := s.decoder.Decode()
	if err != nil {
		if errors.Is(err, io.EOF) {
			if s.complete {
				s.terminal = io.EOF
			} else {
				s.terminal = ErrIncompletePush
			}

			return image.PushReport{}, s.terminal
		}

		s.terminal = fmt.Errorf(
			"read image push stream: %w",
			err,
		)

		return image.PushReport{}, s.terminal
	}

	if report.Error != "" {
		s.terminal = &PushError{
			Message: report.Error,
		}

		return report, s.terminal
	}

	if report.ManifestDigest != "" {
		s.complete = true
	}

	return report, nil
}

// Close releases the underlying response body.
func (s *PushStream) Close() error {
	return s.body.Close()
}
