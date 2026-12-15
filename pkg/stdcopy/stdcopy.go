package stdcopy

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

// Stream identifies a multiplexed stream.
type Stream uint8

const (
	Stdin       Stream = 0
	Stdout      Stream = 1
	Stderr      Stream = 2
	SystemError Stream = 3
)

const (
	headerSize         = 8
	maxSystemErrorSize = 64 * 1024
)

// ErrInvalidStream indicates an unsupported stream identifier.
var ErrInvalidStream = errors.New("invalid stream identifier")

// ErrInvalidHeader indicates a malformed stream header.
var ErrInvalidHeader = errors.New("invalid stream header")

// ErrSystemStream indicates an error reported by the remote system.
var ErrSystemStream = errors.New("remote system stream error")

// StdCopy demultiplexes src into stdout and stderr.
// It returns the number of payload bytes written.
// Nil destination writers discard their respective streams.
func StdCopy(
	stdout io.Writer,
	stderr io.Writer,
	src io.Reader,
) (int64, error) {
	if stdout == nil {
		stdout = io.Discard
	}

	if stderr == nil {
		stderr = io.Discard
	}

	var (
		header  [headerSize]byte
		written int64
	)

	for {
		_, err := io.ReadFull(src, header[:])
		if err != nil {
			if errors.Is(err, io.EOF) {
				return written, nil
			}

			return written, fmt.Errorf(
				"read stream header: %w",
				err,
			)
		}

		if header[1] != 0 ||
			header[2] != 0 ||
			header[3] != 0 {
			return written, ErrInvalidHeader
		}

		stream := Stream(header[0])
		size := int64(binary.BigEndian.Uint32(header[4:]))

		var dst io.Writer

		switch stream {
		case Stdin, Stdout:
			dst = stdout

		case Stderr:
			dst = stderr

		case SystemError:
			return written, readSystemError(src, size)

		default:
			return written, fmt.Errorf(
				"%w: %d",
				ErrInvalidStream,
				stream,
			)
		}

		n, err := io.CopyN(dst, src, size)
		written += n

		if err != nil {
			if errors.Is(err, io.EOF) {
				err = io.ErrUnexpectedEOF
			}

			return written, fmt.Errorf(
				"copy stream payload: %w",
				err,
			)
		}
	}
}

func readSystemError(src io.Reader, size int64) error {
	if size > maxSystemErrorSize {
		return fmt.Errorf(
			"%w: payload exceeds %d bytes",
			ErrSystemStream,
			maxSystemErrorSize,
		)
	}

	payload := make([]byte, int(size))

	if _, err := io.ReadFull(src, payload); err != nil {
		return errors.Join(ErrSystemStream, err)
	}

	return fmt.Errorf(
		"%w: %s",
		ErrSystemStream,
		payload,
	)
}
