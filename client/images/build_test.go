package images_test

import (
	"archive/tar"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"testing/iotest"
	"time"

	"github.com/dbuettgen/podkit/api/types/image"
	"github.com/dbuettgen/podkit/api/types/registry"
	"github.com/dbuettgen/podkit/errdefs"
	"github.com/dbuettgen/podkit/internal/testutil"

	"github.com/dbuettgen/podkit/client"
)

func newBuildTestClient(
	t *testing.T,
	handler http.HandlerFunc,
) *client.Client {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	cli, err := client.New(
		client.WithHost(server.URL),
		client.WithVersion("6.2.1"),
	)
	if err != nil {
		t.Fatalf("create client: %v", err)
	}

	t.Cleanup(func() {
		_ = cli.Close()
	})

	return cli
}

func newBuildTestContext(t *testing.T) []byte {
	t.Helper()

	var buf bytes.Buffer

	writer := tar.NewWriter(&buf)

	content := []byte(
		"FROM scratch\nLABEL io.podkit.test=\"true\"\n",
	)

	header := &tar.Header{
		Name: "Containerfile",
		Mode: 0o644,
		Size: int64(len(content)),
	}

	if err := writer.WriteHeader(header); err != nil {
		t.Fatalf("write TAR header: %v", err)
	}

	if _, err := writer.Write(content); err != nil {
		t.Fatalf("write TAR content: %v", err)
	}

	if err := writer.Close(); err != nil {
		t.Fatalf("close TAR writer: %v", err)
	}

	return buf.Bytes()
}

func writeBuildTestSuccess(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")

	_, _ = fmt.Fprintf(
		w,
		"{\"stream\":%q}\n",
		testutil.BuildImageID+"\n",
	)
}

func completeBuildTest(
	t *testing.T,
	stream *client.BuildStream,
) {
	t.Helper()
	defer stream.Close()

	for {
		_, err := stream.Next()

		if errors.Is(err, io.EOF) {
			break
		}

		if err != nil {
			t.Fatalf("read build stream: %v", err)
		}
	}

	if stream.ImageID() != testutil.BuildImageID {
		t.Fatalf("unexpected image ID: %q", stream.ImageID())
	}
}

func TestBuildImageRequest(t *testing.T) {
	payload := newBuildTestContext(t)

	cli := newBuildTestClient(t,
		func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				t.Errorf("unexpected method: %s", r.Method)
			}

			if r.URL.Path != "/v6.2.1/libpod/build" {
				t.Errorf("unexpected path: %s", r.URL.Path)
			}

			if got := r.Header.Get("Content-Type"); got != "application/x-tar" {
				t.Errorf("unexpected content type: %q", got)
			}

			if got := r.Header.Get("Accept"); got != "application/json" {
				t.Errorf("unexpected accept header: %q", got)
			}

			body, err := io.ReadAll(r.Body)
			if err != nil {
				t.Errorf("read request body: %v", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}

			if !bytes.Equal(body, payload) {
				t.Error("build context was modified")
			}

			writeBuildTestSuccess(w)
		},
	)

	stream, err := cli.BuildImage(
		context.Background(),
		bytes.NewReader(payload),
		image.BuildOptions{},
	)
	if err != nil {
		t.Fatalf("build image: %v", err)
	}

	completeBuildTest(t, stream)
}

func TestBuildImageDefaultOptions(t *testing.T) {
	cli := newBuildTestClient(t,
		func(w http.ResponseWriter, r *http.Request) {
			want := url.Values{
				"outputformat": {
					string(image.BuildFormatOCI),
				},
			}

			if got := r.URL.Query(); !reflect.DeepEqual(got, want) {
				t.Errorf("unexpected query: %v, want %v", got, want)
			}

			if r.Header.Get("X-Registry-Config") != "" {
				t.Error("unexpected registry authentication header")
			}

			_, _ = io.Copy(io.Discard, r.Body)

			writeBuildTestSuccess(w)
		},
	)

	stream, err := cli.BuildImage(
		context.Background(),
		bytes.NewReader(newBuildTestContext(t)),
		image.BuildOptions{},
	)
	if err != nil {
		t.Fatalf("build image: %v", err)
	}

	completeBuildTest(t, stream)
}

func TestBuildImageOptions(t *testing.T) {
	enabled := true
	disabled := false

	opts := image.BuildOptions{
		Containerfile: "build/Containerfile",
		Tags: []string{
			"localhost/podkit:v1",
			"localhost/podkit:latest",
		},
		BuildArgs: map[string]string{
			"APP_VERSION": "1.2.3",
			"APP_NAME":    "Podkit & Go",
		},
		Labels: map[string]string{
			"io.podkit.test": "true",
			"description":    "Build test + special chars",
		},
		Target:      "runtime",
		NoCache:     &disabled,
		Layers:      &enabled,
		Remove:      &enabled,
		ForceRemove: &disabled,
		PullPolicy:  image.PullPolicyMissing,
		Format:      image.BuildFormatDocker,
		Platform:    "linux/arm64",
		TLSVerify:   &disabled,
		Quiet:       &enabled,
	}

	cli := newBuildTestClient(t,
		func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()

			want := map[string]string{
				"dockerfile":   opts.Containerfile,
				"target":       opts.Target,
				"nocache":      "false",
				"layers":       "true",
				"rm":           "true",
				"forcerm":      "false",
				"pullpolicy":   string(opts.PullPolicy),
				"outputformat": string(opts.Format),
				"platform":     opts.Platform,
				"tlsVerify":    "false",
				"q":            "true",
			}

			for key, value := range want {
				if got := q.Get(key); got != value {
					t.Errorf("%s = %q, want %q", key, got, value)
				}
			}

			if !reflect.DeepEqual(q["t"], opts.Tags) {
				t.Errorf("unexpected tags: %v", q["t"])
			}

			var args map[string]string

			if err := json.Unmarshal(
				[]byte(q.Get("buildargs")),
				&args,
			); err != nil {
				t.Errorf("decode build arguments: %v", err)
			}

			if !reflect.DeepEqual(args, opts.BuildArgs) {
				t.Errorf("unexpected build arguments: %v", args)
			}

			var labels map[string]string

			if err := json.Unmarshal(
				[]byte(q.Get("labels")),
				&labels,
			); err != nil {
				t.Errorf("decode labels: %v", err)
			}

			if !reflect.DeepEqual(labels, opts.Labels) {
				t.Errorf("unexpected labels: %v", labels)
			}

			if len(q) != len(want)+3 {
				t.Errorf("unexpected query parameters: %v", q)
			}

			_, _ = io.Copy(io.Discard, r.Body)

			writeBuildTestSuccess(w)
		},
	)

	stream, err := cli.BuildImage(
		context.Background(),
		bytes.NewReader(newBuildTestContext(t)),
		opts,
	)
	if err != nil {
		t.Fatalf("build image: %v", err)
	}

	completeBuildTest(t, stream)
}

func TestBuildImageFormats(t *testing.T) {
	tests := []struct {
		name   string
		format image.BuildFormat
		want   image.BuildFormat
	}{
		{
			name: "default OCI",
			want: image.BuildFormatOCI,
		},
		{
			name:   "explicit OCI",
			format: image.BuildFormatOCI,
			want:   image.BuildFormatOCI,
		},
		{
			name:   "Docker",
			format: image.BuildFormatDocker,
			want:   image.BuildFormatDocker,
		},
		{
			name:   "custom format",
			format: "application/vnd.example.image+json",
			want:   "application/vnd.example.image+json",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cli := newBuildTestClient(t,
				func(w http.ResponseWriter, r *http.Request) {
					got := r.URL.Query().Get("outputformat")

					if got != string(tt.want) {
						t.Errorf("format = %q, want %q", got, tt.want)
					}

					_, _ = io.Copy(io.Discard, r.Body)

					writeBuildTestSuccess(w)
				},
			)

			opts := image.BuildOptions{
				Format: tt.format,
			}

			stream, err := cli.BuildImage(
				context.Background(),
				bytes.NewReader(newBuildTestContext(t)),
				opts,
			)
			if err != nil {
				t.Fatalf("build image: %v", err)
			}

			completeBuildTest(t, stream)

			if opts.Format != tt.format {
				t.Fatal("build options were modified")
			}
		})
	}
}

func TestBuildImageRegistryAuth(t *testing.T) {
	configs := registry.AuthConfigs{
		"ghcr.io": {
			Username: "podkit",
			Password: "test-token",
		},
		"127.0.0.1:5000": {
			Username: "local-user",
			Password: "local-password",
		},
	}

	cli := newBuildTestClient(t,
		func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("X-Registry-Config")

			if header == "" {
				t.Error("missing registry configuration header")
				w.WriteHeader(http.StatusBadRequest)
				return
			}

			if r.Header.Get("X-Registry-Auth") != "" {
				t.Error("unexpected single registry auth header")
			}

			data, err := base64.URLEncoding.DecodeString(header)
			if err != nil {
				t.Errorf("decode registry header: %v", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}

			var got registry.AuthConfigs

			if err := json.Unmarshal(data, &got); err != nil {
				t.Errorf("decode registry configs: %v", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}

			if !reflect.DeepEqual(got, configs) {
				t.Error("unexpected registry configurations")
			}

			_, _ = io.Copy(io.Discard, r.Body)

			writeBuildTestSuccess(w)
		},
	)

	stream, err := cli.BuildImage(
		context.Background(),
		bytes.NewReader(newBuildTestContext(t)),
		image.BuildOptions{
			AuthConfigs: configs,
		},
	)
	if err != nil {
		t.Fatalf("build image: %v", err)
	}

	completeBuildTest(t, stream)
}

func TestBuildImageNilContextReader(t *testing.T) {
	cli := newBuildTestClient(t,
		func(w http.ResponseWriter, r *http.Request) {
			t.Error("unexpected HTTP request")
			w.WriteHeader(http.StatusInternalServerError)
		},
	)

	stream, err := cli.BuildImage(
		context.Background(),
		nil,
		image.BuildOptions{},
	)

	if err == nil {
		t.Fatal("expected nil reader error")
	}

	if stream != nil {
		t.Fatal("expected nil build stream")
	}
}

func TestBuildImageContentLength(t *testing.T) {
	payload := newBuildTestContext(t)

	cli := newBuildTestClient(t,
		func(w http.ResponseWriter, r *http.Request) {
			if r.ContentLength != int64(len(payload)) {
				t.Errorf(
					"content length = %d, want %d",
					r.ContentLength,
					len(payload),
				)
			}

			if len(r.TransferEncoding) != 0 {
				t.Errorf(
					"unexpected transfer encoding: %v",
					r.TransferEncoding,
				)
			}

			_, _ = io.Copy(io.Discard, r.Body)

			writeBuildTestSuccess(w)
		},
	)

	stream, err := cli.BuildImage(
		context.Background(),
		bytes.NewReader(payload),
		image.BuildOptions{},
	)
	if err != nil {
		t.Fatalf("build image: %v", err)
	}

	completeBuildTest(t, stream)
}

func TestBuildImageChunkedTransfer(t *testing.T) {
	payload := newBuildTestContext(t)

	cli := newBuildTestClient(t,
		func(w http.ResponseWriter, r *http.Request) {
			if r.ContentLength != -1 {
				t.Errorf(
					"unexpected content length: %d",
					r.ContentLength,
				)
			}

			if !reflect.DeepEqual(
				r.TransferEncoding,
				[]string{"chunked"},
			) {
				t.Errorf(
					"unexpected transfer encoding: %v",
					r.TransferEncoding,
				)
			}

			body, err := io.ReadAll(r.Body)
			if err != nil {
				t.Errorf("read request body: %v", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}

			if !bytes.Equal(body, payload) {
				t.Error("streamed context differs from source")
			}

			writeBuildTestSuccess(w)
		},
	)

	reader, writer := io.Pipe()
	defer reader.Close()
	defer writer.Close()

	writeErr := make(chan error, 1)

	go func() {
		_, err := writer.Write(payload)
		_ = writer.CloseWithError(err)
		writeErr <- err
	}()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	stream, err := cli.BuildImage(
		ctx,
		reader,
		image.BuildOptions{},
	)
	if err != nil {
		t.Fatalf("build image: %v", err)
	}

	completeBuildTest(t, stream)

	select {
	case err := <-writeErr:
		if err != nil {
			t.Fatalf("write build context: %v", err)
		}
	case <-ctx.Done():
		t.Fatal("build context writer did not finish")
	}
}

type buildTestReadCloser struct {
	io.Reader
	closed chan struct{}
}

func (r *buildTestReadCloser) Close() error {
	close(r.closed)
	return nil
}

func TestBuildImageReaderOwnership(t *testing.T) {
	cli := newBuildTestClient(t,
		func(w http.ResponseWriter, r *http.Request) {
			_, _ = io.Copy(io.Discard, r.Body)

			writeBuildTestSuccess(w)
		},
	)

	reader := &buildTestReadCloser{
		Reader: bytes.NewReader(newBuildTestContext(t)),
		closed: make(chan struct{}),
	}

	stream, err := cli.BuildImage(
		context.Background(),
		reader,
		image.BuildOptions{},
	)
	if err != nil {
		t.Fatalf("build image: %v", err)
	}

	completeBuildTest(t, stream)

	select {
	case <-reader.closed:
	case <-time.After(5 * time.Second):
		t.Fatal("HTTP transport did not close request body")
	}
}

func TestBuildImageHTTPError(t *testing.T) {
	cli := newBuildTestClient(t,
		func(w http.ResponseWriter, r *http.Request) {
			_, _ = io.Copy(io.Discard, r.Body)

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)

			_, _ = io.WriteString(w,
				`{"cause":"unexpected EOF","message":"unpacking failed","response":500}`,
			)
		},
	)

	stream, err := cli.BuildImage(
		context.Background(),
		strings.NewReader("invalid TAR"),
		image.BuildOptions{},
	)

	if err == nil {
		t.Fatal("expected HTTP error")
	}

	if stream != nil {
		t.Fatal("expected nil build stream")
	}

	if !errdefs.IsSystem(err) {
		t.Fatalf("expected system error, got %v", err)
	}

	if !strings.Contains(err.Error(), "unpacking failed") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestBuildImageStreamError(t *testing.T) {
	cli := newBuildTestClient(t,
		func(w http.ResponseWriter, r *http.Request) {
			_, _ = io.Copy(io.Discard, r.Body)

			w.Header().Set("Content-Type", "application/json")

			_, _ = io.WriteString(w,
				`{"stream":"STEP 1/2: FROM busybox\n"}`+"\n"+
					`{"error":"exit status 42"}`+"\n",
			)
		},
	)

	stream, err := cli.BuildImage(
		context.Background(),
		bytes.NewReader(newBuildTestContext(t)),
		image.BuildOptions{},
	)
	if err != nil {
		t.Fatalf("build image request: %v", err)
	}
	defer stream.Close()

	if _, err := stream.Next(); err != nil {
		t.Fatalf("read progress: %v", err)
	}

	_, err = stream.Next()

	var buildErr *client.BuildError

	if !errors.As(err, &buildErr) {
		t.Fatalf("expected BuildError, got %v", err)
	}

	if buildErr.Message != "exit status 42" {
		t.Fatalf("unexpected build error: %v", buildErr)
	}

	if stream.ImageID() != "" {
		t.Fatal("failed build exposed an image ID")
	}
}

func TestBuildImageCanceledContext(t *testing.T) {
	cli := newBuildTestClient(t,
		func(w http.ResponseWriter, r *http.Request) {
			t.Error("unexpected HTTP request")
			w.WriteHeader(http.StatusInternalServerError)
		},
	)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	stream, err := cli.BuildImage(
		ctx,
		bytes.NewReader(newBuildTestContext(t)),
		image.BuildOptions{},
	)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context cancellation, got %v", err)
	}

	if stream != nil {
		t.Fatal("expected nil build stream")
	}
}

func TestBuildImageStreamCancellation(t *testing.T) {
	serverCanceled := make(chan struct{})
	release := make(chan struct{})

	cli := newBuildTestClient(t,
		func(w http.ResponseWriter, r *http.Request) {
			_, _ = io.Copy(io.Discard, r.Body)

			w.Header().Set("Content-Type", "application/json")

			_, _ = io.WriteString(w,
				`{"stream":"Build started\n"}`+"\n",
			)

			w.(http.Flusher).Flush()

			select {
			case <-r.Context().Done():
				close(serverCanceled)
			case <-release:
			}
		},
	)
	defer close(release)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	stream, err := cli.BuildImage(
		ctx,
		bytes.NewReader(newBuildTestContext(t)),
		image.BuildOptions{},
	)
	if err != nil {
		t.Fatalf("build image: %v", err)
	}
	defer stream.Close()

	report, err := stream.Next()
	if err != nil {
		t.Fatalf("read initial report: %v", err)
	}

	if report.Stream != "Build started\n" {
		t.Fatalf("unexpected report: %q", report.Stream)
	}

	cancel()

	_, err = stream.Next()

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation error, got %v", err)
	}

	if stream.ImageID() != "" {
		t.Fatal("canceled build exposed an image ID")
	}

	select {
	case <-serverCanceled:
	case <-time.After(5 * time.Second):
		t.Fatal("server did not observe cancellation")
	}
}

func TestBuildImageReaderError(t *testing.T) {
	expected := errors.New("build context read failure")

	cli := newBuildTestClient(t,
		func(w http.ResponseWriter, r *http.Request) {
			_, _ = io.Copy(io.Discard, r.Body)
		},
	)

	stream, err := cli.BuildImage(
		context.Background(),
		iotest.ErrReader(expected),
		image.BuildOptions{},
	)

	if !errors.Is(err, expected) {
		t.Fatalf("expected reader error, got %v", err)
	}

	if stream != nil {
		t.Fatal("expected nil build stream")
	}
}
