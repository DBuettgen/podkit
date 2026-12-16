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

func TestInspectContainer(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet {
				t.Errorf("method = %q, want GET", r.Method)
			}

			want := "/v5.0.0/libpod/containers/web/json"

			if r.URL.Path != want {
				t.Errorf("path = %q, want %q", r.URL.Path, want)
			}

			w.Header().Set("Content-Type", "application/json")

			fmt.Fprint(w, `{
				"Id": "0123456789abcdef",
				"Name": "web",
				"Created": "2025-01-01T12:00:00Z",
				"Image": "sha256:abc123",
				"ImageName": "docker.io/library/nginx:alpine",
				"State": {
					"Status": "running",
					"Running": true,
					"Pid": 1234,
					"ExitCode": 0,
					"StartedAt": "2025-01-01T12:00:01Z",
					"Health": {
						"Status": "healthy",
						"FailingStreak": 0
					}
				},
				"Config": {
					"Hostname": "web",
					"Entrypoint": ["/docker-entrypoint.sh"],
					"Cmd": ["nginx", "-g", "daemon off;"],
					"Env": ["APP_ENV=production"],
					"Labels": {
						"app": "nginx"
					}
				},
				"HostConfig": {
					"Memory": 536870912,
					"CpuPeriod": 100000,
					"CpuQuota": 200000,
					"RestartPolicy": {
						"Name": "unless-stopped",
						"MaximumRetryCount": 0
					}
				},
				"Mounts": [
					{
						"Type": "volume",
						"Name": "web-data",
						"Source": "/var/lib/containers/storage/volumes/web-data/_data",
						"Destination": "/data",
						"RW": true
					}
				],
				"NetworkSettings": {
					"Ports": {
						"80/tcp": [
							{
								"HostIp": "127.0.0.1",
								"HostPort": "8080"
							}
						]
					},
					"Networks": {
						"podman": {
							"IPAddress": "10.88.0.2",
							"Gateway": "10.88.0.1",
							"IPPrefixLen": 16
						}
					}
				}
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

	got, err := c.InspectContainer(context.Background(), "web")
	if err != nil {
		t.Fatal(err)
	}

	if got.ID != "0123456789abcdef" {
		t.Errorf("ID = %q", got.ID)
	}

	if got.Name != "web" {
		t.Errorf("Name = %q, want web", got.Name)
	}

	if got.Created.IsZero() {
		t.Error("expected creation timestamp")
	}

	if got.State == nil {
		t.Fatal("expected container state")
	}

	if !got.State.Running {
		t.Error("expected running container")
	}

	if got.State.PID != 1234 {
		t.Errorf("PID = %d, want 1234", got.State.PID)
	}

	if got.State.Health == nil {
		t.Fatal("expected health status")
	}

	if got.State.Health.Status != "healthy" {
		t.Errorf("Health.Status = %q", got.State.Health.Status)
	}

	if got.Config == nil {
		t.Fatal("expected container config")
	}

	if len(got.Config.Entrypoint) != 1 ||
		got.Config.Entrypoint[0] != "/docker-entrypoint.sh" {
		t.Errorf("Entrypoint = %v", got.Config.Entrypoint)
	}

	if got.Config.Labels["app"] != "nginx" {
		t.Errorf("Labels = %v", got.Config.Labels)
	}

	if got.HostConfig == nil {
		t.Fatal("expected host config")
	}

	if got.HostConfig.Memory != 536870912 {
		t.Errorf("Memory = %d", got.HostConfig.Memory)
	}

	if got.HostConfig.CPUQuota != 200000 {
		t.Errorf("CPUQuota = %d", got.HostConfig.CPUQuota)
	}

	if got.HostConfig.RestartPolicy.Name != "unless-stopped" {
		t.Errorf("RestartPolicy = %v", got.HostConfig.RestartPolicy)
	}

	if len(got.Mounts) != 1 {
		t.Fatalf("len(Mounts) = %d, want 1", len(got.Mounts))
	}

	if got.Mounts[0].Destination != "/data" {
		t.Errorf("Destination = %q", got.Mounts[0].Destination)
	}

	if got.NetworkSettings == nil {
		t.Fatal("expected network settings")
	}

	network := got.NetworkSettings.Networks["podman"]

	if network == nil {
		t.Fatal("expected podman network")
	}

	if network.IPAddress != "10.88.0.2" {
		t.Errorf("IPAddress = %q", network.IPAddress)
	}

	ports := got.NetworkSettings.Ports["80/tcp"]

	if len(ports) != 1 {
		t.Fatalf("len(ports) = %d, want 1", len(ports))
	}

	if ports[0].HostPort != "8080" {
		t.Errorf("HostPort = %q", ports[0].HostPort)
	}
}

func TestInspectContainerLegacyEntrypoint(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprint(w, `{
				"Id": "abc123",
				"Config": {
					"Entrypoint": "/bin/sh"
				}
			}`)
		},
	))
	defer server.Close()

	c, err := client.New(client.WithHost(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	got, err := c.InspectContainer(context.Background(), "abc123")
	if err != nil {
		t.Fatal(err)
	}

	if got.Config == nil {
		t.Fatal("expected config")
	}

	if len(got.Config.Entrypoint) != 1 ||
		got.Config.Entrypoint[0] != "/bin/sh" {
		t.Errorf("Entrypoint = %v", got.Config.Entrypoint)
	}
}

func TestInspectContainerNotFound(t *testing.T) {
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

	_, err = c.InspectContainer(context.Background(), "missing")

	if !errdefs.IsNotFound(err) {
		t.Errorf("expected not found error, got %v", err)
	}
}

func TestInspectContainerInvalidJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprint(w, `invalid json`)
		},
	))
	defer server.Close()

	c, err := client.New(client.WithHost(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	_, err = c.InspectContainer(context.Background(), "web")

	if err == nil {
		t.Fatal("expected JSON decoding error")
	}
}

func TestInspectContainerCanceled(t *testing.T) {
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

	_, err = c.InspectContainer(ctx, "web")

	if !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want context.Canceled", err)
	}
}
