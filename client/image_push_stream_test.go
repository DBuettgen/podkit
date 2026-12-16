package client

import (
	"errors"
	"io"
	"strings"
	"testing"
)

const testPushDigest = "sha256:a2937676a863574244c3ff5ce2baea48a1e60a84894d564681bdcccb005ab9f4"

func TestPushStreamSuccess(t *testing.T) {
	body := strings.Join([]string{
		`{"stream":"Getting image source signatures\n"}`,
		`{"stream":"Writing manifest to image destination\n"}`,
		`{"manifestdigest":"` + testPushDigest + `"}`,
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

	if final.ManifestDigest != testPushDigest {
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
		`{"manifestdigest":"` + testPushDigest + `"}`,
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
