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
	"github.com/dbuettgen/podkit/errdefs"

	"github.com/dbuettgen/podkit/client"
)

func TestWaitContainer(t *testing.T) {
	tests := []struct {
		name  string
		opts  container.WaitOptions
		query string
		body  string
		want  int32
	}{
		{
			name: "default options",
			body: "0",
			want: 0,
		},
		{
			name: "nonzero exit code",
			body: "137",
			want: 137,
		},
		{
			name: "exited condition",
			opts: container.WaitOptions{
				Conditions: []container.WaitCondition{
					container.WaitConditionExited,
				},
			},
			query: "condition=exited",
			body:  "1",
			want:  1,
		},
		{
			name: "running condition",
			opts: container.WaitOptions{
				Conditions: []container.WaitCondition{
					container.WaitConditionRunning,
				},
			},
			query: "condition=running",
			body:  "-1",
			want:  -1,
		},
		{
			name: "multiple conditions",
			opts: container.WaitOptions{
				Conditions: []container.WaitCondition{
					container.WaitConditionExited,
					container.WaitConditionStopped,
				},
				Interval: 250 * time.Millisecond,
			},
			query: "condition=exited&condition=stopped&interval=250ms",
			body:  "0",
			want:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					if r.Method != http.MethodPost {
						t.Errorf("method = %q, want POST", r.Method)
					}

					want := "/v5.0.0/libpod/containers/web/wait"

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

			got, err := c.WaitContainer(
				context.Background(),
				"web",
				tt.opts,
			)
			if err != nil {
				t.Fatal(err)
			}

			if got != tt.want {
				t.Errorf("exit code = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestWaitContainerAPIErrors(t *testing.T) {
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
					fmt.Fprint(w, `{"message":"wait failed"}`)
				},
			))
			defer server.Close()

			c, err := client.New(client.WithHost(server.URL))
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()

			got, err := c.WaitContainer(
				context.Background(),
				"web",
				container.WaitOptions{},
			)

			if !tt.check(err) {
				t.Errorf("unexpected error: %v", err)
			}

			if got != -1 {
				t.Errorf("exit code = %d, want -1", got)
			}
		})
	}
}

func TestWaitContainerInvalidJSON(t *testing.T) {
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

	got, err := c.WaitContainer(
		context.Background(),
		"web",
		container.WaitOptions{},
	)

	if err == nil {
		t.Fatal("expected JSON decoding error")
	}

	if got != -1 {
		t.Errorf("exit code = %d, want -1", got)
	}
}

func TestWaitContainerInvalidInterval(t *testing.T) {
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

	got, err := c.WaitContainer(
		context.Background(),
		"web",
		container.WaitOptions{
			Interval: -time.Second,
		},
	)

	if err == nil {
		t.Fatal("expected invalid interval error")
	}

	if got != -1 {
		t.Errorf("exit code = %d, want -1", got)
	}
}

func TestWaitContainerCanceled(t *testing.T) {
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

	got, err := c.WaitContainer(
		ctx,
		"web",
		container.WaitOptions{},
	)

	if !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want context.Canceled", err)
	}

	if got != -1 {
		t.Errorf("exit code = %d, want -1", got)
	}
}

func TestWaitContainerCancelInFlight(t *testing.T) {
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

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	type result struct {
		code int32
		err  error
	}

	results := make(chan result, 1)

	go func() {
		code, err := c.WaitContainer(
			ctx,
			"web",
			container.WaitOptions{},
		)

		results <- result{
			code: code,
			err:  err,
		}
	}()

	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("request did not start")
	}

	cancel()

	select {
	case got := <-results:
		if !errors.Is(got.err, context.Canceled) {
			t.Errorf(
				"error = %v, want context.Canceled",
				got.err,
			)
		}

		if got.code != -1 {
			t.Errorf("exit code = %d, want -1", got.code)
		}

	case <-time.After(5 * time.Second):
		t.Fatal("wait request did not return after cancellation")
	}
}
