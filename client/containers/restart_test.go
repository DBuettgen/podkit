package containers_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dbuettgen/podkit/api/types/container"
	"github.com/dbuettgen/podkit/errdefs"

	"github.com/dbuettgen/podkit/client"
)

func TestRestartContainer(t *testing.T) {
	zero := uint64(0)
	five := uint64(5)

	tests := []struct {
		name    string
		timeout *uint64
		query   string
	}{
		{
			name: "default timeout",
		},
		{
			name:    "zero timeout",
			timeout: &zero,
			query:   "t=0",
		},
		{
			name:    "custom timeout",
			timeout: &five,
			query:   "t=5",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					if r.Method != http.MethodPost {
						t.Errorf("method = %q, want POST", r.Method)
					}

					want := "/v5.0.0/libpod/containers/web/restart"

					if r.URL.Path != want {
						t.Errorf("path = %q, want %q", r.URL.Path, want)
					}

					if r.URL.RawQuery != tt.query {
						t.Errorf(
							"query = %q, want %q",
							r.URL.RawQuery,
							tt.query,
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

			err = c.RestartContainer(
				context.Background(),
				"web",
				container.RestartOptions{
					Timeout: tt.timeout,
				},
			)
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestRestartContainerNotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, `{"message":"container not found"}`)
		},
	))
	defer server.Close()

	c, err := client.New(client.WithHost(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	err = c.RestartContainer(
		context.Background(),
		"missing",
		container.RestartOptions{},
	)

	if !errdefs.IsNotFound(err) {
		t.Errorf("expected not found error, got %v", err)
	}
}

func TestRestartContainerSystemError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprint(w, `{"message":"restart failed"}`)
		},
	))
	defer server.Close()

	c, err := client.New(client.WithHost(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	err = c.RestartContainer(
		context.Background(),
		"web",
		container.RestartOptions{},
	)

	if !errdefs.IsSystem(err) {
		t.Errorf("expected system error, got %v", err)
	}
}

func TestRestartContainerCanceled(t *testing.T) {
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

	err = c.RestartContainer(
		ctx,
		"web",
		container.RestartOptions{},
	)

	if !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want context.Canceled", err)
	}
}
