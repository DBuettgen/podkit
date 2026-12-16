package client

import (
	"errors"
	"fmt"
	"io"

	"github.com/dbuettgen/podkit/api/types/image"
	"github.com/dbuettgen/podkit/pkg/jsonstream"
)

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
