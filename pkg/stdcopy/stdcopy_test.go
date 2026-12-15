package stdcopy

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"strings"
	"testing"
)

func makeFrame(stream Stream, payload string) []byte {
	header := make([]byte, headerSize)

	header[0] = byte(stream)

	binary.BigEndian.PutUint32(
		header[4:],
		uint32(len(payload)),
	)

	return append(header, []byte(payload)...)
}

func TestStdCopy(t *testing.T) {
	tests := []struct {
		name   string
		frames [][]byte
		stdout string
		stderr string
	}{
		{
			name: "empty stream",
		},
		{
			name: "stdout",
			frames: [][]byte{
				makeFrame(Stdout, "hello"),
			},
			stdout: "hello",
		},
		{
			name: "stderr",
			frames: [][]byte{
				makeFrame(Stderr, "error"),
			},
			stderr: "error",
		},
		{
			name: "stdin",
			frames: [][]byte{
				makeFrame(Stdin, "input"),
			},
			stdout: "input",
		},
		{
			name: "mixed streams",
			frames: [][]byte{
				makeFrame(Stdout, "hello "),
				makeFrame(Stderr, "warning\n"),
				makeFrame(Stdout, "world\n"),
			},
			stdout: "hello world\n",
			stderr: "warning\n",
		},
		{
			name: "empty frame",
			frames: [][]byte{
				makeFrame(Stdout, ""),
				makeFrame(Stderr, ""),
				makeFrame(Stdout, "hello"),
			},
			stdout: "hello",
		},
		{
			name: "large payload",
			frames: [][]byte{
				makeFrame(
					Stdout,
					strings.Repeat("x", 1024*1024),
				),
			},
			stdout: strings.Repeat("x", 1024*1024),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := bytes.NewReader(
				bytes.Join(tt.frames, nil),
			)

			var stdout bytes.Buffer
			var stderr bytes.Buffer

			n, err := StdCopy(&stdout, &stderr, src)
			if err != nil {
				t.Fatal(err)
			}

			want := int64(len(tt.stdout) + len(tt.stderr))

			if n != want {
				t.Errorf("written = %d, want %d", n, want)
			}

			if stdout.String() != tt.stdout {
				t.Error("unexpected stdout payload")
			}

			if stderr.String() != tt.stderr {
				t.Error("unexpected stderr payload")
			}
		})
	}
}

func TestStdCopyDiscard(t *testing.T) {
	src := bytes.NewReader(bytes.Join(
		[][]byte{
			makeFrame(Stdout, "hello"),
			makeFrame(Stderr, "error"),
		},
		nil,
	))

	n, err := StdCopy(nil, nil, src)
	if err != nil {
		t.Fatal(err)
	}

	if n != 10 {
		t.Errorf("written = %d, want 10", n)
	}
}

func TestStdCopyInvalidStream(t *testing.T) {
	src := bytes.NewReader(
		makeFrame(Stream(99), "hello"),
	)

	_, err := StdCopy(io.Discard, io.Discard, src)

	if !errors.Is(err, ErrInvalidStream) {
		t.Errorf("error = %v, want ErrInvalidStream", err)
	}
}

func TestStdCopyInvalidHeader(t *testing.T) {
	frame := makeFrame(Stdout, "hello")
	frame[1] = 1

	_, err := StdCopy(
		io.Discard,
		io.Discard,
		bytes.NewReader(frame),
	)

	if !errors.Is(err, ErrInvalidHeader) {
		t.Errorf("error = %v, want ErrInvalidHeader", err)
	}
}

func TestStdCopyTruncatedHeader(t *testing.T) {
	src := bytes.NewReader([]byte{1, 0, 0})

	_, err := StdCopy(io.Discard, io.Discard, src)

	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("error = %v, want io.ErrUnexpectedEOF", err)
	}
}

func TestStdCopyTruncatedPayload(t *testing.T) {
	frame := makeFrame(Stdout, "hello")

	src := bytes.NewReader(frame[:len(frame)-2])

	var stdout bytes.Buffer

	n, err := StdCopy(&stdout, io.Discard, src)

	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("error = %v, want io.ErrUnexpectedEOF", err)
	}

	if n != 3 {
		t.Errorf("written = %d, want 3", n)
	}

	if stdout.String() != "hel" {
		t.Errorf("stdout = %q, want hel", stdout.String())
	}
}

func TestStdCopySystemError(t *testing.T) {
	src := bytes.NewReader(
		makeFrame(SystemError, "remote failure"),
	)

	n, err := StdCopy(io.Discard, io.Discard, src)

	if !errors.Is(err, ErrSystemStream) {
		t.Errorf("error = %v, want ErrSystemStream", err)
	}

	if err == nil || !strings.Contains(
		err.Error(),
		"remote failure",
	) {
		t.Errorf("unexpected error: %v", err)
	}

	if n != 0 {
		t.Errorf("written = %d, want 0", n)
	}
}

func TestStdCopyOversizedSystemError(t *testing.T) {
	header := make([]byte, headerSize)
	header[0] = byte(SystemError)

	binary.BigEndian.PutUint32(
		header[4:],
		uint32(maxSystemErrorSize+1),
	)

	_, err := StdCopy(
		io.Discard,
		io.Discard,
		bytes.NewReader(header),
	)

	if !errors.Is(err, ErrSystemStream) {
		t.Errorf("error = %v, want ErrSystemStream", err)
	}
}

func TestStdCopyTruncatedSystemError(t *testing.T) {
	frame := makeFrame(SystemError, "remote failure")

	_, err := StdCopy(
		io.Discard,
		io.Discard,
		bytes.NewReader(frame[:len(frame)-1]),
	)

	if !errors.Is(err, ErrSystemStream) {
		t.Errorf("error = %v, want ErrSystemStream", err)
	}

	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("error = %v, want io.ErrUnexpectedEOF", err)
	}
}

type failingWriter struct {
	err error
}

func (w failingWriter) Write([]byte) (int, error) {
	return 0, w.err
}

func TestStdCopyWriterError(t *testing.T) {
	want := errors.New("write failed")

	src := bytes.NewReader(
		makeFrame(Stdout, "hello"),
	)

	n, err := StdCopy(
		failingWriter{err: want},
		io.Discard,
		src,
	)

	if !errors.Is(err, want) {
		t.Errorf("error = %v, want %v", err, want)
	}

	if n != 0 {
		t.Errorf("written = %d, want 0", n)
	}
}

type fragmentedReader struct {
	src io.Reader
}

func (r fragmentedReader) Read(p []byte) (int, error) {
	if len(p) > 1 {
		p = p[:1]
	}

	return r.src.Read(p)
}

func TestStdCopyFragmentedStream(t *testing.T) {
	src := fragmentedReader{
		src: bytes.NewReader(bytes.Join(
			[][]byte{
				makeFrame(Stdout, "hello"),
				makeFrame(Stderr, "world"),
			},
			nil,
		)),
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	n, err := StdCopy(&stdout, &stderr, src)
	if err != nil {
		t.Fatal(err)
	}

	if n != 10 {
		t.Errorf("written = %d, want 10", n)
	}

	if stdout.String() != "hello" {
		t.Errorf("stdout = %q, want hello", stdout.String())
	}

	if stderr.String() != "world" {
		t.Errorf("stderr = %q, want world", stderr.String())
	}
}
