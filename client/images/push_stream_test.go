package images

import (
	"errors"
	"github.com/dbuettgen/podkit/internal/testutil"
	"io"
	"strings"
	"testing"
)

func TestPushStreamSuccess(t *testing.T) {
	body := strings.Join([]string{
		`{"stream":"Getting image source signatures\n"}`,
		`{"stream":"Writing manifest to image destination\n"}`,
		`{"manifestdigest":"` + testutil.PushDigest + `"}`,
	}, "\n")

	stream := newPushStream(
		io.NopCloser(strings.NewReader(body)),
	)
	defer stream.Close()

	first, err := stream.Next()
	if err != nil {
		t.Fatal(err)
	}

	if first.Stream != "Getting image source signatures\n" {
		t.Fatalf("unexpected stream output: %q", first.Stream)
	}

	second, err := stream.Next()
	if err != nil {
		t.Fatal(err)
	}

	if second.Stream != "Writing manifest to image destination\n" {
		t.Fatalf("unexpected stream output: %q", second.Stream)
	}

	final, err := stream.Next()
	if err != nil {
		t.Fatal(err)
	}

	if final.ManifestDigest != testutil.PushDigest {
		t.Fatalf("unexpected digest: %q", final.ManifestDigest)
	}

	_, err = stream.Next()
	if !errors.Is(err, io.EOF) {
		t.Fatalf("expected EOF, got %v", err)
	}

	_, err = stream.Next()
	if !errors.Is(err, io.EOF) {
		t.Fatalf("expected repeated EOF, got %v", err)
	}
}

func TestPushStreamServerError(t *testing.T) {
	body := `{"error":"authentication required"}`

	stream := newPushStream(
		io.NopCloser(strings.NewReader(body)),
	)
	defer stream.Close()

	report, err := stream.Next()

	var pushErr *PushError

	if !errors.As(err, &pushErr) {
		t.Fatalf("expected PushError, got %v", err)
	}

	if pushErr.Message != "authentication required" {
		t.Fatalf("unexpected error message: %q", pushErr.Message)
	}

	if report.Error != pushErr.Message {
		t.Fatalf("unexpected error report: %+v", report)
	}
}

func TestPushStreamIncomplete(t *testing.T) {
	body := `{"stream":"Copying blob\n"}`

	stream := newPushStream(
		io.NopCloser(strings.NewReader(body)),
	)
	defer stream.Close()

	if _, err := stream.Next(); err != nil {
		t.Fatal(err)
	}

	_, err := stream.Next()

	if !errors.Is(err, ErrIncompletePush) {
		t.Fatalf("expected ErrIncompletePush, got %v", err)
	}
}

func TestPushStreamEmpty(t *testing.T) {
	stream := newPushStream(
		io.NopCloser(strings.NewReader("")),
	)
	defer stream.Close()

	_, err := stream.Next()

	if !errors.Is(err, ErrIncompletePush) {
		t.Fatalf("expected ErrIncompletePush, got %v", err)
	}
}

func TestPushStreamLateError(t *testing.T) {
	body := strings.Join([]string{
		`{"manifestdigest":"` + testutil.PushDigest + `"}`,
		`{"error":"late push failure"}`,
	}, "\n")

	stream := newPushStream(
		io.NopCloser(strings.NewReader(body)),
	)
	defer stream.Close()

	if _, err := stream.Next(); err != nil {
		t.Fatal(err)
	}

	_, err := stream.Next()

	var pushErr *PushError

	if !errors.As(err, &pushErr) {
		t.Fatalf("expected PushError, got %v", err)
	}
}

func TestPushStreamMalformedJSON(t *testing.T) {
	stream := newPushStream(
		io.NopCloser(strings.NewReader(`{"stream":`)),
	)
	defer stream.Close()

	_, err := stream.Next()

	if err == nil {
		t.Fatal("expected decoding error")
	}

	if errors.Is(err, io.EOF) {
		t.Fatal("malformed JSON must not be treated as EOF")
	}

	if errors.Is(err, ErrIncompletePush) {
		t.Fatal("expected decoding error, not incomplete push")
	}
}

func TestPushStreamUnknownFields(t *testing.T) {
	body := strings.Join([]string{
		`{"stream":"Copying blob\n","futureField":true}`,
		`{"manifestdigest":"` + testutil.PushDigest + `"}`,
	}, "\n")

	stream := newPushStream(
		io.NopCloser(strings.NewReader(body)),
	)
	defer stream.Close()

	report, err := stream.Next()
	if err != nil {
		t.Fatal(err)
	}

	if report.Stream != "Copying blob\n" {
		t.Errorf("unexpected report: %+v", report)
	}

	testutil.AssertPushCompletion(t, stream, testutil.PushDigest)
}

func TestPushStreamInvalidReports(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{
			name: "array",
			body: `[]`,
		},
		{
			name: "string",
			body: `"invalid"`,
		},
		{
			name: "invalid stream field",
			body: `{"stream":123}`,
		},
		{
			name: "invalid digest field",
			body: `{"manifestdigest":true}`,
		},
		{
			name: "invalid error field",
			body: `{"error":[]}`,
		},
		{
			name: "truncated report",
			body: `{"manifestdigest":"sha256:`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stream := newPushStream(
				io.NopCloser(strings.NewReader(tt.body)),
			)
			defer stream.Close()

			_, err := stream.Next()

			if err == nil {
				t.Fatal("expected decoding error")
			}

			if errors.Is(err, io.EOF) {
				t.Fatal("invalid report must not return EOF")
			}

			if errors.Is(err, ErrIncompletePush) {
				t.Fatal("expected decoding error")
			}
		})
	}
}

func TestPushStreamRepeatedTerminalError(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{
			name: "server error",
			body: `{"error":"push failed"}`,
		},
		{
			name: "incomplete stream",
			body: "",
		},
		{
			name: "decoding error",
			body: `{"stream":`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stream := newPushStream(
				io.NopCloser(strings.NewReader(tt.body)),
			)
			defer stream.Close()

			_, first := stream.Next()

			if first == nil {
				t.Fatal("expected terminal error")
			}

			_, second := stream.Next()

			if first != second {
				t.Errorf(
					"terminal error changed: %v != %v",
					first,
					second,
				)
			}
		})
	}
}

func TestPushStreamErrorTakesPrecedence(t *testing.T) {
	body := `{"manifestdigest":"` + testutil.PushDigest +
		`","error":"push failed"}`

	stream := newPushStream(
		io.NopCloser(strings.NewReader(body)),
	)
	defer stream.Close()

	_, err := stream.Next()

	var pushErr *PushError

	if !errors.As(err, &pushErr) {
		t.Fatalf("expected PushError, got %v", err)
	}

	if got := pushErr.Error(); got != "image push: push failed" {
		t.Errorf("unexpected error message: %q", got)
	}
}

func TestPushStreamClose(t *testing.T) {
	body := &pushTestReadCloser{
		Reader: strings.NewReader(""),
	}

	stream := newPushStream(body)

	if body.closed {
		t.Fatal("body closed prematurely")
	}

	if err := stream.Close(); err != nil {
		t.Fatal(err)
	}

	if !body.closed {
		t.Fatal("response body was not closed")
	}
}

func TestPushStreamCloseError(t *testing.T) {
	want := errors.New("close failed")

	body := &pushTestReadCloser{
		Reader:   strings.NewReader(""),
		closeErr: want,
	}

	stream := newPushStream(body)

	if err := stream.Close(); !errors.Is(err, want) {
		t.Fatalf("expected close error, got %v", err)
	}
}

type pushTestReadCloser struct {
	io.Reader
	closed   bool
	closeErr error
}

func (r *pushTestReadCloser) Close() error {
	r.closed = true
	return r.closeErr
}
