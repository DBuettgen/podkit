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

func TestRemoveContainer(t *testing.T) {
	zero := uint64(0)
	ten := uint64(10)

	tests := []struct {
		name  string
		opts  container.RemoveOptions
		query string
	}{
		{
			name:  "default options",
			query: "force=false&v=false",
		},
		{
			name: "force removal",
			opts: container.RemoveOptions{
				Force: true,
			},
			query: "force=true&v=false",
		},
		{
			name: "remove volumes",
			opts: container.RemoveOptions{
				Volumes: true,
			},
			query: "force=false&v=true",
		},
		{
			name: "custom timeout",
			opts: container.RemoveOptions{
				Force:   true,
				Timeout: &ten,
			},
			query: "force=true&timeout=10&v=false",
		},
		{
			name: "zero timeout",
			opts: container.RemoveOptions{
				Force:   true,
				Timeout: &zero,
			},
			query: "force=true&timeout=0&v=false",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					if r.Method != http.MethodDelete {
						t.Errorf("method = %q, want DELETE", r.Method)
					}

					want := "/v5.0.0/libpod/containers/web"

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

					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusOK)

					fmt.Fprint(w, `[{"Id":"abc123"}]`)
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

			reports, err := c.RemoveContainer(
				context.Background(),
				"web",
				tt.opts,
			)
			if err != nil {
				t.Fatal(err)
			}

			if len(reports) != 1 {
				t.Fatalf("len(reports) = %d, want 1", len(reports))
			}

			if reports[0].ID != "abc123" {
				t.Errorf("ID = %q, want abc123", reports[0].ID)
			}

			if reports[0].Error != "" {
				t.Errorf("unexpected report error: %s", reports[0].Error)
			}
		})
	}
}

func TestRemoveContainerNotFound(t *testing.T) {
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

	reports, err := c.RemoveContainer(
		context.Background(),
		"missing",
		container.RemoveOptions{},
	)

	if !errdefs.IsNotFound(err) {
		t.Errorf("expected not found error, got %v", err)
	}

	if reports != nil {
		t.Errorf("expected nil reports, got %v", reports)
	}
}

func TestRemoveContainerConflict(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusConflict)
			fmt.Fprint(w, `{"message":"container is running"}`)
		},
	))
	defer server.Close()

	c, err := client.New(client.WithHost(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	reports, err := c.RemoveContainer(
		context.Background(),
		"web",
		container.RemoveOptions{},
	)

	if !errdefs.IsConflict(err) {
		t.Errorf("expected conflict error, got %v", err)
	}

	if reports != nil {
		t.Errorf("expected nil reports, got %v", reports)
	}
}

func TestRemoveContainerSystemError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprint(w, `{
				"message":"running or paused containers cannot be removed without force"
			}`)
		},
	))
	defer server.Close()

	c, err := client.New(client.WithHost(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	reports, err := c.RemoveContainer(
		context.Background(),
		"web",
		container.RemoveOptions{},
	)

	if !errdefs.IsSystem(err) {
		t.Errorf("expected system error, got %v", err)
	}

	if errdefs.IsConflict(err) {
		t.Error("unexpected conflict classification")
	}

	if reports != nil {
		t.Errorf("expected nil reports, got %v", reports)
	}
}

func TestRemoveContainerCanceled(t *testing.T) {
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

	reports, err := c.RemoveContainer(
		ctx,
		"web",
		container.RemoveOptions{},
	)

	if !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want context.Canceled", err)
	}

	if reports != nil {
		t.Errorf("expected nil reports, got %v", reports)
	}
}

func TestRemoveContainerReportError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)

			fmt.Fprint(w, `[
				{
					"Id":"abc123"
				},
				{
					"Id":"def456",
					"Err":"removal failed"
				}
			]`)
		},
	))
	defer server.Close()

	c, err := client.New(client.WithHost(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	reports, err := c.RemoveContainer(
		context.Background(),
		"web",
		container.RemoveOptions{},
	)

	if err == nil {
		t.Fatal("expected removal error")
	}

	if len(reports) != 2 {
		t.Fatalf("len(reports) = %d, want 2", len(reports))
	}

	if reports[0].ID != "abc123" {
		t.Errorf("ID = %q, want abc123", reports[0].ID)
	}

	if reports[0].Error != "" {
		t.Errorf("unexpected report error: %s", reports[0].Error)
	}

	if reports[1].ID != "def456" {
		t.Errorf("ID = %q, want def456", reports[1].ID)
	}

	if reports[1].Error != "removal failed" {
		t.Errorf(
			"Error = %q, want removal failed",
			reports[1].Error,
		)
	}

	if errdefs.IsSystem(err) {
		t.Error("report error must not be classified as HTTP 500")
	}
}

func TestRemoveContainerInvalidJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			fmt.Fprint(w, `invalid json`)
		},
	))
	defer server.Close()

	c, err := client.New(client.WithHost(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	reports, err := c.RemoveContainer(
		context.Background(),
		"web",
		container.RemoveOptions{},
	)

	if err == nil {
		t.Fatal("expected JSON decoding error")
	}

	if reports != nil {
		t.Errorf("expected nil reports, got %v", reports)
	}
}
