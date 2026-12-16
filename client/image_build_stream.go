package client

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/dbuettgen/podkit/api/types/image"
	"github.com/dbuettgen/podkit/pkg/jsonstream"
)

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
