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

func TestContainerTop(t *testing.T) {
	tests := []struct {
		name  string
		opts  container.TopOptions
		query string
		body  string
		want  container.TopResponse
	}{
		{
			name:  "default descriptors",
			query: "stream=false",
			body: `{
				"Titles": ["USER", "PID", "PPID", "COMMAND"],
				"Processes": [
					["root", "1", "0", "nginx: master process"],
					["nginx", "8", "1", "nginx: worker process"]
				]
			}`,
			want: container.TopResponse{
				Titles: []string{
					"USER",
					"PID",
					"PPID",
					"COMMAND",
				},
				Processes: [][]string{
					{"root", "1", "0", "nginx: master process"},
					{"nginx", "8", "1", "nginx: worker process"},
				},
			},
		},
		{
			name: "single descriptor",
			opts: container.TopOptions{
				Descriptors: []string{"pid"},
			},
			query: "ps_args=pid&stream=false",
			body: `{
				"Titles": ["PID"],
				"Processes": [
					["1"],
					["8"]
				]
			}`,
			want: container.TopResponse{
				Titles: []string{"PID"},
				Processes: [][]string{
					{"1"},
					{"8"},
				},
			},
		},
		{
			name: "custom descriptors",
			opts: container.TopOptions{
				Descriptors: []string{
					"pid",
					"user",
					"pcpu",
					"args",
				},
			},
			query: "ps_args=pid%2Cuser%2Cpcpu%2Cargs&stream=false",
			body: `{
				"Titles": ["PID", "USER", "%CPU", "COMMAND"],
				"Processes": [
					["1", "root", "0.000", "nginx: master process"],
					["8", "nginx", "0.012", "nginx: worker process"]
				]
			}`,
			want: container.TopResponse{
				Titles: []string{
					"PID",
					"USER",
					"%CPU",
					"COMMAND",
				},
				Processes: [][]string{
					{"1", "root", "0.000", "nginx: master process"},
					{"8", "nginx", "0.012", "nginx: worker process"},
				},
			},
		},
		{
			name: "host descriptors",
			opts: container.TopOptions{
				Descriptors: []string{
					"pid",
					"hpid",
					"huser",
				},
			},
			query: "ps_args=pid%2Chpid%2Chuser&stream=false",
			body: `{
				"Titles": ["PID", "HPID", "HUSER"],
				"Processes": [
					["1", "12345", "user"]
				]
			}`,
			want: container.TopResponse{
				Titles: []string{
					"PID",
					"HPID",
					"HUSER",
				},
				Processes: [][]string{
					{"1", "12345", "user"},
				},
			},
		},
		{
			name:  "empty process list",
			query: "stream=false",
			body: `{
				"Titles": ["PID", "COMMAND"],
				"Processes": []
			}`,
			want: container.TopResponse{
				Titles:    []string{"PID", "COMMAND"},
				Processes: [][]string{},
			},
		},
		{
			name:  "unknown response fields",
			query: "stream=false",
			body: `{
				"Titles": ["PID"],
				"Processes": [["1"]],
				"FutureField": true
			}`,
			want: container.TopResponse{
				Titles: []string{"PID"},
				Processes: [][]string{
					{"1"},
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

					want := "/v5.0.0/libpod/containers/web/top"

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

			result, err := c.ContainerTop(
				context.Background(),
				"web",
				tt.opts,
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
		})
	}
}

func TestContainerTopAPIErrors(t *testing.T) {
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
						`{"message":"container top failed"}`,
					)
				},
			))
			defer server.Close()

			c, err := client.New(client.WithHost(server.URL))
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()

			result, err := c.ContainerTop(
				context.Background(),
				"web",
				container.TopOptions{},
			)

			if !tt.check(err) {
				t.Errorf("unexpected error: %v", err)
			}

			if !reflect.DeepEqual(
				result,
				container.TopResponse{},
			) {
				t.Errorf("expected zero response, got %+v", result)
			}
		})
	}
}

func TestContainerTopInvalidJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprint(w, "invalid json")
		},
	))
	defer server.Close()

	c, err := client.New(client.WithHost(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	result, err := c.ContainerTop(
		context.Background(),
		"web",
		container.TopOptions{},
	)

	if err == nil {
		t.Fatal("expected JSON decoding error")
	}

	if !reflect.DeepEqual(
		result,
		container.TopResponse{},
	) {
		t.Errorf("expected zero response, got %+v", result)
	}
}

func TestContainerTopCanceled(t *testing.T) {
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

	result, err := c.ContainerTop(
		ctx,
		"web",
		container.TopOptions{},
	)

	if !errors.Is(err, context.Canceled) {
		t.Errorf(
			"error = %v, want context.Canceled",
			err,
		)
	}

	if !reflect.DeepEqual(
		result,
		container.TopResponse{},
	) {
		t.Errorf("expected zero response, got %+v", result)
	}
}
