package containers_test

import (
	"archive/tar"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	"github.com/dbuettgen/podkit/errdefs"

	"github.com/dbuettgen/podkit/client"
)

func makeExportArchive(t *testing.T) []byte {
	t.Helper()

	var buf bytes.Buffer

	tw := tar.NewWriter(&buf)

	files := []struct {
		name string
		body string
	}{
		{
			name: "etc/hostname",
			body: "podkit-test\n",
		},
		{
			name: "etc/config.conf",
			body: "enabled=true\n",
		},
		{
			name: "tmp/hello.txt",
			body: "Hello Podkit\n",
		},
	}

	for _, file := range files {
		header := &tar.Header{
			Name:     file.name,
			Mode:     0o644,
			Size:     int64(len(file.body)),
			Typeflag: tar.TypeReg,
		}

		if err := tw.WriteHeader(header); err != nil {
			t.Fatal(err)
		}

		if _, err := io.WriteString(tw, file.body); err != nil {
			t.Fatal(err)
		}
	}

	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}

	return buf.Bytes()
}

func TestContainerExport(t *testing.T) {
	archive := makeExportArchive(t)

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet {
				t.Errorf(
					"method = %q, want GET",
					r.Method,
				)
			}

			want := "/v5.0.0/libpod/containers/web/export"

			if r.URL.Path != want {
				t.Errorf(
					"path = %q, want %q",
					r.URL.Path,
					want,
				)
			}

			if r.URL.RawQuery != "" {
				t.Errorf(
					"unexpected query: %q",
					r.URL.RawQuery,
				)
			}

			w.Header().Set(
				"Content-Type",
				"application/x-tar",
			)

			w.Write(archive)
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

	stream, err := c.ContainerExport(
		context.Background(),
		"web",
	)
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()

	data, err := io.ReadAll(stream)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(data, archive) {
		t.Fatal("export archive differs from response")
	}
}

func TestContainerExportArchive(t *testing.T) {
	archive := makeExportArchive(t)

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set(
				"Content-Type",
				"application/x-tar",
			)

			w.Write(archive)
		},
	))
	defer server.Close()

	c, err := client.New(client.WithHost(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	stream, err := c.ContainerExport(
		context.Background(),
		"web",
	)
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()

	tr := tar.NewReader(stream)

	files := make(map[string]string)

	for {
		header, err := tr.Next()

		if errors.Is(err, io.EOF) {
			break
		}

		if err != nil {
			t.Fatal(err)
		}

		data, err := io.ReadAll(tr)
		if err != nil {
			t.Fatal(err)
		}

		files[header.Name] = string(data)
	}

	want := map[string]string{
		"etc/hostname":    "podkit-test\n",
		"etc/config.conf": "enabled=true\n",
		"tmp/hello.txt":   "Hello Podkit\n",
	}

	if !reflect.DeepEqual(files, want) {
		t.Errorf(
			"files = %#v, want %#v",
			files,
			want,
		)
	}
}

func TestContainerExportAPIErrors(t *testing.T) {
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
			name:   "forbidden",
			status: http.StatusForbidden,
			check:  errdefs.IsForbidden,
		},
		{
			name:   "conflict",
			status: http.StatusConflict,
			check:  errdefs.IsConflict,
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
						`{"message":"container export failed"}`,
					)
				},
			))
			defer server.Close()

			c, err := client.New(client.WithHost(server.URL))
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()

			stream, err := c.ContainerExport(
				context.Background(),
				"web",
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

func TestContainerExportCanceled(t *testing.T) {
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

	stream, err := c.ContainerExport(ctx, "web")

	if stream != nil {
		stream.Close()
		t.Error("expected nil stream")
	}

	if !errors.Is(err, context.Canceled) {
		t.Errorf(
			"error = %v, want context.Canceled",
			err,
		)
	}
}

func TestContainerExportStreaming(t *testing.T) {
	archive := makeExportArchive(t)

	const split = 512

	release := make(chan struct{})

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set(
				"Content-Type",
				"application/x-tar",
			)

			w.Write(archive[:split])
			w.(http.Flusher).Flush()

			select {
			case <-release:
				w.Write(archive[split:])

			case <-r.Context().Done():
			}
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

	stream, err := c.ContainerExport(ctx, "web")
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()

	first := make([]byte, split)

	if _, err := io.ReadFull(stream, first); err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(first, archive[:split]) {
		t.Fatal("unexpected first archive chunk")
	}

	close(release)

	remaining, err := io.ReadAll(stream)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(remaining, archive[split:]) {
		t.Fatal("unexpected remaining archive data")
	}
}

func TestContainerExportCancelInFlight(t *testing.T) {
	archive := makeExportArchive(t)

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set(
				"Content-Type",
				"application/x-tar",
			)

			w.Write(archive[:512])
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

	stream, err := c.ContainerExport(ctx, "web")
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()

	first := make([]byte, 512)

	if _, err := io.ReadFull(stream, first); err != nil {
		t.Fatal(err)
	}

	cancel()

	_, err = io.ReadAll(stream)

	if !errors.Is(err, context.Canceled) {
		t.Errorf(
			"error = %v, want context.Canceled",
			err,
		)
	}
}

func TestContainerExportClose(t *testing.T) {
	archive := makeExportArchive(t)

	closed := make(chan struct{})

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set(
				"Content-Type",
				"application/x-tar",
			)

			w.Write(archive[:512])
			w.(http.Flusher).Flush()

			<-r.Context().Done()

			close(closed)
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

	stream, err := c.ContainerExport(ctx, "web")
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()

	first := make([]byte, 512)

	if _, err := io.ReadFull(stream, first); err != nil {
		t.Fatal(err)
	}

	if err := stream.Close(); err != nil {
		t.Fatal(err)
	}

	select {
	case <-closed:

	case <-time.After(3 * time.Second):
		t.Fatal("server request was not closed")
	}
}

func TestContainerExportTruncatedResponse(t *testing.T) {
	archive := makeExportArchive(t)

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set(
				"Content-Type",
				"application/x-tar",
			)

			w.Header().Set(
				"Content-Length",
				fmt.Sprint(len(archive)),
			)

			w.Write(archive[:512])
		},
	))
	defer server.Close()

	c, err := client.New(client.WithHost(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	stream, err := c.ContainerExport(
		context.Background(),
		"web",
	)
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()

	_, err = io.ReadAll(stream)

	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf(
			"error = %v, want io.ErrUnexpectedEOF",
			err,
		)
	}
}
