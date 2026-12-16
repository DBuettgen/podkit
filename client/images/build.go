package images

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/dbuettgen/podkit/api/types/image"
	"github.com/dbuettgen/podkit/internal/query"
	"github.com/dbuettgen/podkit/internal/registryauth"
	"github.com/dbuettgen/podkit/pkg/jsonstream"
)

// Build builds an image from a TAR build context.
//
// The build context is streamed directly to the Podman API.
// If buildContext implements io.Closer, the HTTP transport may close it.
//
// Canceling ctx cancels the HTTP request, but may not interrupt a blocking
// Read call on the supplied reader.
//
// The caller must close the returned stream.
func (c *Client) Build(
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

	resp, err := c.backend.DoRequest(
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

	if err := c.backend.CheckResponse(resp); err != nil {
		return nil, err
	}

	return newBuildStream(resp.Body), nil
}

// ErrIncompleteBuild indicates that a build stream ended without a final image ID.
var ErrIncompleteBuild = errors.New(
	"image build stream ended without a final image ID",
)

// BuildError represents an error reported during an image build.
type BuildError struct {
	Message string
}

// Error returns the build error message.
func (e *BuildError) Error() string {
	return "image build: " + e.Message
}

// BuildStream reads reports from an image build.
// A BuildStream is not safe for concurrent use.
type BuildStream struct {
	body      io.ReadCloser
	decoder   *jsonstream.Decoder[image.BuildReport]
	candidate string
	imageID   string
	terminal  error
}

func newBuildStream(body io.ReadCloser) *BuildStream {
	return &BuildStream{
		body:    body,
		decoder: jsonstream.NewDecoder[image.BuildReport](body),
	}
}

// Next reads the next build report.
// It returns io.EOF after the build stream completes successfully.
func (s *BuildStream) Next() (image.BuildReport, error) {
	if s.terminal != nil {
		return image.BuildReport{}, s.terminal
	}

	report, err := s.decoder.Decode()
	if err != nil {
		if errors.Is(err, io.EOF) {
			if s.candidate == "" {
				s.terminal = ErrIncompleteBuild
			} else {
				s.imageID = s.candidate
				s.terminal = io.EOF
			}
		} else {
			s.terminal = fmt.Errorf(
				"read image build stream: %w",
				err,
			)
		}

		return image.BuildReport{}, s.terminal
	}

	s.candidate = ""

	message := report.Error

	if message == "" && report.ErrorDetail != nil {
		message = report.ErrorDetail.Message
	}

	if message != "" {
		s.terminal = &BuildError{
			Message: message,
		}

		return report, s.terminal
	}

	value := strings.TrimSpace(report.Stream)

	if isBuildImageID(value) {
		s.candidate = value
	}

	return report, nil
}

// ImageID returns the resulting image ID after successful stream completion.
// It returns an empty string until Next returns io.EOF.
func (s *BuildStream) ImageID() string {
	return s.imageID
}

// Close closes the underlying build response body.
func (s *BuildStream) Close() error {
	return s.body.Close()
}

// isBuildImageID reports whether value is a full hexadecimal image ID.
func isBuildImageID(value string) bool {
	if len(value) != 64 {
		return false
	}

	for _, char := range value {
		if (char < '0' || char > '9') &&
			(char < 'a' || char > 'f') {
			return false
		}
	}

	return true
}
