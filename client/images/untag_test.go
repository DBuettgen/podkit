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

func TestUntagImage(t *testing.T) {
	tests := []struct {
		name      string
		source    string
		options   image.UntagOptions
		wantQuery url.Values
		status    int
	}{
		{
			name:   "explicit tag",
			source: "localhost/myapp:latest",
			options: image.UntagOptions{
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
			name:   "default tag",
			source: strings.Repeat("a", 64),
			options: image.UntagOptions{
				Repository: "localhost/myapp",
			},
			wantQuery: url.Values{
				"repo": {"localhost/myapp"},
			},
			status: http.StatusCreated,
		},
		{
			name:   "all tags",
			source: strings.Repeat("a", 64),
			options: image.UntagOptions{
				All: true,
			},
			wantQuery: url.Values{},
			status:    http.StatusCreated,
		},
		{
			name:   "registry repository",
			source: "localhost/myapp:latest",
			options: image.UntagOptions{
				Repository: "127.0.0.1:5000/project/myapp",
				Tag:        "stable",
			},
			wantQuery: url.Values{
				"repo": {"127.0.0.1:5000/project/myapp"},
				"tag":  {"stable"},
			},
			status: http.StatusCreated,
		},
		{
			name:   "missing image",
			source: "missing",
			options: image.UntagOptions{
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
			name:   "bad request",
			source: "localhost/myapp",
			options: image.UntagOptions{
				Repository: "invalid/repository",
			},
			wantQuery: url.Values{
				"repo": {"invalid/repository"},
			},
			status: http.StatusBadRequest,
		},
		{
			name:   "server error",
			source: "localhost/myapp",
			options: image.UntagOptions{
				Repository: "localhost/myapp",
			},
			wantQuery: url.Values{
				"repo": {"localhost/myapp"},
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
						"/untag"

					if !strings.HasSuffix(r.URL.EscapedPath(), wantPath) {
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
						t.Errorf("unexpected body: %q", body)
					}

					w.Header().Set(
						"Content-Type",
						"application/json",
					)
					w.WriteHeader(tt.status)

					if tt.status >= http.StatusBadRequest {
						_, _ = io.WriteString(
							w,
							`{"message":"untag failed"}`,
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

			err = cli.Images().Untag(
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

func TestUntagImageInvalidOptions(t *testing.T) {
	tests := []struct {
		name    string
		options image.UntagOptions
	}{
		{
			name: "empty options",
		},
		{
			name: "tag without repository",
			options: image.UntagOptions{
				Tag: "stable",
			},
		},
		{
			name: "whitespace repository",
			options: image.UntagOptions{
				Repository: "   ",
			},
		},
		{
			name: "all with repository",
			options: image.UntagOptions{
				Repository: "localhost/myapp",
				All:        true,
			},
		},
		{
			name: "all with tag",
			options: image.UntagOptions{
				Tag: "stable",
				All: true,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					t.Error("invalid options sent an HTTP request")
					w.WriteHeader(http.StatusInternalServerError)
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

			err = cli.Images().Untag(
				context.Background(),
				"localhost/myapp",
				tt.options,
			)

			if err == nil {
				t.Fatal("expected validation error")
			}

			var apiErr *client.APIError

			if errors.As(err, &apiErr) {
				t.Fatal("expected local validation error")
			}
		})
	}
}
