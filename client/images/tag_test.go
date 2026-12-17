package images_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/dbuettgen/podkit/api/types/image"
	"github.com/dbuettgen/podkit/client"
)

func TestTagImage(t *testing.T) {
	tests := []struct {
		name      string
		source    string
		options   image.TagOptions
		wantQuery url.Values
		status    int
	}{
		{
			name:   "explicit tag",
			source: "localhost/myapp:latest",
			options: image.TagOptions{
				Repository: "localhost/myapp",
				Tag:        "v1.0.0",
			},
			wantQuery: url.Values{
				"repo": {"localhost/myapp"},
				"tag":  {"v1.0.0"},
			},
			status: http.StatusCreated,
		},
		{
			name:   "registry repository",
			source: "docker.io/library/busybox:1.37",
			options: image.TagOptions{
				Repository: "127.0.0.1:5000/project/busybox",
				Tag:        "stable",
			},
			wantQuery: url.Values{
				"repo": {"127.0.0.1:5000/project/busybox"},
				"tag":  {"stable"},
			},
			status: http.StatusCreated,
		},
		{
			name:   "image ID",
			source: strings.Repeat("a", 64),
			options: image.TagOptions{
				Repository: "localhost/myapp",
				Tag:        "stable",
			},
			wantQuery: url.Values{
				"repo": {"localhost/myapp"},
				"tag":  {"stable"},
			},
			status: http.StatusCreated,
		},
		{
			name:   "omitted tag",
			source: "localhost/myapp:latest",
			options: image.TagOptions{
				Repository: "localhost/myapp",
			},
			wantQuery: url.Values{
				"repo": {"localhost/myapp"},
			},
			status: http.StatusCreated,
		},
		{
			name:   "image not found",
			source: "missing",
			options: image.TagOptions{
				Repository: "localhost/myapp",
				Tag:        "stable",
			},
			wantQuery: url.Values{
				"repo": {"localhost/myapp"},
				"tag":  {"stable"},
			},
			status: http.StatusNotFound,
		},
		{
			name:      "bad request",
			source:    "localhost/myapp:latest",
			wantQuery: url.Values{},
			status:    http.StatusBadRequest,
		},
		{
			name:   "server error",
			source: "localhost/myapp:latest",
			options: image.TagOptions{
				Repository: "localhost/myapp",
				Tag:        "stable",
			},
			wantQuery: url.Values{
				"repo": {"localhost/myapp"},
				"tag":  {"stable"},
			},
			status: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					if r.Method != http.MethodPost {
						t.Errorf("unexpected method: %s", r.Method)
					}

					wantPath := "/libpod/images/" +
						url.PathEscape(tt.source) +
						"/tag"

					if !strings.HasSuffix(
						r.URL.EscapedPath(),
						wantPath,
					) {
						t.Errorf(
							"path = %q, want suffix %q",
							r.URL.EscapedPath(),
							wantPath,
						)
					}

					if r.URL.Query().Encode() != tt.wantQuery.Encode() {
						t.Errorf(
							"query = %q, want %q",
							r.URL.Query().Encode(),
							tt.wantQuery.Encode(),
						)
					}

					body, err := io.ReadAll(r.Body)
					if err != nil {
						t.Error(err)
					}

					if len(body) != 0 {
						t.Errorf("unexpected request body: %q", body)
					}

					w.Header().Set(
						"Content-Type",
						"application/json",
					)

					w.WriteHeader(tt.status)

					if tt.status >= http.StatusBadRequest {
						_, _ = io.WriteString(
							w,
							`{"message":"tag failed"}`,
						)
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

			err = cli.Images().Tag(
				context.Background(),
				tt.source,
				tt.options,
			)

			if tt.status == http.StatusCreated {
				if err != nil {
					t.Fatal(err)
				}
				return
			}

			var apiErr *client.APIError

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
