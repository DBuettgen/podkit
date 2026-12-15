package jsonstream

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

// Decoder reads sequential JSON values of type T.
// A Decoder must not be used concurrently.
type Decoder[T any] struct {
	decoder *json.Decoder
}

// NewDecoder creates a typed JSON stream decoder.
// The caller retains ownership of the reader.
func NewDecoder[T any](r io.Reader) *Decoder[T] {
	return &Decoder[T]{
		decoder: json.NewDecoder(r),
	}
}

// Decode reads the next JSON value.
// It returns io.EOF when the stream is exhausted.
func (d *Decoder[T]) Decode() (T, error) {
	var value T

	if err := d.decoder.Decode(&value); err != nil {
		var zero T

		if errors.Is(err, io.EOF) {
			return zero, io.EOF
		}

		return zero, fmt.Errorf(
			"decode JSON stream: %w",
			err,
		)
	}

	return value, nil
}
