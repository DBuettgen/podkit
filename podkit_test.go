package podkit_test

import (
	"net/http"
	"testing"

	"github.com/dbuettgen/podkit"
)

func TestNew(t *testing.T) {
	const host = "unix:///tmp/podman.sock"

	cli, err := podkit.New(
		podkit.WithHost(host),
		podkit.WithVersion("v6.2.1"),
		podkit.WithAPIVersionNegotiation(),
		podkit.WithHTTPClient(&http.Client{}),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()

	if got := cli.Host(); got != host {
		t.Errorf("Host() = %q, want %q", got, host)
	}

	if got := cli.ClientVersion(); got != "6.2.1" {
		t.Errorf("ClientVersion() = %q, want 6.2.1", got)
	}
}

func TestFromEnv(t *testing.T) {
	const host = "unix:///tmp/env-podman.sock"

	t.Setenv("CONTAINER_HOST", host)
	t.Setenv("PODMAN_API_VERSION", "6.2.1")

	cli, err := podkit.New(podkit.FromEnv)
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()

	if got := cli.Host(); got != host {
		t.Errorf("Host() = %q, want %q", got, host)
	}

	if got := cli.ClientVersion(); got != "6.2.1" {
		t.Errorf("ClientVersion() = %q, want 6.2.1", got)
	}
}

func TestNewInvalidHost(t *testing.T) {
	_, err := podkit.New(
		podkit.WithHost("invalid://localhost"),
	)
	if err == nil {
		t.Fatal("expected an error for unsupported scheme")
	}
}
