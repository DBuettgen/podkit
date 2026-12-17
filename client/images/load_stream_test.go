package images_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/dbuettgen/podkit/client"
)

func TestLoadImageStreaming(t *testing.T) {
	firstReceived := make(chan struct{})

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			first := make([]byte, 5)

			if _, err := io.ReadFull(r.Body, first); err != nil {
				t.Error(err)
				return
			}

			if string(first) != "first" {
				t.Errorf("unexpected first chunk: %q", first)
			}

			close(firstReceived)

			rest, err := io.ReadAll(r.Body)
			if err != nil {
				t.Error(err)
				return
			}

			if string(rest) != "second" {
				t.Errorf("unexpected remaining data: %q", rest)
			}

			w.Header().Set(
				"Content-Type",
				"application/json",
			)
			_, _ = io.WriteString(
				w,
				`{"Names":["localhost/myapp:v1"]}`,
			)
		},
	))
	defer server.Close()

	cli, err := client.New(
		client.WithHost(server.URL),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	reader, writer := io.Pipe()
	defer reader.Close()

	writerDone := make(chan error, 1)

	go func() {
		defer writer.Close()

		if _, err := io.WriteString(writer, "first"); err != nil {
			writerDone <- err
			return
		}

		select {
		case <-firstReceived:
		case <-ctx.Done():
			_ = writer.CloseWithError(ctx.Err())
			writerDone <- ctx.Err()
			return
		}

		_, err := io.WriteString(writer, "second")
		writerDone <- err
	}()

	report, err := cli.Images().Load(ctx, reader)
	if err != nil {
		t.Fatal(err)
	}

	if err := <-writerDone; err != nil {
		t.Fatal(err)
	}

	if len(report.Names) != 1 ||
		report.Names[0] != "localhost/myapp:v1" {
		t.Fatalf("unexpected report: %#v", report)
	}
}

type loadErrorReader struct {
	err error
}

func (r loadErrorReader) Read([]byte) (int, error) {
	return 0, r.err
}

func TestLoadImageReaderError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			_, _ = io.Copy(io.Discard, r.Body)
		},
	))
	defer server.Close()

	cli, err := client.New(
		client.WithHost(server.URL),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()

	expected := errors.New("archive read failed")

	report, err := cli.Images().Load(
		context.Background(),
		loadErrorReader{err: expected},
	)

	if !errors.Is(err, expected) {
		t.Fatalf("expected reader error, got %v", err)
	}

	if report.Names != nil {
		t.Errorf("expected zero report, got %#v", report)
	}
}
