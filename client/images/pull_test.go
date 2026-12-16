package images_test

import (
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
	"testing"
	"time"

	"github.com/dbuettgen/podkit/api/types/image"
	"github.com/dbuettgen/podkit/api/types/registry"
	"github.com/dbuettgen/podkit/errdefs"

	"github.com/dbuettgen/podkit/client"
)

func TestPullImage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				t.Errorf("method = %q, want POST", r.Method)
			}

			wantPath := "/v5.0.0/libpod/images/pull"

			if r.URL.Path != wantPath {
				t.Errorf("path = %q, want %q", r.URL.Path, wantPath)
			}

			wantQuery := url.Values{
				"reference": {"docker.io/library/alpine:latest"},
				"allTags":   {"false"},
				"quiet":     {"false"},
			}

			if !reflect.DeepEqual(r.URL.Query(), wantQuery) {
				t.Errorf("unexpected query: %v", r.URL.Query())
			}

			if r.Header.Get("X-Registry-Auth") != "" {
				t.Error("unexpected registry authentication")
			}

			if r.Header.Get("Accept") != "application/json" {
				t.Error("unexpected Accept header")
			}

			body, err := io.ReadAll(r.Body)
			if err != nil {
				t.Error(err)
			}

			if len(body) != 0 {
				t.Error("expected empty request body")
			}

			w.Header().Set("Content-Type", "application/json")

			fmt.Fprintln(w, `{"stream":"Copying blob\n"}`)
			fmt.Fprintln(w, `{"images":["image123"],"id":"image123"}`)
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

	stream, err := c.PullImage(
		context.Background(),
		"docker.io/library/alpine:latest",
		image.PullOptions{},
	)
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()

	report, err := stream.Next()
	if err != nil {
		t.Fatal(err)
	}

	if report.Stream != "Copying blob\n" {
		t.Errorf("unexpected stream output: %q", report.Stream)
	}

	report, err = stream.Next()
	if err != nil {
		t.Fatal(err)
	}

	if report.ID != "image123" {
		t.Errorf("unexpected image ID: %q", report.ID)
	}

	if !reflect.DeepEqual(report.Images, []string{"image123"}) {
		t.Errorf("unexpected images: %v", report.Images)
	}

	if _, err := stream.Next(); !errors.Is(err, io.EOF) {
		t.Errorf("error = %v, want EOF", err)
	}
}

func TestPullImageOptions(t *testing.T) {
	tlsVerify := false
	retry := uint64(0)

	auth := registry.AuthConfig{
		Username:      "deployment",
		Password:      "example-token",
		ServerAddress: "localhost:5000",
	}

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			want := url.Values{
				"reference":  {"localhost:5000/team/app:latest"},
				"policy":     {"missing"},
				"arch":       {"arm64"},
				"os":         {"linux"},
				"variant":    {"v8"},
				"allTags":    {"true"},
				"tlsVerify":  {"false"},
				"retry":      {"0"},
				"retryDelay": {"5s"},
				"quiet":      {"false"},
			}

			if !reflect.DeepEqual(r.URL.Query(), want) {
				t.Errorf("unexpected query: %v", r.URL.Query())
			}

			encoded := r.Header.Get("X-Registry-Auth")

			if encoded == "" {
				t.Error("missing registry authentication header")
				w.WriteHeader(http.StatusBadRequest)
				return
			}

			data, err := base64.URLEncoding.DecodeString(encoded)
			if err != nil {
				t.Error("invalid registry authentication encoding")
				w.WriteHeader(http.StatusBadRequest)
				return
			}

			var got registry.AuthConfig

			if err := json.Unmarshal(data, &got); err != nil {
				t.Error("invalid registry authentication JSON")
				w.WriteHeader(http.StatusBadRequest)
				return
			}

			if got != auth {
				t.Error("registry authentication mismatch")
			}

			fmt.Fprintln(w, `{"images":["image123"]}`)
		},
	))
	defer server.Close()

	c, err := client.New(client.WithHost(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	stream, err := c.PullImage(
		context.Background(),
		"localhost:5000/team/app:latest",
		image.PullOptions{
			Auth:         &auth,
			Policy:       image.PullPolicyMissing,
			Architecture: "arm64",
			OS:           "linux",
			Variant:      "v8",
			AllTags:      true,
			TLSVerify:    &tlsVerify,
			Retry:        &retry,
			RetryDelay:   5 * time.Second,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()

	if _, err := stream.Next(); err != nil {
		t.Fatal(err)
	}

	if _, err := stream.Next(); !errors.Is(err, io.EOF) {
		t.Errorf("error = %v, want EOF", err)
	}
}

func TestPullImageReferences(t *testing.T) {
	references := []string{
		"alpine:latest",
		"docker.io/library/alpine:latest",
		"localhost:5000/team/app:latest",
		"docker.io/library/alpine@sha256:abc123",
	}

	for _, reference := range references {
		t.Run(reference, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					if got := r.URL.Query().Get("reference"); got != reference {
						t.Errorf("reference = %q, want %q", got, reference)
					}

					fmt.Fprintln(w, `{"images":["image123"]}`)
				},
			))
			defer server.Close()

			c, err := client.New(client.WithHost(server.URL))
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()

			stream, err := c.PullImage(
				context.Background(),
				reference,
				image.PullOptions{},
			)
			if err != nil {
				t.Fatal(err)
			}
			defer stream.Close()

			if _, err := stream.Next(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestPullImageAPIErrors(t *testing.T) {
	tests := []struct {
		name   string
		status int
		check  func(error) bool
	}{
		{
			name:   "invalid parameter",
			status: http.StatusBadRequest,
			check:  errdefs.IsInvalidParameter,
		},
		{
			name:   "unauthorized",
			status: http.StatusUnauthorized,
			check:  errdefs.IsUnauthorized,
		},
		{
			name:   "forbidden",
			status: http.StatusForbidden,
			check:  errdefs.IsForbidden,
		},
		{
			name:   "not found",
			status: http.StatusNotFound,
			check:  errdefs.IsNotFound,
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
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(tt.status)

					fmt.Fprintf(w, `{"message":%q}`, tt.name)
				},
			))
			defer server.Close()

			c, err := client.New(client.WithHost(server.URL))
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()

			stream, err := c.PullImage(
				context.Background(),
				"alpine:latest",
				image.PullOptions{},
			)

			if !tt.check(err) {
				t.Errorf("unexpected error: %v", err)
			}

			if stream != nil {
				stream.Close()
				t.Error("expected nil stream on API error")
			}
		})
	}
}

func TestPullImageInvalidOptions(t *testing.T) {
	tests := []struct {
		name      string
		reference string
		opts      image.PullOptions
	}{
		{
			name: "empty reference",
		},
		{
			name:      "whitespace reference",
			reference: "   ",
		},
		{
			name:      "negative retry delay",
			reference: "alpine:latest",
			opts: image.PullOptions{
				RetryDelay: -time.Second,
			},
		},
	}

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

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stream, err := c.PullImage(
				context.Background(),
				tt.reference,
				tt.opts,
			)

			if err == nil {
				t.Error("expected validation error")
			}

			if stream != nil {
				stream.Close()
				t.Error("expected nil stream")
			}
		})
	}
}

func TestPullImageCanceled(t *testing.T) {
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

	stream, err := c.PullImage(
		ctx,
		"alpine:latest",
		image.PullOptions{},
	)

	if !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want context.Canceled", err)
	}

	if stream != nil {
		stream.Close()
		t.Error("expected nil stream")
	}
}

func TestPullImageStreaming(t *testing.T) {
	release := make(chan struct{})

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			fmt.Fprintln(w, `{"stream":"Copying blob\n"}`)
			w.(http.Flusher).Flush()

			select {
			case <-release:
			case <-r.Context().Done():
				return
			}

			fmt.Fprintln(w, `{"images":["image123"]}`)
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

	stream, err := c.PullImage(
		ctx,
		"alpine:latest",
		image.PullOptions{},
	)
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()

	report, err := stream.Next()
	if err != nil {
		t.Fatal(err)
	}

	if report.Stream != "Copying blob\n" {
		t.Error("unexpected progress report")
	}

	close(release)

	report, err = stream.Next()
	if err != nil {
		t.Fatal(err)
	}

	if len(report.Images) != 1 || report.Images[0] != "image123" {
		t.Errorf("unexpected pull result: %v", report.Images)
	}

	if _, err := stream.Next(); !errors.Is(err, io.EOF) {
		t.Errorf("error = %v, want EOF", err)
	}
}

func TestPullImageStreamCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			fmt.Fprintln(w, `{"stream":"Copying blob\n"}`)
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

	stream, err := c.PullImage(
		ctx,
		"alpine:latest",
		image.PullOptions{},
	)
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()

	if _, err := stream.Next(); err != nil {
		t.Fatal(err)
	}

	cancel()

	if _, err := stream.Next(); !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want context.Canceled", err)
	}
}
