package client

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/dbuettgen/podkit/api/types/image"
	"github.com/dbuettgen/podkit/internal/query"
	"github.com/dbuettgen/podkit/internal/registryauth"
)

// PushImage pushes a local image to the specified destination.
// The caller must consume and close the returned stream.
func (c *Client) PushImage(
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

	path := "/libpod/images/" + escapePath(source) + "/push"

	resp, err := c.doRequest(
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

	if err := checkResponse(resp); err != nil {
		return nil, err
	}

	return newPushStream(resp.Body), nil
}
