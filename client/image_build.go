package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/dbuettgen/podkit/api/types/image"
	"github.com/dbuettgen/podkit/internal/query"
	"github.com/dbuettgen/podkit/internal/registryauth"
)

// BuildImage builds an image from a TAR build context.
//
// The build context is streamed directly to the Podman API.
// If buildContext implements io.Closer, the HTTP transport may close it.
//
// Canceling ctx cancels the HTTP request, but may not interrupt a blocking
// Read call on the supplied reader.
//
// The caller must close the returned stream.
func (c *Client) BuildImage(
	ctx context.Context,
	buildContext io.Reader,
	opts image.BuildOptions,
) (*BuildStream, error) {
	if buildContext == nil {
		return nil, errors.New("build context must not be nil")
	}

	q := url.Values{}

	query.SetString(q, "dockerfile", opts.Containerfile)
	query.SetStrings(q, "t", opts.Tags)
	query.SetString(q, "target", opts.Target)

	query.SetOptionalBool(q, "nocache", opts.NoCache)
	query.SetOptionalBool(q, "layers", opts.Layers)
	query.SetOptionalBool(q, "rm", opts.Remove)
	query.SetOptionalBool(q, "forcerm", opts.ForceRemove)

	query.SetString(q, "pullpolicy", string(opts.PullPolicy))
	query.SetString(q, "platform", opts.Platform)

	query.SetOptionalBool(q, "tlsVerify", opts.TLSVerify)
	query.SetOptionalBool(q, "q", opts.Quiet)

	format := opts.Format
	if format == "" {
		format = image.BuildFormatOCI
	}

	query.SetString(q, "outputformat", string(format))

	if len(opts.BuildArgs) > 0 {
		data, err := json.Marshal(opts.BuildArgs)
		if err != nil {
			return nil, fmt.Errorf("encode build arguments: %w", err)
		}

		query.SetString(q, "buildargs", string(data))
	}

	if len(opts.Labels) > 0 {
		data, err := json.Marshal(opts.Labels)
		if err != nil {
			return nil, fmt.Errorf("encode build labels: %w", err)
		}

		query.SetString(q, "labels", string(data))
	}

	headers := http.Header{}
	headers.Set("Content-Type", "application/x-tar")
	headers.Set("Accept", "application/json")

	auth, err := registryauth.EncodeConfigs(opts.AuthConfigs)
	if err != nil {
		return nil, err
	}

	if auth != "" {
		headers.Set(registryauth.ConfigHeaderName, auth)
	}

	resp, err := c.doRequest(
		ctx,
		http.MethodPost,
		"/libpod/build",
		q,
		buildContext,
		headers,
		true,
	)
	if err != nil {
		return nil, err
	}

	if err := checkResponse(resp); err != nil {
		return nil, err
	}

	return newBuildStream(resp.Body), nil
}
