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

func TestRenameContainer(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				t.Errorf("method = %q, want POST", r.Method)
			}

			want := "/v5.0.0/libpod/containers/web/rename"

			if r.URL.Path != want {
				t.Errorf("path = %q, want %q", r.URL.Path, want)
			}

			if got := r.URL.Query().Get("name"); got != "web-new" {
				t.Errorf("name = %q, want web-new", got)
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

	err = c.RenameContainer(
		context.Background(),
		"web",
		"web-new",
	)
	if err != nil {
		t.Fatal(err)
	}
}

func TestRenameContainerNotFound(t *testing.T) {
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

	err = c.RenameContainer(
		context.Background(),
		"missing",
		"web-new",
	)

	if !errdefs.IsNotFound(err) {
		t.Errorf("expected not found error, got %v", err)
	}
}

func TestRenameContainerConflict(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusConflict)
			fmt.Fprint(w, `{"message":"name already in use"}`)
		},
	))
	defer server.Close()

	c, err := client.New(client.WithHost(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	err = c.RenameContainer(
		context.Background(),
		"web",
		"existing",
	)

	if !errdefs.IsConflict(err) {
		t.Errorf("expected conflict error, got %v", err)
	}
}

func TestRenameContainerInvalidParameter(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprint(w, `{"message":"invalid container name"}`)
		},
	))
	defer server.Close()

	c, err := client.New(client.WithHost(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	err = c.RenameContainer(
		context.Background(),
		"web",
		"",
	)

	if !errdefs.IsInvalidParameter(err) {
		t.Errorf("expected invalid parameter error, got %v", err)
	}
}

func TestRenameContainerCanceled(t *testing.T) {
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

	err = c.RenameContainer(ctx, "web", "web-new")

	if !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want context.Canceled", err)
	}
}

func TestRenameContainerSystemError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprint(w, `{
				"message": "UNIQUE constraint failed: ContainerConfig.Name"
			}`)
		},
	))
	defer server.Close()

	c, err := client.New(client.WithHost(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	err = c.RenameContainer(
		context.Background(),
		"web",
		"existing",
	)

	if !errdefs.IsSystem(err) {
		t.Errorf("expected system error, got %v", err)
	}

	if errdefs.IsConflict(err) {
		t.Error("unexpected conflict classification")
	}
}
