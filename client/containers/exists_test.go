package containers_test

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

func TestContainerExists(t *testing.T) {
	tests := []struct {
		name   string
		id     string
		status int
		exists bool
		check  func(error) bool
	}{
		{
			name:   "existing container by name",
			id:     "web",
			status: http.StatusNoContent,
			exists: true,
		},
		{
			name:   "existing container by ID",
			id:     "abc123",
			status: http.StatusNoContent,
			exists: true,
		},
		{
			name:   "missing container",
			id:     "missing",
			status: http.StatusNotFound,
			exists: false,
		},
		{
			name:   "invalid parameter",
			id:     "web",
			status: http.StatusBadRequest,
			check:  errdefs.IsInvalidParameter,
		},
		{
			name:   "unauthorized",
			id:     "web",
			status: http.StatusUnauthorized,
			check:  errdefs.IsUnauthorized,
		},
		{
			name:   "forbidden",
			id:     "web",
			status: http.StatusForbidden,
			check:  errdefs.IsForbidden,
		},
		{
			name:   "system error",
			id:     "web",
			status: http.StatusInternalServerError,
			check:  errdefs.IsSystem,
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

					want := "/v5.0.0/libpod/containers/" +
						tt.id +
						"/exists"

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

					w.WriteHeader(tt.status)

					if tt.status >= 400 {
						fmt.Fprint(
							w,
							`{"message":"container lookup failed"}`,
						)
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

			exists, err := c.ContainerExists(
				context.Background(),
				tt.id,
			)

			if exists != tt.exists {
				t.Errorf(
					"exists = %t, want %t",
					exists,
					tt.exists,
				)
			}

			if tt.check != nil {
				if !tt.check(err) {
					t.Errorf("unexpected error: %v", err)
				}

				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestContainerExistsCanceled(t *testing.T) {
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

	exists, err := c.ContainerExists(ctx, "web")

	if exists {
		t.Error("expected exists to be false")
	}

	if !errors.Is(err, context.Canceled) {
		t.Errorf(
			"error = %v, want context.Canceled",
			err,
		)
	}
}

func TestContainerExistsConnectionError(t *testing.T) {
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

	exists, err := c.ContainerExists(
		context.Background(),
		"web",
	)

	if exists {
		t.Error("expected exists to be false")
	}

	if err == nil {
		t.Fatal("expected connection error")
	}

	if errdefs.IsNotFound(err) {
		t.Error("connection error must not be a not-found error")
	}
}
