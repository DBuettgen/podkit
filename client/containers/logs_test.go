package containers_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/dbuettgen/podkit/api/types/container"
	"github.com/dbuettgen/podkit/errdefs"

	"github.com/dbuettgen/podkit/client"
)

func TestContainerLogs(t *testing.T) {
	tests := []struct {
		name  string
		opts  container.LogsOptions
		query string
	}{
		{
			name:  "default options",
			query: "follow=false&stderr=false&stdout=false&timestamps=false",
		},
		{
			name: "stdout",
			opts: container.LogsOptions{
				Stdout: true,
			},
			query: "follow=false&stderr=false&stdout=true&timestamps=false",
		},
		{
			name: "stderr",
			opts: container.LogsOptions{
				Stderr: true,
			},
			query: "follow=false&stderr=true&stdout=false&timestamps=false",
		},
		{
			name: "both streams",
			opts: container.LogsOptions{
				Stdout: true,
				Stderr: true,
			},
			query: "follow=false&stderr=true&stdout=true&timestamps=false",
		},
		{
			name: "follow",
			opts: container.LogsOptions{
				Follow: true,
				Stdout: true,
				Stderr: true,
			},
			query: "follow=true&stderr=true&stdout=true&timestamps=false",
		},
		{
			name: "timestamps",
			opts: container.LogsOptions{
				Stdout:     true,
				Timestamps: true,
			},
			query: "follow=false&stderr=false&stdout=true&timestamps=true",
		},
		{
			name: "tail",
			opts: container.LogsOptions{
				Stdout: true,
				Tail:   "100",
			},
			query: "follow=false&stderr=false&stdout=true&tail=100&timestamps=false",
		},
		{
			name: "tail all",
			opts: container.LogsOptions{
				Stdout: true,
				Tail:   "all",
			},
			query: "follow=false&stderr=false&stdout=true&tail=all&timestamps=false",
		},
		{
			name: "tail zero",
			opts: container.LogsOptions{
				Stdout: true,
				Tail:   "0",
			},
			query: "follow=false&stderr=false&stdout=true&tail=0&timestamps=false",
		},
		{
			name: "time range",
			opts: container.LogsOptions{
				Stdout: true,
				Since:  "1700000000",
				Until:  "1700003600",
			},
			query: "follow=false&since=1700000000&stderr=false&stdout=true&timestamps=false&until=1700003600",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					if r.Method != http.MethodGet {
						t.Errorf("method = %q, want GET", r.Method)
					}

					want := "/v5.0.0/libpod/containers/web/logs"

					if r.URL.Path != want {
						t.Errorf(
							"path = %q, want %q",
							r.URL.Path,
							want,
						)
					}

					if r.URL.RawQuery != tt.query {
						t.Errorf(
							"query = %q, want %q",
							r.URL.RawQuery,
							tt.query,
						)
					}

					w.Header().Set(
						"Content-Type",
						"application/octet-stream",
					)

					w.WriteHeader(http.StatusOK)

					fmt.Fprint(w, "hello\nworld\n")
				},
			))
			defer server.Close()

			c, err := client.New(
				client.WithHost(server.URL),
				client.WithVersion("5.0.0"),
			)
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()

			stream, err := c.ContainerLogs(
				context.Background(),
				"web",
				tt.opts,
			)
			if err != nil {
				t.Fatal(err)
			}
			defer stream.Close()

			data, err := io.ReadAll(stream)
			if err != nil {
				t.Fatal(err)
			}

			if string(data) != "hello\nworld\n" {
				t.Errorf("unexpected logs: %q", data)
			}
		})
	}
}

func TestContainerLogsEmpty(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		},
	))
	defer server.Close()

	c, err := client.New(client.WithHost(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	stream, err := c.ContainerLogs(
		context.Background(),
		"web",
		container.LogsOptions{
			Stdout: true,
			Stderr: true,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()

	data, err := io.ReadAll(stream)
	if err != nil {
		t.Fatal(err)
	}

	if len(data) != 0 {
		t.Errorf("expected empty logs, got %q", data)
	}
}

func TestContainerLogsAPIErrors(t *testing.T) {
	tests := []struct {
		name   string
		status int
		check  func(error) bool
	}{
		{
			name:   "not found",
			status: http.StatusNotFound,
			check:  errdefs.IsNotFound,
		},
		{
			name:   "invalid parameter",
			status: http.StatusBadRequest,
			check:  errdefs.IsInvalidParameter,
		},
		{
			name:   "system error",
			status: http.StatusInternalServerError,
			check:  errdefs.IsSystem,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(tt.status)

					fmt.Fprint(
						w,
						`{"message":"logs request failed"}`,
					)
				},
			))
			defer server.Close()

			c, err := client.New(client.WithHost(server.URL))
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()

			stream, err := c.ContainerLogs(
				context.Background(),
				"web",
				container.LogsOptions{
					Stdout: true,
				},
			)

			if stream != nil {
				stream.Close()
				t.Error("expected nil stream")
			}

			if !tt.check(err) {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestContainerLogsCanceled(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			t.Error("unexpected request")
		},
	))
	defer server.Close()

	c, err := client.New(client.WithHost(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	stream, err := c.ContainerLogs(
		ctx,
		"web",
		container.LogsOptions{
			Stdout: true,
		},
	)

	if stream != nil {
		stream.Close()
		t.Error("expected nil stream")
	}

	if !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want context.Canceled", err)
	}
}

func TestContainerLogsFollow(t *testing.T) {
	release := make(chan struct{})

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)

			fmt.Fprint(w, "first\n")

			w.(http.Flusher).Flush()

			select {
			case <-release:
			case <-r.Context().Done():
				return
			}

			fmt.Fprint(w, "second\n")
		},
	))
	defer server.Close()

	c, err := client.New(client.WithHost(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	stream, err := c.ContainerLogs(
		ctx,
		"web",
		container.LogsOptions{
			Follow: true,
			Stdout: true,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()

	first := make([]byte, len("first\n"))

	if _, err := io.ReadFull(stream, first); err != nil {
		t.Fatal(err)
	}

	if string(first) != "first\n" {
		t.Errorf("first log = %q, want first", first)
	}

	close(release)

	remaining, err := io.ReadAll(stream)
	if err != nil {
		t.Fatal(err)
	}

	if string(remaining) != "second\n" {
		t.Errorf("second log = %q, want second", remaining)
	}
}

func TestContainerLogsCancelInFlight(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)

			fmt.Fprint(w, "first\n")

			w.(http.Flusher).Flush()

			<-r.Context().Done()
		},
	))
	defer server.Close()

	c, err := client.New(client.WithHost(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	stream, err := c.ContainerLogs(
		ctx,
		"web",
		container.LogsOptions{
			Follow: true,
			Stdout: true,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()

	first := make([]byte, len("first\n"))

	if _, err := io.ReadFull(stream, first); err != nil {
		t.Fatal(err)
	}

	cancel()

	_, err = stream.Read(make([]byte, 1))

	if !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want context.Canceled", err)
	}
}

func TestContainerLogsClose(t *testing.T) {
	closed := make(chan struct{})

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			defer close(closed)

			w.WriteHeader(http.StatusOK)

			fmt.Fprint(w, "hello\n")

			w.(http.Flusher).Flush()

			<-r.Context().Done()
		},
	))
	defer server.Close()

	c, err := client.New(client.WithHost(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	stream, err := c.ContainerLogs(
		ctx,
		"web",
		container.LogsOptions{
			Follow: true,
			Stdout: true,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()

	if err := stream.Close(); err != nil {
		t.Fatal(err)
	}

	select {
	case <-closed:
	case <-time.After(3 * time.Second):
		t.Fatal("server connection did not close")
	}
}
