package containers_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/dbuettgen/podkit/api/types/container"
	"github.com/dbuettgen/podkit/api/types/filters"
	"github.com/dbuettgen/podkit/errdefs"

	"github.com/dbuettgen/podkit/client"
)

func TestListContainers(t *testing.T) {
	const id = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet {
				t.Errorf("method = %q, want GET", r.Method)
			}

			wantPath := "/v5.0.0/libpod/containers/json"
			if r.URL.Path != wantPath {
				t.Errorf("path = %q, want %q", r.URL.Path, wantPath)
			}

			q := r.URL.Query()

			if q.Get("all") != "true" {
				t.Errorf("all = %q, want true", q.Get("all"))
			}

			w.Header().Set("Content-Type", "application/json")

			fmt.Fprintf(w, `[
				{
					"Id": %q,
					"Names": ["web"],
					"Image": "docker.io/library/nginx:alpine",
					"ImageID": "sha256:abc123",
					"State": "running",
					"Status": "Up 10 minutes",
					"Created": "2025-01-01T12:00:00Z",
					"Labels": {
						"app": "nginx",
						"tidefly-plane.internal": "true"
					},
					"Networks": ["podman"],
					"Ports": [
						{
							"host_ip": "0.0.0.0",
							"host_port": 8080,
							"container_port": 80,
							"protocol": "tcp",
							"range": 1
						}
					]
				}
			]`, id)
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

	result, err := c.ListContainers(
		context.Background(),
		container.ListOptions{All: true},
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(result) != 1 {
		t.Fatalf("len(result) = %d, want 1", len(result))
	}

	got := result[0]

	if got.ID != id {
		t.Errorf("ID = %q, want %q", got.ID, id)
	}

	if len(got.Names) != 1 || got.Names[0] != "web" {
		t.Errorf("Names = %v, want [web]", got.Names)
	}

	if got.Image != "docker.io/library/nginx:alpine" {
		t.Errorf("Image = %q", got.Image)
	}

	if got.State != "running" {
		t.Errorf("State = %q, want running", got.State)
	}

	if got.Status != "Up 10 minutes" {
		t.Errorf("Status = %q", got.Status)
	}

	wantCreated := time.Date(
		2025, 1, 1, 12, 0, 0, 0, time.UTC,
	)

	if !got.Created.Equal(wantCreated) {
		t.Errorf("Created = %v, want %v", got.Created, wantCreated)
	}

	if got.Labels["app"] != "nginx" {
		t.Errorf("Labels = %v", got.Labels)
	}

	if got.Labels["tidefly-plane.internal"] != "true" {
		t.Error("expected internal label to be preserved")
	}

	if len(got.Networks) != 1 || got.Networks[0] != "podman" {
		t.Errorf("Networks = %v", got.Networks)
	}

	if len(got.Ports) != 1 {
		t.Fatalf("len(Ports) = %d, want 1", len(got.Ports))
	}

	port := got.Ports[0]

	if port.HostPort != 8080 {
		t.Errorf("HostPort = %d, want 8080", port.HostPort)
	}

	if port.ContainerPort != 80 {
		t.Errorf("ContainerPort = %d, want 80", port.ContainerPort)
	}

	if port.Protocol != "tcp" {
		t.Errorf("Protocol = %q, want tcp", port.Protocol)
	}
}

func TestListContainersOptions(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()

			want := map[string]string{
				"all":     "true",
				"size":    "true",
				"sync":    "true",
				"limit":   "5",
				"filters": `{"label":["app=nginx"],"status":["running"]}`,
			}

			for key, value := range want {
				if got := q.Get(key); got != value {
					t.Errorf(
						"%s = %q, want %q",
						key, got, value,
					)
				}
			}

			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `[]`)
		},
	))
	defer server.Close()

	c, err := client.New(client.WithHost(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	_, err = c.ListContainers(
		context.Background(),
		container.ListOptions{
			All:   true,
			Size:  true,
			Sync:  true,
			Limit: 5,
			Filters: filters.Args{
				"status": {"running"},
				"label":  {"app=nginx"},
			},
		},
	)
	if err != nil {
		t.Fatal(err)
	}
}

func TestListContainersEmpty(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()

			if q.Get("all") != "false" {
				t.Errorf("all = %q, want false", q.Get("all"))
			}

			if q.Has("filters") {
				t.Error("unexpected filters parameter")
			}

			if q.Has("limit") {
				t.Error("unexpected limit parameter")
			}

			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `[]`)
		},
	))
	defer server.Close()

	c, err := client.New(client.WithHost(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	result, err := c.ListContainers(
		context.Background(),
		container.ListOptions{},
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(result) != 0 {
		t.Errorf("len(result) = %d, want 0", len(result))
	}
}

func TestListContainersAPIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)

			fmt.Fprint(w, `{"message":"container list failed"}`)
		},
	))
	defer server.Close()

	c, err := client.New(client.WithHost(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	_, err = c.ListContainers(
		context.Background(),
		container.ListOptions{},
	)
	if err == nil {
		t.Fatal("expected API error")
	}

	if !errdefs.IsSystem(err) {
		t.Errorf("expected system error, got %v", err)
	}

	var apiErr *client.APIError

	if !errors.As(err, &apiErr) {
		t.Fatalf("expected APIError, got %T", err)
	}

	if apiErr.StatusCode != http.StatusInternalServerError {
		t.Errorf("StatusCode = %d, want 500", apiErr.StatusCode)
	}

	if apiErr.Message != "container list failed" {
		t.Errorf("Message = %q", apiErr.Message)
	}
}

func TestListContainersInvalidJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `invalid json`)
		},
	))
	defer server.Close()

	c, err := client.New(client.WithHost(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	_, err = c.ListContainers(
		context.Background(),
		container.ListOptions{},
	)
	if err == nil {
		t.Fatal("expected JSON decoding error")
	}
}

func TestListContainersCanceled(t *testing.T) {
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

	_, err = c.ListContainers(ctx, container.ListOptions{})

	if !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want context.Canceled", err)
	}
}
