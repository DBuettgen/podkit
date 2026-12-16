package images_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/dbuettgen/podkit/api/types/image"
	"github.com/dbuettgen/podkit/errdefs"

	"github.com/dbuettgen/podkit/client"
)

func TestRemoveImage(t *testing.T) {
	enabled := true
	disabled := false

	tests := []struct {
		name  string
		opts  image.RemoveOptions
		query string
	}{
		{
			name: "default options",
		},
		{
			name:  "force enabled",
			opts:  image.RemoveOptions{Force: &enabled},
			query: "force=true",
		},
		{
			name:  "force disabled",
			opts:  image.RemoveOptions{Force: &disabled},
			query: "force=false",
		},
		{
			name:  "ignore enabled",
			opts:  image.RemoveOptions{Ignore: &enabled},
			query: "ignore=true",
		},
		{
			name:  "ignore disabled",
			opts:  image.RemoveOptions{Ignore: &disabled},
			query: "ignore=false",
		},
		{
			name:  "lookup manifest enabled",
			opts:  image.RemoveOptions{LookupManifest: &enabled},
			query: "lookupManifest=true",
		},
		{
			name:  "lookup manifest disabled",
			opts:  image.RemoveOptions{LookupManifest: &disabled},
			query: "lookupManifest=false",
		},
		{
			name: "all enabled",
			opts: image.RemoveOptions{
				Force:          &enabled,
				Ignore:         &enabled,
				LookupManifest: &enabled,
			},
			query: "force=true&ignore=true&lookupManifest=true",
		},
		{
			name: "all disabled",
			opts: image.RemoveOptions{
				Force:          &disabled,
				Ignore:         &disabled,
				LookupManifest: &disabled,
			},
			query: "force=false&ignore=false&lookupManifest=false",
		},
		{
			name: "mixed options",
			opts: image.RemoveOptions{
				Force:          &disabled,
				Ignore:         &enabled,
				LookupManifest: &disabled,
			},
			query: "force=false&ignore=true&lookupManifest=false",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var requests atomic.Int32

			server := httptest.NewServer(http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					requests.Add(1)

					if r.Method != http.MethodDelete {
						t.Errorf("method = %q, want DELETE", r.Method)
					}

					wantPath := "/v5.0.0/libpod/images/localhost%2Fapp:latest"

					if got := r.URL.EscapedPath(); got != wantPath {
						t.Errorf("path = %q, want %q", got, wantPath)
					}

					if r.URL.RawQuery != tt.query {
						t.Errorf("query = %q, want %q", r.URL.RawQuery, tt.query)
					}

					if got := r.Header.Get("Accept"); got != "application/json" {
						t.Errorf("Accept = %q, want application/json", got)
					}

					if got := r.Header.Get("Content-Type"); got != "" {
						t.Errorf("unexpected Content-Type: %q", got)
					}

					body, err := io.ReadAll(r.Body)
					if err != nil {
						t.Errorf("read request body: %v", err)
					}

					if len(body) != 0 {
						t.Errorf("unexpected request body: %q", body)
					}

					w.Header().Set("Content-Type", "application/json")

					fmt.Fprint(w, `{
						"Deleted":["abc123"],
						"Untagged":["localhost/app:latest"],
						"ExitCode":0,
						"Errors":[]
					}`)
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

			report, err := c.RemoveImage(
				context.Background(),
				"localhost/app:latest",
				tt.opts,
			)
			if err != nil {
				t.Fatal(err)
			}

			want := image.RemoveReport{
				Deleted:  []string{"abc123"},
				Untagged: []string{"localhost/app:latest"},
				Errors:   []string{},
			}

			if !reflect.DeepEqual(report, want) {
				t.Errorf("report = %#v, want %#v", report, want)
			}

			if got := requests.Load(); got != 1 {
				t.Errorf("requests = %d, want 1", got)
			}
		})
	}
}

func TestRemoveImageReferences(t *testing.T) {
	tests := []struct {
		name      string
		reference string
		wantPath  string
	}{
		{
			name:      "short name",
			reference: "nginx:alpine",
			wantPath:  "nginx:alpine",
		},
		{
			name:      "qualified name",
			reference: "docker.io/library/nginx:alpine",
			wantPath:  "docker.io%2Flibrary%2Fnginx:alpine",
		},
		{
			name:      "short ID",
			reference: "abc123",
			wantPath:  "abc123",
		},
		{
			name:      "full ID",
			reference: strings.Repeat("0123456789abcdef", 4),
			wantPath:  strings.Repeat("0123456789abcdef", 4),
		},
		{
			name:      "registry port",
			reference: "localhost:5000/team/app:latest",
			wantPath:  "localhost:5000%2Fteam%2Fapp:latest",
		},
		{
			name:      "digest reference",
			reference: "docker.io/library/nginx@sha256:abc123",
			wantPath:  "docker.io%2Flibrary%2Fnginx@sha256:abc123",
		},
		{
			name:      "digest ID",
			reference: "sha256:abc123",
			wantPath:  "sha256:abc123",
		},
		{
			name:      "dot segment",
			reference: ".",
			wantPath:  "%2E",
		},
		{
			name:      "parent segment",
			reference: "..",
			wantPath:  "%2E%2E",
		},
		{
			name:      "reserved characters",
			reference: "app?tag#value",
			wantPath:  "app%3Ftag%23value",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					want := "/v6.2.1/libpod/images/" + tt.wantPath

					if got := r.URL.EscapedPath(); got != want {
						t.Errorf("path = %q, want %q", got, want)
					}

					if r.URL.RawQuery != "" {
						t.Errorf("unexpected query: %q", r.URL.RawQuery)
					}

					fmt.Fprint(w, `{"ExitCode":0,"Errors":[]}`)
				},
			))
			defer server.Close()

			c, err := client.New(
				client.WithHost(server.URL),
				client.WithVersion("6.2.1"),
			)
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()

			_, err = c.RemoveImage(
				context.Background(),
				tt.reference,
				image.RemoveOptions{},
			)
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestRemoveImageReports(t *testing.T) {
	tests := []struct {
		name string
		body string
		want image.RemoveReport
	}{
		{
			name: "untagged only",
			body: `{"Untagged":["app:latest"],"ExitCode":0,"Errors":[]}`,
			want: image.RemoveReport{
				Untagged: []string{"app:latest"},
				Errors:   []string{},
			},
		},
		{
			name: "ignored missing image",
			body: `{"ExitCode":0,"Errors":[]}`,
			want: image.RemoveReport{
				Errors: []string{},
			},
		},
		{
			name: "incomplete deleted report",
			body: `{"Deleted":["parent123"],"ExitCode":0,"Errors":[]}`,
			want: image.RemoveReport{
				Deleted: []string{"parent123"},
				Errors:  []string{},
			},
		},
		{
			name: "null fields",
			body: `{"Deleted":null,"Untagged":null,"Errors":null}`,
			want: image.RemoveReport{},
		},
		{
			name: "empty fields",
			body: `{"Deleted":[],"Untagged":[],"Errors":[]}`,
			want: image.RemoveReport{
				Deleted:  []string{},
				Untagged: []string{},
				Errors:   []string{},
			},
		},
		{
			name: "reported errors preserved",
			body: `{
				"Deleted":["abc123"],
				"ExitCode":2,
				"Errors":["removal failed"]
			}`,
			want: image.RemoveReport{
				Deleted:  []string{"abc123"},
				ExitCode: 2,
				Errors:   []string{"removal failed"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var requests atomic.Int32

			server := httptest.NewServer(http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					requests.Add(1)
					fmt.Fprint(w, tt.body)
				},
			))
			defer server.Close()

			c, err := client.New(client.WithHost(server.URL))
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()

			report, err := c.RemoveImage(
				context.Background(),
				"app:latest",
				image.RemoveOptions{},
			)
			if err != nil {
				t.Fatal(err)
			}

			if !reflect.DeepEqual(report, tt.want) {
				t.Errorf("report = %#v, want %#v", report, tt.want)
			}

			if got := requests.Load(); got != 1 {
				t.Errorf("requests = %d, want 1", got)
			}
		})
	}
}

func TestRemoveImageAPIErrors(t *testing.T) {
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
			name:   "not found",
			status: http.StatusNotFound,
			check:  errdefs.IsNotFound,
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
			var requests atomic.Int32

			server := httptest.NewServer(http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					requests.Add(1)

					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(tt.status)

					fmt.Fprintf(w, `{
						"message":%q,
						"cause":"removal failed",
						"response":%d
					}`, tt.name, tt.status)
				},
			))
			defer server.Close()

			c, err := client.New(client.WithHost(server.URL))
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()

			report, err := c.RemoveImage(
				context.Background(),
				"app:latest",
				image.RemoveOptions{},
			)

			if !tt.check(err) {
				t.Errorf("unexpected error: %v", err)
			}

			var apiErr *client.APIError

			if !errors.As(err, &apiErr) {
				t.Fatalf("expected APIError, got %T", err)
			}

			if apiErr.StatusCode != tt.status {
				t.Errorf("status = %d, want %d", apiErr.StatusCode, tt.status)
			}

			if apiErr.Message != tt.name {
				t.Errorf("message = %q, want %q", apiErr.Message, tt.name)
			}

			if apiErr.Cause != "removal failed" {
				t.Errorf("unexpected cause: %q", apiErr.Cause)
			}

			if !reflect.DeepEqual(report, image.RemoveReport{}) {
				t.Errorf("expected zero report: %#v", report)
			}

			if got := requests.Load(); got != 1 {
				t.Errorf("requests = %d, want 1", got)
			}
		})
	}
}

func TestRemoveImageInvalidJSON(t *testing.T) {
	tests := []string{
		"",
		"invalid json",
		`{"Deleted":["abc123"]`,
		`[{"Deleted":["abc123"]}]`,
		`{"Deleted":"abc123"}`,
		`{"Untagged":[123]}`,
		`{"ExitCode":"invalid"}`,
		`{"Errors":[123]}`,
		`{"Deleted":["abc123"],"ExitCode":"invalid"}`,
	}

	for _, body := range tests {
		t.Run(body, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					fmt.Fprint(w, body)
				},
			))
			defer server.Close()

			c, err := client.New(client.WithHost(server.URL))
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()

			report, err := c.RemoveImage(
				context.Background(),
				"app:latest",
				image.RemoveOptions{},
			)

			if err == nil {
				t.Fatal("expected JSON decoding error")
			}

			if !reflect.DeepEqual(report, image.RemoveReport{}) {
				t.Errorf("expected zero report: %#v", report)
			}
		})
	}
}

func TestRemoveImageCanceled(t *testing.T) {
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

	report, err := c.RemoveImage(
		ctx,
		"app:latest",
		image.RemoveOptions{},
	)

	if !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want context.Canceled", err)
	}

	if !reflect.DeepEqual(report, image.RemoveReport{}) {
		t.Errorf("expected zero report: %#v", report)
	}
}

func TestRemoveImageTransportError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			t.Error("unexpected request")
		},
	))

	host := server.URL
	server.Close()

	c, err := client.New(client.WithHost(host))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	report, err := c.RemoveImage(
		context.Background(),
		"app:latest",
		image.RemoveOptions{},
	)

	if err == nil {
		t.Fatal("expected transport error")
	}

	var apiErr *client.APIError

	if errors.As(err, &apiErr) {
		t.Error("transport error must not be an APIError")
	}

	if !reflect.DeepEqual(report, image.RemoveReport{}) {
		t.Errorf("expected zero report: %#v", report)
	}
}
