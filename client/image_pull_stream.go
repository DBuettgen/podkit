package client

import (
	"errors"
	"fmt"
	"io"

	"github.com/dbuettgen/podkit/api/types/image"
	"github.com/dbuettgen/podkit/pkg/jsonstream"
)

// ErrIncompletePull indicates that a pull stream ended without a result.
var ErrIncompletePull = errors.New(
	"image pull ended without a completion report",
)

// PullError represents an error reported within an image pull stream.
type PullError struct {
	Message string
}

// Error returns the pull failure message.
func (e *PullError) Error() string {
	return "image pull: " + e.Message
}

// PullStream provides incremental access to image pull reports.
// A PullStream must be closed by its caller.
// Concurrent calls to Next are not supported.
type PullStream struct {
	body     io.ReadCloser
	decoder  *jsonstream.Decoder[image.PullReport]
	complete bool
	terminal error
}

func newPullStream(body io.ReadCloser) *PullStream {
	return &PullStream{
		body:    body,
		decoder: jsonstream.NewDecoder[image.PullReport](body),
	}
}

// Next returns the next image pull report.
// A report containing a pull failure is returned together with a PullError.
// io.EOF indicates that a completed pull stream has ended.
func (s *PullStream) Next() (image.PullReport, error) {
	if s.terminal != nil {
		return image.PullReport{}, s.terminal
	}

	report, err := s.decoder.Decode()
	if err != nil {
		if errors.Is(err, io.EOF) {
			if !s.complete {
				s.terminal = ErrIncompletePull
				return image.PullReport{}, s.terminal
			}

			s.terminal = io.EOF
			return image.PullReport{}, io.EOF
		}

		s.terminal = fmt.Errorf("read image pull stream: %w", err)
		return image.PullReport{}, s.terminal
	}

	if report.Error != "" {
		s.terminal = &PullError{
			Message: report.Error,
		}

		return report, s.terminal
	}

	if report.Status == image.PullStatusError {
		s.terminal = &PullError{
			Message: "server reported a pull failure",
		}

		return report, s.terminal
	}

	if report.Status == image.PullStatusSuccess ||
		len(report.Images) > 0 ||
		report.ID != "" {
		s.complete = true
	}

	return report, nil
}

// Close releases the underlying HTTP response body.
func (s *PullStream) Close() error {
	return s.body.Close()
}
