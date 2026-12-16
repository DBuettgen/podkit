package containers_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/dbuettgen/podkit/api/types/container"
	"github.com/dbuettgen/podkit/errdefs"

	"github.com/dbuettgen/podkit/client"
)

func TestCreateContainer(t *testing.T) {
	const id = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				t.Errorf("method = %q, want POST", r.Method)
			}

			wantPath := "/v5.0.0/libpod/containers/create"

			if r.URL.Path != wantPath {
				t.Errorf("path = %q, want %q", r.URL.Path, wantPath)
			}

			if got := r.Header.Get("Content-Type"); got != "application/json" {
				t.Errorf("Content-Type = %q", got)
			}

			var body map[string]any

			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}

			want := map[string]any{
				"name":  "web",
				"image": "docker.io/library/nginx:alpine",
				"env": map[string]any{
					"APP_ENV": "production",
				},
				"labels": map[string]any{
					"app": "nginx",
				},
				"portmappings": []any{
					map[string]any{
						"host_ip":        "127.0.0.1",
						"host_port":      float64(8080),
						"container_port": float64(80),
						"protocol":       "tcp",
					},
				},
			}

			if !reflect.DeepEqual(body, want) {
				t.Errorf("body = %#v, want %#v", body, want)
			}

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)

			fmt.Fprintf(w, `{
				"Id": %q,
				"Warnings": ["example warning"]
			}`, id)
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

	got, err := c.CreateContainer(
		context.Background(),
		container.CreateSpec{
			Name:  "web",
			Image: "docker.io/library/nginx:alpine",
			Env: map[string]string{
				"APP_ENV": "production",
			},
			Labels: map[string]string{
				"app": "nginx",
			},
			PortMappings: []container.PortMapping{
				{
					HostIP:        "127.0.0.1",
					HostPort:      8080,
					ContainerPort: 80,
					Protocol:      "tcp",
				},
			},
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if got.ID != id {
		t.Errorf("ID = %q, want %q", got.ID, id)
	}

	if len(got.Warnings) != 1 ||
		got.Warnings[0] != "example warning" {
		t.Errorf("Warnings = %v", got.Warnings)
	}
}

func TestCreateContainerMinimal(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			var body map[string]any

			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}

			want := map[string]any{
				"image": "nginx:alpine",
			}

			if !reflect.DeepEqual(body, want) {
				t.Errorf("body = %#v, want %#v", body, want)
			}

			w.WriteHeader(http.StatusCreated)
			fmt.Fprint(w, `{"Id":"abc123","Warnings":[]}`)
		},
	))
	defer server.Close()

	c, err := client.New(client.WithHost(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	got, err := c.CreateContainer(
		context.Background(),
		container.CreateSpec{
			Image: "nginx:alpine",
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if got.ID != "abc123" {
		t.Errorf("ID = %q, want abc123", got.ID)
	}
}

func TestCreateContainerConflict(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusConflict)
			fmt.Fprint(w, `{"message":"container name already in use"}`)
		},
	))
	defer server.Close()

	c, err := client.New(client.WithHost(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	_, err = c.CreateContainer(
		context.Background(),
		container.CreateSpec{
			Name:  "web",
			Image: "nginx:alpine",
		},
	)

	if !errdefs.IsConflict(err) {
		t.Errorf("expected conflict error, got %v", err)
	}
}

func TestCreateContainerInvalidParameter(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprint(w, `{"message":"invalid container specification"}`)
		},
	))
	defer server.Close()

	c, err := client.New(client.WithHost(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	_, err = c.CreateContainer(
		context.Background(),
		container.CreateSpec{},
	)

	if !errdefs.IsInvalidParameter(err) {
		t.Errorf("expected invalid parameter error, got %v", err)
	}
}

func TestCreateContainerInvalidJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusCreated)
			fmt.Fprint(w, `invalid json`)
		},
	))
	defer server.Close()

	c, err := client.New(client.WithHost(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	_, err = c.CreateContainer(
		context.Background(),
		container.CreateSpec{
			Image: "nginx:alpine",
		},
	)

	if err == nil {
		t.Fatal("expected JSON decoding error")
	}
}

func TestCreateContainerCanceled(t *testing.T) {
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

	_, err = c.CreateContainer(
		ctx,
		container.CreateSpec{
			Image: "nginx:alpine",
		},
	)

	if !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want context.Canceled", err)
	}
}
