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

func TestKillContainer(t *testing.T) {
	tests := []struct {
		name   string
		signal string
		query  string
		status int
		check  func(error) bool
	}{
		{
			name:   "default signal",
			status: http.StatusNoContent,
		},
		{
			name:   "SIGTERM",
			signal: "SIGTERM",
			query:  "signal=SIGTERM",
			status: http.StatusNoContent,
		},
		{
			name:   "SIGKILL",
			signal: "SIGKILL",
			query:  "signal=SIGKILL",
			status: http.StatusNoContent,
		},
		{
			name:   "numeric signal",
			signal: "15",
			query:  "signal=15",
			status: http.StatusNoContent,
		},
		{
			name:   "not found",
			status: http.StatusNotFound,
			check:  errdefs.IsNotFound,
		},
		{
			name:   "invalid signal",
			signal: "INVALID",
			query:  "signal=INVALID",
			status: http.StatusBadRequest,
			check:  errdefs.IsInvalidParameter,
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
					if r.Method != http.MethodPost {
						t.Errorf("method = %q, want POST", r.Method)
					}

					want := "/v5.0.0/libpod/containers/web/kill"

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

					w.WriteHeader(tt.status)

					if tt.status >= 400 {
						fmt.Fprint(w, `{"message":"kill failed"}`)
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

			err = c.KillContainer(
				context.Background(),
				"web",
				container.KillOptions{
					Signal: tt.signal,
				},
			)

			if tt.check == nil {
				if err != nil {
					t.Fatal(err)
				}
				return
			}

			if !tt.check(err) {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestKillContainerCanceled(t *testing.T) {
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

	err = c.KillContainer(
		ctx,
		"web",
		container.KillOptions{},
	)

	if !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want context.Canceled", err)
	}
}
