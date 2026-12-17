package images_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/dbuettgen/podkit/api/types/image"
	"github.com/dbuettgen/podkit/client"
)

func TestSaveImageStreaming(t *testing.T) {
	release := make(chan struct{})

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set(
				"Content-Type",
				"application/x-tar",
			)

			_, _ = io.WriteString(w, "first")
			w.(http.Flusher).Flush()

			select {
			case <-release:
				_, _ = io.WriteString(w, "second")
			case <-r.Context().Done():
			}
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

	stream, err := cli.Images().Save(
		ctx,
		"localhost/myapp",
		image.SaveOptions{},
	)
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()

	first := make([]byte, 5)

	if _, err := io.ReadFull(stream, first); err != nil {
		t.Fatal(err)
	}

	if string(first) != "first" {
		t.Fatalf("unexpected first chunk: %q", first)
	}

	close(release)

	rest, err := io.ReadAll(stream)
	if err != nil {
		t.Fatal(err)
	}

	if string(rest) != "second" {
		t.Fatalf("unexpected remaining data: %q", rest)
	}
}

func TestSaveImageEarlyClose(t *testing.T) {
	disconnected := make(chan struct{})

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			_, _ = io.WriteString(w, "first")
			w.(http.Flusher).Flush()

			select {
			case <-r.Context().Done():
				close(disconnected)
			case <-time.After(5 * time.Second):
			}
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

	stream, err := cli.Images().Save(
		ctx,
		"localhost/myapp",
		image.SaveOptions{},
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := stream.Close(); err != nil {
		t.Fatal(err)
	}

	select {
	case <-disconnected:
	case <-time.After(3 * time.Second):
		t.Fatal("server did not detect stream closure")
	}
}
