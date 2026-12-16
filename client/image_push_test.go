package client

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	"github.com/dbuettgen/podkit/api/types/image"
	"github.com/dbuettgen/podkit/api/types/registry"
)

func TestPushImageInvalidArguments(t *testing.T) {
	tests := []struct {
		name        string
		source      string
		destination string
		opts        image.PushOptions
	}{
		{
			name:        "empty source",
			destination: "localhost:5000/test:latest",
		},
		{
			name:        "whitespace source",
			source:      "   ",
			destination: "localhost:5000/test:latest",
		},
		{
			name:   "empty destination",
			source: "busybox:1.37",
		},
		{
			name:        "whitespace destination",
			source:      "busybox:1.37",
			destination: "   ",
		},
		{
			name:        "negative retry delay",
			source:      "busybox:1.37",
			destination: "localhost:5000/test:latest",
			opts: image.PushOptions{
				RetryDelay: -time.Second,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &Client{}

			stream, err := c.PushImage(
				context.Background(),
				tt.source,
				tt.destination,
				tt.opts,
			)

			if err == nil {
				t.Fatal("expected validation error")
			}

			if stream != nil {
				t.Fatal("expected nil stream")
			}
		})
	}
}

func TestPushImageRequest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				t.Errorf("method = %q", r.Method)
			}

			wantPath := "/v6.2.1/libpod/images/" +
				"docker.io%2Flibrary%2Fbusybox:1.37/push"

			if r.URL.EscapedPath() != wantPath {
				t.Errorf(
					"path = %q, want %q",
					r.URL.EscapedPath(),
					wantPath,
				)
			}

			q := r.URL.Query()

			want := map[string][]string{
				"destination": {
					"127.0.0.1:5000/podkit/busybox:latest",
				},
				"quiet": {"false"},
			}

			if !reflect.DeepEqual(
				map[string][]string(q),
				want,
			) {
				t.Errorf("query = %v, want %v", q, want)
			}

			if got := r.Header.Get("Accept"); got != "application/json" {
				t.Errorf("Accept = %q", got)
			}

			if got := r.Header.Get("X-Registry-Auth"); got != "" {
				t.Error("unexpected registry authentication")
			}

			body, err := io.ReadAll(r.Body)
			if err != nil {
				t.Error(err)
			}

			if len(body) != 0 {
				t.Errorf("unexpected request body: %q", body)
			}

			w.Header().Set("Content-Type", "application/json")

			_, _ = io.WriteString(
				w,
				`{"stream":"Copying blob\n"}`+"\n"+
					`{"manifestdigest":"`+testPushDigest+`"}`,
			)
		},
	))
	defer server.Close()

	c := newPushTestClient(t, server.URL)

	stream, err := c.PushImage(
		context.Background(),
		"docker.io/library/busybox:1.37",
		"127.0.0.1:5000/podkit/busybox:latest",
		image.PushOptions{},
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
		t.Errorf("unexpected report: %+v", report)
	}

	assertPushCompletion(t, stream)
}

func TestPushImageOptions(t *testing.T) {
	level := 0
	disabled := false
	enabled := true
	retry := uint64(0)

	auth := &registry.AuthConfig{
		Username:      "podkit",
		Password:      "test-password",
		ServerAddress: "127.0.0.1:5000",
	}

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			want := map[string][]string{
				"destination": {
					"127.0.0.1:5000/podkit/test:latest",
				},
				"format":                 {"oci"},
				"compressionFormat":      {"zstd"},
				"compressionLevel":       {"0"},
				"forceCompressionFormat": {"true"},
				"removeSignatures":       {"false"},
				"tlsVerify":              {"false"},
				"retry":                  {"0"},
				"retryDelay":             {"2s"},
				"quiet":                  {"false"},
			}

			got := map[string][]string(r.URL.Query())

			if !reflect.DeepEqual(got, want) {
				t.Errorf("query = %v, want %v", got, want)
			}

			header := r.Header.Get("X-Registry-Auth")

			if header == "" {
				t.Error("missing registry authentication")
				w.WriteHeader(http.StatusBadRequest)
				return
			}

			data, err := base64.URLEncoding.DecodeString(header)
			if err != nil {
				t.Error(err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}

			var decoded registry.AuthConfig

			if err := json.Unmarshal(data, &decoded); err != nil {
				t.Error(err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}

			if !reflect.DeepEqual(decoded, *auth) {
				t.Error("unexpected registry authentication")
			}

			_, _ = io.WriteString(
				w,
				`{"manifestdigest":"`+testPushDigest+`"}`,
			)
		},
	))
	defer server.Close()

	c := newPushTestClient(t, server.URL)

	stream, err := c.PushImage(
		context.Background(),
		"busybox:1.37",
		"127.0.0.1:5000/podkit/test:latest",
		image.PushOptions{
			Auth:                   auth,
			Format:                 image.ManifestFormatOCI,
			CompressionFormat:      image.CompressionFormatZstd,
			CompressionLevel:       &level,
			ForceCompressionFormat: &enabled,
			RemoveSignatures:       &disabled,
			TLSVerify:              &disabled,
			Retry:                  &retry,
			RetryDelay:             2 * time.Second,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()

	assertPushCompletion(t, stream)
}

func TestPushImageReferences(t *testing.T) {
	tests := []struct {
		name        string
		source      string
		destination string
	}{
		{
			name:        "short name",
			source:      "busybox",
			destination: "localhost:5000/test:latest",
		},
		{
			name:        "tagged name",
			source:      "busybox:1.37",
			destination: "localhost:5000/test:1.37",
		},
		{
			name:        "qualified name",
			source:      "docker.io/library/busybox:1.37",
			destination: "localhost:5000/podkit/test:latest",
		},
		{
			name:        "registry port",
			source:      "localhost:5000/test:latest",
			destination: "localhost:5001/test:latest",
		},
		{
			name:        "short ID",
			source:      "6829467b9c16",
			destination: "localhost:5000/test:latest",
		},
		{
			name:        "full ID",
			source:      "6829467b9c16a1c6e24da47133fdfd63f0a297a39d39e3d642c3454b2d03ceb2",
			destination: "localhost:5000/test:latest",
		},
		{
			name:        "digest reference",
			source:      "docker.io/library/busybox@" + testPushDigest,
			destination: "localhost:5000/test:latest",
		},
		{
			name:        "transport destination",
			source:      "busybox:1.37",
			destination: "docker://localhost:5000/test:latest",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					wantPath := "/v6.2.1/libpod/images/" +
						tt.source + "/push"

					if r.URL.Path != wantPath {
						t.Errorf(
							"path = %q, want %q",
							r.URL.Path,
							wantPath,
						)
					}

					if got := r.URL.Query().Get("destination"); got != tt.destination {
						t.Errorf(
							"destination = %q, want %q",
							got,
							tt.destination,
						)
					}

					_, _ = io.WriteString(
						w,
						`{"manifestdigest":"`+testPushDigest+`"}`,
					)
				},
			))
			defer server.Close()

			c := newPushTestClient(t, server.URL)

			stream, err := c.PushImage(
				context.Background(),
				tt.source,
				tt.destination,
				image.PushOptions{},
			)
			if err != nil {
				t.Fatal(err)
			}
			defer stream.Close()

			assertPushCompletion(t, stream)
		})
	}
}

func TestPushImageHTTPErrors(t *testing.T) {
	tests := []struct {
		name   string
		status int
	}{
		{"bad request", http.StatusBadRequest},
		{"unauthorized", http.StatusUnauthorized},
		{"forbidden", http.StatusForbidden},
		{"not found", http.StatusNotFound},
		{"conflict", http.StatusConflict},
		{"internal server error", http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set(
						"Content-Type",
						"application/json",
					)

					w.WriteHeader(tt.status)

					_, _ = io.WriteString(
						w,
						`{"message":"push request failed"}`,
					)
				},
			))
			defer server.Close()

			c := newPushTestClient(t, server.URL)

			stream, err := c.PushImage(
				context.Background(),
				"busybox:1.37",
				"localhost:5000/test:latest",
				image.PushOptions{},
			)

			if stream != nil {
				t.Fatal("expected nil stream")
			}

			var apiErr *APIError

			if !errors.As(err, &apiErr) {
				t.Fatalf("expected APIError, got %v", err)
			}

			if apiErr.StatusCode != tt.status {
				t.Errorf(
					"status = %d, want %d",
					apiErr.StatusCode,
					tt.status,
				)
			}
		})
	}
}

func TestPushImageStreamError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)

			_, _ = io.WriteString(
				w,
				`{"stream":"Copying blob\n"}`+"\n"+
					`{"error":"authentication required"}`,
			)
		},
	))
	defer server.Close()

	c := newPushTestClient(t, server.URL)

	stream, err := c.PushImage(
		context.Background(),
		"busybox:1.37",
		"localhost:5000/test:latest",
		image.PushOptions{},
	)
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()

	if _, err := stream.Next(); err != nil {
		t.Fatal(err)
	}

	report, err := stream.Next()

	var pushErr *PushError

	if !errors.As(err, &pushErr) {
		t.Fatalf("expected PushError, got %v", err)
	}

	if report.Error != "authentication required" {
		t.Errorf("unexpected report: %+v", report)
	}

	var apiErr *APIError

	if errors.As(err, &apiErr) {
		t.Error("stream error must not be an HTTP API error")
	}
}

func TestPushImageCanceledContext(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			t.Error("unexpected HTTP request")
		},
	))
	defer server.Close()

	c := newPushTestClient(t, server.URL)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	stream, err := c.PushImage(
		ctx,
		"busybox:1.37",
		"localhost:5000/test:latest",
		image.PushOptions{},
	)

	if stream != nil {
		t.Fatal("expected nil stream")
	}

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context cancellation, got %v", err)
	}
}

func TestPushImageIncrementalStreaming(t *testing.T) {
	release := make(chan struct{})

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			_, _ = io.WriteString(
				w,
				`{"stream":"Copying blob\n"}`+"\n",
			)

			w.(http.Flusher).Flush()

			select {
			case <-release:
			case <-r.Context().Done():
				return
			}

			_, _ = io.WriteString(
				w,
				`{"manifestdigest":"`+testPushDigest+`"}`,
			)
		},
	))
	defer server.Close()

	c := newPushTestClient(t, server.URL)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	stream, err := c.PushImage(
		ctx,
		"busybox:1.37",
		"localhost:5000/test:latest",
		image.PushOptions{},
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
		t.Errorf("unexpected report: %+v", report)
	}

	close(release)

	assertPushCompletion(t, stream)
}

func TestPushImageStreamCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			_, _ = io.WriteString(
				w,
				`{"stream":"Copying blob\n"}`+"\n",
			)

			w.(http.Flusher).Flush()

			<-r.Context().Done()
		},
	))
	defer server.Close()

	c := newPushTestClient(t, server.URL)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	stream, err := c.PushImage(
		ctx,
		"busybox:1.37",
		"localhost:5000/test:latest",
		image.PushOptions{},
	)
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()

	if _, err := stream.Next(); err != nil {
		t.Fatal(err)
	}

	cancel()

	_, err = stream.Next()

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context cancellation, got %v", err)
	}
}

func newPushTestClient(t *testing.T, host string) *Client {
	t.Helper()

	c, err := New(
		WithHost(host),
		WithVersion("6.2.1"),
	)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		c.Close()
	})

	return c
}

func assertPushCompletion(t *testing.T, stream *PushStream) {
	t.Helper()

	report, err := stream.Next()
	if err != nil {
		t.Fatal(err)
	}

	if report.ManifestDigest != testPushDigest {
		t.Errorf(
			"digest = %q, want %q",
			report.ManifestDigest,
			testPushDigest,
		)
	}

	_, err = stream.Next()

	if !errors.Is(err, io.EOF) {
		t.Fatalf("expected EOF, got %v", err)
	}
}
