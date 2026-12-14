package client

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"
)

func TestBuildURL(t *testing.T) {
	cli, err := New(
		WithHost("http://localhost:8080"),
		WithVersion("5.0.0"),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()

	tests := []struct {
		name      string
		path      string
		query     url.Values
		versioned bool
		want      string
	}{
		{
			name:      "versioned endpoint",
			path:      "/libpod/containers/json",
			versioned: true,
			want:      "http://localhost:8080/v5.0.0/libpod/containers/json",
		},
		{
			name: "unversioned endpoint",
			path: "/_ping",
			want: "http://localhost:8080/_ping",
		},
		{
			name:      "query parameters",
			path:      "/libpod/containers/json",
			query:     url.Values{"all": {"true"}},
			versioned: true,
			want:      "http://localhost:8080/v5.0.0/libpod/containers/json?all=true",
		},
		{
			name:      "escaped query",
			path:      "/libpod/images/json",
			query:     url.Values{"filter": {"hello world"}},
			versioned: true,
			want:      "http://localhost:8080/v5.0.0/libpod/images/json?filter=hello+world",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := cli.buildURL(tt.path, tt.query, tt.versioned)

			if got != tt.want {
				t.Errorf("buildURL() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestGet(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet {
				t.Errorf("unexpected method: %q", r.Method)
			}

			if r.URL.Path != "/v5.0.0/libpod/containers/json" {
				t.Errorf("unexpected path: %q", r.URL.Path)
			}

			if r.URL.Query().Get("all") != "true" {
				t.Error("missing query parameter")
			}

			if r.Header.Get("Accept") != "application/json" {
				t.Error("missing Accept header")
			}

			w.WriteHeader(http.StatusOK)
		},
	))
	defer server.Close()

	cli, err := New(
		WithHost(server.URL),
		WithVersion("5.0.0"),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()

	resp, err := cli.get(
		context.Background(),
		"/libpod/containers/json",
		url.Values{"all": {"true"}},
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := closeResponse(resp); err != nil {
		t.Fatal(err)
	}
}

func TestPost(t *testing.T) {
	type payload struct {
		Name string `json:"name"`
	}

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				t.Errorf("unexpected method: %q", r.Method)
			}

			if r.Header.Get("Content-Type") != "application/json" {
				t.Error("unexpected Content-Type")
			}

			var body payload

			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode request: %v", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}

			if body.Name != "test-container" {
				t.Errorf("unexpected name: %q", body.Name)
			}

			w.WriteHeader(http.StatusCreated)
		},
	))
	defer server.Close()

	cli, err := New(WithHost(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()

	resp, err := cli.post(
		context.Background(),
		"/libpod/containers/create",
		nil,
		payload{Name: "test-container"},
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := closeResponse(resp); err != nil {
		t.Fatal(err)
	}
}

func TestDelete(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodDelete {
				t.Errorf("unexpected method: %q", r.Method)
			}

			w.WriteHeader(http.StatusNoContent)
		},
	))
	defer server.Close()

	cli, err := New(WithHost(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()

	resp, err := cli.delete(
		context.Background(),
		"/libpod/containers/test",
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := closeResponse(resp); err != nil {
		t.Fatal(err)
	}
}

func TestRequestCanceled(t *testing.T) {
	cli, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err = cli.get(ctx, "/libpod/containers/json", nil)

	if !errors.Is(err, context.Canceled) {
		t.Errorf("expected context.Canceled, got %v", err)
	}
}

func TestRequestInvalidJSON(t *testing.T) {
	cli, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()

	_, err = cli.post(
		context.Background(),
		"/libpod/containers/create",
		nil,
		make(chan int),
	)

	if err == nil {
		t.Fatal("expected JSON encoding error")
	}
}

func TestRequestAutomaticNegotiation(t *testing.T) {
	var pings atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/_ping":
				pings.Add(1)
				w.Header().Set("Libpod-API-Version", "6.2.1")
				w.WriteHeader(http.StatusOK)

			case "/v6.2.1/libpod/containers/json":
				w.WriteHeader(http.StatusOK)

			default:
				t.Errorf("unexpected path: %q", r.URL.Path)
				w.WriteHeader(http.StatusNotFound)
			}
		},
	))
	defer server.Close()

	cli, err := New(
		WithHost(server.URL),
		WithAPIVersionNegotiation(),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()

	for i := 0; i < 2; i++ {
		resp, err := cli.get(
			context.Background(),
			"/libpod/containers/json",
			nil,
		)
		if err != nil {
			t.Fatal(err)
		}

		if err := closeResponse(resp); err != nil {
			t.Fatal(err)
		}
	}

	if got := pings.Load(); got != 1 {
		t.Errorf("ping count = %d, want 1", got)
	}

	if got := cli.ClientVersion(); got != "6.2.1" {
		t.Errorf("unexpected version: %q", got)
	}
}

func TestRequestEscapedPath(t *testing.T) {
	const want = "/v5.0.0/libpod/images/docker.io%2Flibrary%2Fnginx:alpine/json"

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if got := r.URL.EscapedPath(); got != want {
				t.Errorf("path = %q, want %q", got, want)
			}

			w.WriteHeader(http.StatusOK)
		},
	))
	defer server.Close()

	c, err := New(
		WithHost(server.URL),
		WithVersion("5.0.0"),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	path := "/libpod/images/" +
		escapePath("docker.io/library/nginx:alpine") +
		"/json"

	resp, err := c.get(context.Background(), path, nil)
	if err != nil {
		t.Fatal(err)
	}

	if err := closeResponse(resp); err != nil {
		t.Fatal(err)
	}
}
