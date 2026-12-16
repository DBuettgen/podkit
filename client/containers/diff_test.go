package containers_test

import (
	"context"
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

func TestContainerDiff(t *testing.T) {
	tests := []struct {
		name string
		body string
		want []container.Change
	}{
		{
			name: "all change kinds",
			body: `[
				{"Path":"/etc/config","Kind":0},
				{"Path":"/tmp/example","Kind":1},
				{"Path":"/etc/old-config","Kind":2}
			]`,
			want: []container.Change{
				{
					Path: "/etc/config",
					Kind: container.ChangeModified,
				},
				{
					Path: "/tmp/example",
					Kind: container.ChangeAdded,
				},
				{
					Path: "/etc/old-config",
					Kind: container.ChangeDeleted,
				},
			},
		},
		{
			name: "empty changes",
			body: `[]`,
			want: []container.Change{},
		},
		{
			name: "null changes",
			body: `null`,
			want: nil,
		},
		{
			name: "unknown change kind",
			body: `[
				{"Path":"/example","Kind":99}
			]`,
			want: []container.Change{
				{
					Path: "/example",
					Kind: container.ChangeKind(99),
				},
			},
		},
		{
			name: "unknown response fields",
			body: `[
				{
					"Path":"/tmp/example",
					"Kind":1,
					"FutureField":true
				}
			]`,
			want: []container.Change{
				{
					Path: "/tmp/example",
					Kind: container.ChangeAdded,
				},
			},
		},
		{
			name: "path with spaces",
			body: `[
				{"Path":"/tmp/example file.txt","Kind":1}
			]`,
			want: []container.Change{
				{
					Path: "/tmp/example file.txt",
					Kind: container.ChangeAdded,
				},
			},
		},
		{
			name: "unicode path",
			body: `[
				{"Path":"/tmp/überblick.txt","Kind":1}
			]`,
			want: []container.Change{
				{
					Path: "/tmp/überblick.txt",
					Kind: container.ChangeAdded,
				},
			},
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

					want := "/v5.0.0/libpod/containers/web/changes"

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

					w.Header().Set(
						"Content-Type",
						"application/json",
					)

					fmt.Fprint(w, tt.body)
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

			changes, err := c.ContainerDiff(
				context.Background(),
				"web",
			)
			if err != nil {
				t.Fatal(err)
			}

			if !reflect.DeepEqual(changes, tt.want) {
				t.Errorf(
					"changes = %#v, want %#v",
					changes,
					tt.want,
				)
			}
		})
	}
}

func TestContainerDiffAPIErrors(t *testing.T) {
	tests := []struct {
		name   string
		status int
		check  func(error) bool
	}{
		{
			name:   "not found",
			status: http.StatusNotFound,
			check:  errdefs.IsNotFound,
		},
		{
			name:   "invalid parameter",
			status: http.StatusBadRequest,
			check:  errdefs.IsInvalidParameter,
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
					w.WriteHeader(tt.status)

					fmt.Fprint(
						w,
						`{"message":"container diff failed"}`,
					)
				},
			))
			defer server.Close()

			c, err := client.New(client.WithHost(server.URL))
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()

			changes, err := c.ContainerDiff(
				context.Background(),
				"web",
			)

			if !tt.check(err) {
				t.Errorf("unexpected error: %v", err)
			}

			if changes != nil {
				t.Errorf(
					"expected nil changes, got %+v",
					changes,
				)
			}
		})
	}
}

func TestContainerDiffInvalidJSON(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{
			name: "invalid json",
			body: "invalid json",
		},
		{
			name: "truncated response",
			body: `[{"Path":"/tmp/example","Kind":1}`,
		},
		{
			name: "invalid change kind",
			body: `[{"Path":"/example","Kind":"added"}]`,
		},
		{
			name: "invalid response type",
			body: `{"Path":"/example","Kind":1}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					fmt.Fprint(w, tt.body)
				},
			))
			defer server.Close()

			c, err := client.New(client.WithHost(server.URL))
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()

			changes, err := c.ContainerDiff(
				context.Background(),
				"web",
			)

			if err == nil {
				t.Fatal("expected JSON decoding error")
			}

			if changes != nil {
				t.Errorf(
					"expected nil changes, got %+v",
					changes,
				)
			}
		})
	}
}

func TestContainerDiffCanceled(t *testing.T) {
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

	changes, err := c.ContainerDiff(ctx, "web")

	if !errors.Is(err, context.Canceled) {
		t.Errorf(
			"error = %v, want context.Canceled",
			err,
		)
	}

	if changes != nil {
		t.Errorf(
			"expected nil changes, got %+v",
			changes,
		)
	}
}
