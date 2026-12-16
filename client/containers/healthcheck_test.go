package containers_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	"github.com/dbuettgen/podkit/api/types/container"
	"github.com/dbuettgen/podkit/errdefs"

	"github.com/dbuettgen/podkit/client"
)

func TestContainerHealthCheck(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		want    container.HealthCheckResult
		healthy bool
	}{
		{
			name: "healthy",
			body: `{
				"Status":"healthy",
				"FailingStreak":0,
				"Log":null
			}`,
			want: container.HealthCheckResult{
				Status: container.HealthStatusHealthy,
			},
			healthy: true,
		},
		{
			name: "unhealthy",
			body: `{
				"Status":"unhealthy",
				"FailingStreak":0,
				"Log":null
			}`,
			want: container.HealthCheckResult{
				Status: container.HealthStatusUnhealthy,
			},
		},
		{
			name: "starting",
			body: `{
				"Status":"starting",
				"FailingStreak":0,
				"Log":null
			}`,
			want: container.HealthCheckResult{
				Status: container.HealthStatusStarting,
			},
		},
		{
			name: "failing streak",
			body: `{
				"Status":"unhealthy",
				"FailingStreak":3,
				"Log":null
			}`,
			want: container.HealthCheckResult{
				Status:        container.HealthStatusUnhealthy,
				FailingStreak: 3,
			},
		},
		{
			name: "unknown status",
			body: `{
				"Status":"future-status",
				"Log":null
			}`,
			want: container.HealthCheckResult{
				Status: container.HealthStatus("future-status"),
			},
		},
		{
			name: "unknown response fields",
			body: `{
				"Status":"healthy",
				"FutureField":true
			}`,
			want: container.HealthCheckResult{
				Status: container.HealthStatusHealthy,
			},
			healthy: true,
		},
		{
			name: "empty logs",
			body: `{
				"Status":"healthy",
				"Log":[]
			}`,
			want: container.HealthCheckResult{
				Status: container.HealthStatusHealthy,
				Log:    []container.HealthLog{},
			},
			healthy: true,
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

					want := "/v5.0.0/libpod/containers/web/healthcheck"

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

			result, err := c.ContainerHealthCheck(
				context.Background(),
				"web",
			)
			if err != nil {
				t.Fatal(err)
			}

			if !reflect.DeepEqual(result, tt.want) {
				t.Errorf(
					"result = %#v, want %#v",
					result,
					tt.want,
				)
			}

			if result.IsHealthy() != tt.healthy {
				t.Errorf(
					"IsHealthy() = %t, want %t",
					result.IsHealthy(),
					tt.healthy,
				)
			}
		})
	}
}

func TestContainerHealthCheckLogs(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprint(w, `{
				"Status":"unhealthy",
				"FailingStreak":2,
				"Log":[
					{
						"Start":"2026-12-15T10:00:00Z",
						"End":"2026-12-15T10:00:01Z",
						"ExitCode":1,
						"Output":"application unavailable"
					}
				]
			}`)
		},
	))
	defer server.Close()

	c, err := client.New(client.WithHost(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	result, err := c.ContainerHealthCheck(
		context.Background(),
		"web",
	)
	if err != nil {
		t.Fatal(err)
	}

	if result.Status != container.HealthStatusUnhealthy {
		t.Errorf("unexpected status: %q", result.Status)
	}

	if result.FailingStreak != 2 {
		t.Errorf(
			"failing streak = %d, want 2",
			result.FailingStreak,
		)
	}

	if len(result.Log) != 1 {
		t.Fatalf(
			"log entries = %d, want 1",
			len(result.Log),
		)
	}

	entry := result.Log[0]

	if entry.ExitCode != 1 {
		t.Errorf(
			"exit code = %d, want 1",
			entry.ExitCode,
		)
	}

	if entry.Output != "application unavailable" {
		t.Errorf("unexpected output: %q", entry.Output)
	}

	wantStart := time.Date(
		2026, 12, 15, 10, 0, 0, 0, time.UTC,
	)

	wantEnd := wantStart.Add(time.Second)

	if !entry.Start.Time.Equal(wantStart) {
		t.Errorf("unexpected start: %v", entry.Start)
	}

	if !entry.End.Time.Equal(wantEnd) {
		t.Errorf("unexpected end: %v", entry.End)
	}
}

func TestContainerHealthCheckAPIErrors(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		message string
		check   func(error) bool
	}{
		{
			name:    "not found",
			status:  http.StatusNotFound,
			message: "container not found",
			check:   errdefs.IsNotFound,
		},
		{
			name:    "no healthcheck configured",
			status:  http.StatusConflict,
			message: "container has no defined healthcheck",
			check:   errdefs.IsConflict,
		},
		{
			name:    "container stopped",
			status:  http.StatusConflict,
			message: "container is not running",
			check:   errdefs.IsConflict,
		},
		{
			name:    "invalid parameter",
			status:  http.StatusBadRequest,
			message: "invalid container",
			check:   errdefs.IsInvalidParameter,
		},
		{
			name:    "system error",
			status:  http.StatusInternalServerError,
			message: "healthcheck execution failed",
			check:   errdefs.IsSystem,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set(
						"Content-Type",
						"application/json",
					)

					w.WriteHeader(tt.status)

					fmt.Fprintf(
						w,
						`{"message":%q}`,
						tt.message,
					)
				},
			))
			defer server.Close()

			c, err := client.New(client.WithHost(server.URL))
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()

			result, err := c.ContainerHealthCheck(
				context.Background(),
				"web",
			)

			if !tt.check(err) {
				t.Errorf("unexpected error: %v", err)
			}

			if !reflect.DeepEqual(
				result,
				container.HealthCheckResult{},
			) {
				t.Errorf(
					"expected zero result, got %+v",
					result,
				)
			}
		})
	}
}

func TestContainerHealthCheckInvalidJSON(t *testing.T) {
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
			body: `{"Status":"healthy"`,
		},
		{
			name: "invalid status type",
			body: `{"Status":123}`,
		},
		{
			name: "invalid response type",
			body: `["healthy"]`,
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

			result, err := c.ContainerHealthCheck(
				context.Background(),
				"web",
			)

			if err == nil {
				t.Fatal("expected JSON decoding error")
			}

			if !reflect.DeepEqual(
				result,
				container.HealthCheckResult{},
			) {
				t.Errorf(
					"expected zero result, got %+v",
					result,
				)
			}
		})
	}
}

func TestContainerHealthCheckCanceled(t *testing.T) {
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

	result, err := c.ContainerHealthCheck(ctx, "web")

	if !errors.Is(err, context.Canceled) {
		t.Errorf(
			"error = %v, want context.Canceled",
			err,
		)
	}

	if !reflect.DeepEqual(
		result,
		container.HealthCheckResult{},
	) {
		t.Errorf("expected zero result, got %+v", result)
	}
}

func TestContainerHealthCheckCancelInFlight(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			close(started)

			select {
			case <-r.Context().Done():
			case <-release:
			}
		},
	))
	defer server.Close()
	defer close(release)

	c, err := client.New(client.WithHost(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	resultCh := make(chan error, 1)

	go func() {
		_, err := c.ContainerHealthCheck(ctx, "web")
		resultCh <- err
	}()

	select {
	case <-started:
	case <-ctx.Done():
		t.Fatal("request did not start")
	}

	cancel()

	select {
	case err := <-resultCh:
		if !errors.Is(err, context.Canceled) {
			t.Errorf(
				"error = %v, want context.Canceled",
				err,
			)
		}

	case <-time.After(5 * time.Second):
		t.Fatal("healthcheck request did not cancel")
	}
}
