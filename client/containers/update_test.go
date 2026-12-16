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

func TestUpdateContainer(t *testing.T) {
	memory := int64(268435456)
	reservation := int64(134217728)
	swap := int64(536870912)

	shares := uint64(512)
	quota := int64(50000)
	period := uint64(100000)

	retries := uint64(3)
	zero := uint64(0)
	unlimited := int64(-1)

	tests := []struct {
		name  string
		opts  container.UpdateOptions
		query string
		body  string
	}{
		{
			name: "empty options",
			body: `{}`,
		},
		{
			name: "memory limit",
			opts: container.UpdateOptions{
				Resources: &container.ResourceLimits{
					Memory: &container.MemoryResources{
						Limit: &memory,
					},
				},
			},
			body: `{
				"memory": {
					"limit": 268435456
				}
			}`,
		},
		{
			name: "memory reservation and swap",
			opts: container.UpdateOptions{
				Resources: &container.ResourceLimits{
					Memory: &container.MemoryResources{
						Limit:       &memory,
						Reservation: &reservation,
						Swap:        &swap,
					},
				},
			},
			body: `{
				"memory": {
					"limit": 268435456,
					"reservation": 134217728,
					"swap": 536870912
				}
			}`,
		},
		{
			name: "cpu limits",
			opts: container.UpdateOptions{
				Resources: &container.ResourceLimits{
					CPU: &container.CPUResources{
						Shares: &shares,
						Quota:  &quota,
						Period: &period,
					},
				},
			},
			body: `{
				"cpu": {
					"shares": 512,
					"quota": 50000,
					"period": 100000
				}
			}`,
		},
		{
			name: "cpu pinning",
			opts: container.UpdateOptions{
				Resources: &container.ResourceLimits{
					CPU: &container.CPUResources{
						Cpus: "0-2",
						Mems: "0",
					},
				},
			},
			body: `{
				"cpu": {
					"cpus": "0-2",
					"mems": "0"
				}
			}`,
		},
		{
			name: "pids limit",
			opts: container.UpdateOptions{
				Resources: &container.ResourceLimits{
					Pids: &container.PidsResources{
						Limit: 256,
					},
				},
			},
			body: `{
				"pids": {
					"limit": 256
				}
			}`,
		},
		{
			name: "unlimited pids",
			opts: container.UpdateOptions{
				Resources: &container.ResourceLimits{
					Pids: &container.PidsResources{
						Limit: -1,
					},
				},
			},
			body: `{
				"pids": {
					"limit": -1
				}
			}`,
		},
		{
			name: "unlimited cpu quota",
			opts: container.UpdateOptions{
				Resources: &container.ResourceLimits{
					CPU: &container.CPUResources{
						Quota: &unlimited,
					},
				},
			},
			body: `{
				"cpu": {
					"quota": -1
				}
			}`,
		},
		{
			name: "restart policy",
			opts: container.UpdateOptions{
				RestartPolicy: "always",
			},
			query: "restartPolicy=always",
			body:  `{}`,
		},
		{
			name: "restart retries",
			opts: container.UpdateOptions{
				RestartPolicy:  "on-failure",
				RestartRetries: &retries,
			},
			query: "restartPolicy=on-failure&restartRetries=3",
			body:  `{}`,
		},
		{
			name: "zero restart retries",
			opts: container.UpdateOptions{
				RestartPolicy:  "on-failure",
				RestartRetries: &zero,
			},
			query: "restartPolicy=on-failure&restartRetries=0",
			body:  `{}`,
		},
		{
			name: "disable restart policy",
			opts: container.UpdateOptions{
				RestartPolicy: "no",
			},
			query: "restartPolicy=no",
			body:  `{}`,
		},
		{
			name: "combined update",
			opts: container.UpdateOptions{
				Resources: &container.ResourceLimits{
					CPU: &container.CPUResources{
						Quota:  &quota,
						Period: &period,
					},
					Memory: &container.MemoryResources{
						Limit: &memory,
					},
					Pids: &container.PidsResources{
						Limit: 256,
					},
				},
				RestartPolicy:  "on-failure",
				RestartRetries: &retries,
			},
			query: "restartPolicy=on-failure&restartRetries=3",
			body: `{
				"cpu": {
					"quota": 50000,
					"period": 100000
				},
				"memory": {
					"limit": 268435456
				},
				"pids": {
					"limit": 256
				}
			}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					if r.Method != http.MethodPost {
						t.Errorf(
							"method = %q, want POST",
							r.Method,
						)
					}

					want := "/v5.0.0/libpod/containers/web/update"

					if r.URL.Path != want {
						t.Errorf(
							"path = %q, want %q",
							r.URL.Path,
							want,
						)
					}

					if r.URL.RawQuery != tt.query {
						t.Errorf(
							"query = %q, want %q",
							r.URL.RawQuery,
							tt.query,
						)
					}

					if got := r.Header.Get("Content-Type"); got != "application/json" {
						t.Errorf(
							"content type = %q",
							got,
						)
					}

					var gotBody any
					var wantBody any

					if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
						t.Errorf("decode request: %v", err)
						w.WriteHeader(http.StatusBadRequest)
						return
					}

					if err := json.Unmarshal([]byte(tt.body), &wantBody); err != nil {
						t.Errorf("decode expected body: %v", err)
						w.WriteHeader(http.StatusInternalServerError)
						return
					}

					if !reflect.DeepEqual(gotBody, wantBody) {
						t.Errorf(
							"body = %#v, want %#v",
							gotBody,
							wantBody,
						)
					}

					w.WriteHeader(http.StatusOK)
					fmt.Fprint(w, `"abc123"`)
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

			if err := c.UpdateContainer(
				context.Background(),
				"web",
				tt.opts,
			); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestUpdateContainerNoContent(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		},
	))
	defer server.Close()

	c, err := client.New(client.WithHost(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	err = c.UpdateContainer(
		context.Background(),
		"web",
		container.UpdateOptions{
			RestartPolicy: "no",
		},
	)
	if err != nil {
		t.Fatal(err)
	}
}

func TestUpdateContainerAPIErrors(t *testing.T) {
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
			name:   "conflict",
			status: http.StatusConflict,
			check:  errdefs.IsConflict,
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
						`{"message":"container update failed"}`,
					)
				},
			))
			defer server.Close()

			c, err := client.New(client.WithHost(server.URL))
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()

			err = c.UpdateContainer(
				context.Background(),
				"web",
				container.UpdateOptions{
					RestartPolicy: "always",
				},
			)

			if !tt.check(err) {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestUpdateContainerCanceled(t *testing.T) {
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

	err = c.UpdateContainer(
		ctx,
		"web",
		container.UpdateOptions{
			RestartPolicy: "always",
		},
	)

	if !errors.Is(err, context.Canceled) {
		t.Errorf(
			"error = %v, want context.Canceled",
			err,
		)
	}
}
