package images_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dbuettgen/podkit/errdefs"

	"github.com/dbuettgen/podkit/client"
)

func TestImageExists(t *testing.T) {
	tests := []struct {
		name       string
		status     int
		wantExists bool
	}{
		{
			name:       "existing image",
			status:     http.StatusNoContent,
			wantExists: true,
		},
		{
			name:       "missing image",
			status:     http.StatusNotFound,
			wantExists: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					if r.Method != http.MethodGet {
						t.Errorf(
							"method = %q, want GET",
							r.Method,
						)
					}

					want := "/v5.0.0/libpod/images/" +
						"docker.io%2Flibrary%2Fnginx:alpine/exists"

					if got := r.URL.EscapedPath(); got != want {
						t.Errorf(
							"path = %q, want %q",
							got,
							want,
						)
					}

					if r.URL.RawQuery != "" {
						t.Errorf(
							"unexpected query: %q",
							r.URL.RawQuery,
						)
					}

					w.WriteHeader(tt.status)

					if tt.status == http.StatusNotFound {
						fmt.Fprint(w, `{"message":"image not known"}`)
					}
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

			exists, err := c.ImageExists(
				context.Background(),
				"docker.io/library/nginx:alpine",
			)
			if err != nil {
				t.Fatal(err)
			}

			if exists != tt.wantExists {
				t.Errorf(
					"exists = %t, want %t",
					exists,
					tt.wantExists,
				)
			}
		})
	}
}

func TestImageExistsReferences(t *testing.T) {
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
			reference: "1ee6c31b8203",
			wantPath:  "1ee6c31b8203",
		},
		{
			name: "full ID",
			reference: "0123456789abcdef" +
				"0123456789abcdef" +
				"0123456789abcdef" +
				"0123456789abcdef",
			wantPath: "0123456789abcdef" +
				"0123456789abcdef" +
				"0123456789abcdef" +
				"0123456789abcdef",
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
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					want := "/v5.0.0/libpod/images/" +
						tt.wantPath + "/exists"

					if got := r.URL.EscapedPath(); got != want {
						t.Errorf(
							"path = %q, want %q",
							got,
							want,
						)
					}

					w.WriteHeader(http.StatusNoContent)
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

			exists, err := c.ImageExists(
				context.Background(),
				tt.reference,
			)
			if err != nil {
				t.Fatal(err)
			}

			if !exists {
				t.Error("expected image to exist")
			}
		})
	}
}

func TestImageExistsAPIErrors(t *testing.T) {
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
			name:   "system error",
			status: http.StatusInternalServerError,
			check:  errdefs.IsSystem,
		},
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

					fmt.Fprintf(
						w,
						`{"message":%q}`,
						tt.name,
					)
				},
			))
			defer server.Close()

			c, err := client.New(client.WithHost(server.URL))
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()

			exists, err := c.ImageExists(
				context.Background(),
				"nginx:alpine",
			)

			if !tt.check(err) {
				t.Errorf("unexpected error: %v", err)
			}

			if exists {
				t.Error("expected false on API error")
			}

			var apiErr *client.APIError

			if !errors.As(err, &apiErr) {
				t.Fatalf("expected APIError, got %T", err)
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

func TestImageExistsCanceled(t *testing.T) {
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

	exists, err := c.ImageExists(ctx, "nginx:alpine")

	if !errors.Is(err, context.Canceled) {
		t.Errorf(
			"error = %v, want context.Canceled",
			err,
		)
	}

	if exists {
		t.Error("expected false on canceled request")
	}
}

func TestImageExistsTransportError(t *testing.T) {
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

	exists, err := c.ImageExists(
		context.Background(),
		"nginx:alpine",
	)

	if err == nil {
		t.Fatal("expected transport error")
	}

	if exists {
		t.Error("expected false on transport error")
	}

	var apiErr *client.APIError

	if errors.As(err, &apiErr) {
		t.Error("transport error must not be an APIError")
	}
}
