package containers_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/dbuettgen/podkit/api/types/container"
	"github.com/dbuettgen/podkit/errdefs"

	"github.com/dbuettgen/podkit/client"
)

func TestContainerStats(t *testing.T) {
	tests := []struct {
		name  string
		opts  container.StatsOptions
		query string
	}{
		{
			name:  "default options",
			query: "all=false&stream=false",
		},
		{
			name: "single container",
			opts: container.StatsOptions{
				Containers: []string{"web"},
			},
			query: "all=false&containers=web&stream=false",
		},
		{
			name: "multiple containers",
			opts: container.StatsOptions{
				Containers: []string{"web", "db"},
			},
			query: "all=false&containers=web&containers=db&stream=false",
		},
		{
			name: "all containers",
			opts: container.StatsOptions{
				All: true,
			},
			query: "all=true&stream=false",
		},
		{
			name: "stream",
			opts: container.StatsOptions{
				Stream: true,
			},
			query: "all=false&stream=true",
		},
		{
			name: "custom interval",
			opts: container.StatsOptions{
				Stream:   true,
				Interval: 2,
			},
			query: "all=false&interval=2&stream=true",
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

					want := "/v5.0.0/libpod/containers/stats"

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

					fmt.Fprint(w, `{
						"Error": null,
						"Stats": [
							{
								"ContainerID": "abc123",
								"Name": "web",
								"CPU": 12.5,
								"AvgCPU": 8.5,
								"CPUNano": 1000000000,
								"CPUSystemNano": 500000000,
								"SystemNano": 1700000000000000000,
								"MemUsage": 104857600,
								"MemLimit": 1073741824,
								"MemPerc": 9.765625,
								"Network": {
									"eth0": {
										"RxBytes": 1024,
										"TxBytes": 2048,
										"RxPackets": 10,
										"TxPackets": 20
									}
								},
								"BlockInput": 4096,
								"BlockOutput": 8192,
								"PIDs": 5,
								"UpTime": 1000000000,
								"Duration": 1000000000
							}
						]
					}`)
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

			stream, err := c.ContainerStats(
				context.Background(),
				tt.opts,
			)
			if err != nil {
				t.Fatal(err)
			}
			defer stream.Close()

			report, err := stream.Next()
			if err != nil {
				t.Fatal(err)
			}

			if len(report.Stats) != 1 {
				t.Fatalf(
					"stats count = %d, want 1",
					len(report.Stats),
				)
			}

			stats := report.Stats[0]

			if stats.ContainerID != "abc123" {
				t.Errorf(
					"container ID = %q",
					stats.ContainerID,
				)
			}

			if stats.Name != "web" {
				t.Errorf("name = %q", stats.Name)
			}

			if stats.CPU != 12.5 {
				t.Errorf("CPU = %f, want 12.5", stats.CPU)
			}

			if stats.AvgCPU != 8.5 {
				t.Errorf("average CPU = %f", stats.AvgCPU)
			}

			if stats.MemUsage != 104857600 {
				t.Errorf("memory usage = %d", stats.MemUsage)
			}

			if stats.MemLimit != 1073741824 {
				t.Errorf("memory limit = %d", stats.MemLimit)
			}

			if stats.MemPerc != 9.765625 {
				t.Errorf("memory percentage = %f", stats.MemPerc)
			}

			if stats.PIDs != 5 {
				t.Errorf("PIDs = %d, want 5", stats.PIDs)
			}

			if stats.BlockInput != 4096 {
				t.Errorf("block input = %d", stats.BlockInput)
			}

			if stats.BlockOutput != 8192 {
				t.Errorf("block output = %d", stats.BlockOutput)
			}

			if stats.UpTime != time.Second {
				t.Errorf("uptime = %s", stats.UpTime)
			}

			network, ok := stats.Network["eth0"]
			if !ok {
				t.Fatal("missing eth0 statistics")
			}

			if network.RxBytes != 1024 {
				t.Errorf("received bytes = %d", network.RxBytes)
			}

			if network.TxBytes != 2048 {
				t.Errorf("transmitted bytes = %d", network.TxBytes)
			}

			_, err = stream.Next()

			if !errors.Is(err, io.EOF) {
				t.Errorf("error = %v, want io.EOF", err)
			}
		})
	}
}

func TestContainerStatsMultipleContainers(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprint(w, `{
				"Error": null,
				"Stats": [
					{
						"ContainerID": "abc123",
						"Name": "web",
						"CPU": 5.0
					},
					{
						"ContainerID": "def456",
						"Name": "db",
						"CPU": 10.0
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

	stream, err := c.ContainerStats(
		context.Background(),
		container.StatsOptions{
			Containers: []string{"web", "db"},
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()

	report, err := stream.Next()
	if err != nil {
		t.Fatal(err)
	}

	if len(report.Stats) != 2 {
		t.Fatalf("stats count = %d, want 2", len(report.Stats))
	}

	if report.Stats[0].Name != "web" {
		t.Errorf("unexpected first container: %+v", report.Stats[0])
	}

	if report.Stats[1].Name != "db" {
		t.Errorf("unexpected second container: %+v", report.Stats[1])
	}
}

func TestContainerStatsEmptyReport(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprint(w, `{"Error":null,"Stats":[]}`)
		},
	))
	defer server.Close()

	c, err := client.New(client.WithHost(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	stream, err := c.ContainerStats(
		context.Background(),
		container.StatsOptions{},
	)
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()

	report, err := stream.Next()
	if err != nil {
		t.Fatal(err)
	}

	if len(report.Stats) != 0 {
		t.Errorf("expected empty report, got %+v", report)
	}
}

func TestContainerStatsAPIErrors(t *testing.T) {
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

					fmt.Fprint(
						w,
						`{"message":"stats request failed"}`,
					)
				},
			))
			defer server.Close()

			c, err := client.New(client.WithHost(server.URL))
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()

			stream, err := c.ContainerStats(
				context.Background(),
				container.StatsOptions{},
			)

			if stream != nil {
				stream.Close()
				t.Error("expected nil stream")
			}

			if !tt.check(err) {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestContainerStatsReportError(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{
			name: "string error",
			body: `{"Error":"stats failed","Stats":null}`,
		},
		{
			name: "object error",
			body: `{"Error":{"message":"stats failed"},"Stats":null}`,
		},
		{
			name: "empty error object",
			body: `{"Error":{},"Stats":null}`,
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

			stream, err := c.ContainerStats(
				context.Background(),
				container.StatsOptions{},
			)
			if err != nil {
				t.Fatal(err)
			}
			defer stream.Close()

			report, err := stream.Next()

			if err == nil {
				t.Fatal("expected report error")
			}

			if len(report.Error) == 0 {
				t.Error("expected raw report error")
			}

			if errdefs.IsSystem(err) {
				t.Error("report error must not be an HTTP error")
			}
		})
	}
}

func TestContainerStatsInvalidJSON(t *testing.T) {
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

	stream, err := c.ContainerStats(
		context.Background(),
		container.StatsOptions{},
	)
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()

	_, err = stream.Next()

	if err == nil {
		t.Fatal("expected JSON decoding error")
	}
}

func TestContainerStatsInvalidInterval(t *testing.T) {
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

	stream, err := c.ContainerStats(
		context.Background(),
		container.StatsOptions{
			Interval: -1,
		},
	)

	if err == nil {
		t.Fatal("expected invalid interval error")
	}

	if stream != nil {
		stream.Close()
		t.Error("expected nil stream")
	}
}

func TestContainerStatsCanceled(t *testing.T) {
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

	stream, err := c.ContainerStats(
		ctx,
		container.StatsOptions{},
	)

	if stream != nil {
		stream.Close()
		t.Error("expected nil stream")
	}

	if !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want context.Canceled", err)
	}
}

func TestContainerStatsStreaming(t *testing.T) {
	release := make(chan struct{})

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			fmt.Fprintln(w, `{
				"Stats":[{"Name":"web","CPU":10.0}]
			}`)

			w.(http.Flusher).Flush()

			select {
			case <-release:
			case <-r.Context().Done():
				return
			}

			fmt.Fprintln(w, `{
				"Stats":[{"Name":"web","CPU":20.0}]
			}`)
		},
	))
	defer server.Close()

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

	stream, err := c.ContainerStats(
		ctx,
		container.StatsOptions{
			Stream: true,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()

	first, err := stream.Next()
	if err != nil {
		t.Fatal(err)
	}

	if len(first.Stats) != 1 || first.Stats[0].CPU != 10 {
		t.Errorf("unexpected first report: %+v", first)
	}

	close(release)

	second, err := stream.Next()
	if err != nil {
		t.Fatal(err)
	}

	if len(second.Stats) != 1 || second.Stats[0].CPU != 20 {
		t.Errorf("unexpected second report: %+v", second)
	}

	_, err = stream.Next()

	if !errors.Is(err, io.EOF) {
		t.Errorf("error = %v, want io.EOF", err)
	}
}

func TestContainerStatsCancelInFlight(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintln(w, `{
				"Stats":[{"Name":"web","CPU":10.0}]
			}`)

			w.(http.Flusher).Flush()

			<-r.Context().Done()
		},
	))
	defer server.Close()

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

	stream, err := c.ContainerStats(
		ctx,
		container.StatsOptions{
			Stream: true,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()

	if _, err := stream.Next(); err != nil {
		t.Fatal(err)
	}

	cancel()

	_, err = stream.Next()

	if !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want context.Canceled", err)
	}
}

func TestContainerStatsClose(t *testing.T) {
	closed := make(chan struct{})

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			defer close(closed)

			fmt.Fprintln(w, `{"Stats":[]}`)

			w.(http.Flusher).Flush()

			<-r.Context().Done()
		},
	))
	defer server.Close()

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

	stream, err := c.ContainerStats(
		ctx,
		container.StatsOptions{
			Stream: true,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()

	if err := stream.Close(); err != nil {
		t.Fatal(err)
	}

	select {
	case <-closed:
	case <-time.After(3 * time.Second):
		t.Fatal("server connection did not close")
	}
}
