package containers_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dbuettgen/podkit/api/types/container"
	"github.com/dbuettgen/podkit/client"
)

func TestContainerQueryViaParentClient(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet {
				t.Errorf("unexpected method: %s", r.Method)
				w.WriteHeader(http.StatusBadRequest)
				return
			}

			w.Header().Set("Content-Type", "application/json")

			switch r.URL.Path {
			case "/v6.2.1/libpod/containers/json":
				if r.URL.Query().Get("all") != "true" {
					t.Error("missing all query parameter")
				}

				fmt.Fprint(w, `[]`)

			case "/v6.2.1/libpod/containers/fixture/json":
				fmt.Fprint(w, `{}`)

			case "/v6.2.1/libpod/containers/fixture/exists":
				w.WriteHeader(http.StatusNoContent)

			case "/v6.2.1/libpod/containers/missing/exists":
				w.WriteHeader(http.StatusNotFound)

			case "/v6.2.1/libpod/containers/missing/json":
				w.WriteHeader(http.StatusNotFound)
				fmt.Fprint(w, `{"message":"container not found"}`)

			default:
				t.Errorf("unexpected request path: %s", r.URL.Path)
				w.WriteHeader(http.StatusBadRequest)
			}
		},
	))
	defer server.Close()

	cli, err := client.New(
		client.WithHost(server.URL),
		client.WithVersion("6.2.1"),
		client.WithHTTPClient(server.Client()),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()

	ctx := context.Background()
	containers := cli.Containers()

	t.Run("list", func(t *testing.T) {
		result, err := containers.List(
			ctx,
			container.ListOptions{
				All: true,
			},
		)
		if err != nil {
			t.Fatal(err)
		}

		if result == nil || len(result) != 0 {
			t.Errorf("unexpected list result: %#v", result)
		}
	})

	t.Run("inspect", func(t *testing.T) {
		if _, err := containers.Inspect(ctx, "fixture"); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("exists", func(t *testing.T) {
		exists, err := containers.Exists(ctx, "fixture")
		if err != nil {
			t.Fatal(err)
		}

		if !exists {
			t.Error("expected container to exist")
		}
	})

	t.Run("missing", func(t *testing.T) {
		exists, err := containers.Exists(ctx, "missing")
		if err != nil {
			t.Fatal(err)
		}

		if exists {
			t.Error("expected container to be missing")
		}
	})

	t.Run("api_error_identity", func(t *testing.T) {
		_, err := containers.Inspect(ctx, "missing")

		var apiErr *client.APIError

		if !errors.As(err, &apiErr) {
			t.Fatalf("expected *client.APIError, got %v", err)
		}

		if apiErr.StatusCode != http.StatusNotFound {
			t.Errorf("unexpected status: %d", apiErr.StatusCode)
		}

		if apiErr.Message != "container not found" {
			t.Errorf("unexpected message: %q", apiErr.Message)
		}
	})
}
