package client

import (
	"net/http"
	"testing"
)

func TestWithHost(t *testing.T) {
	host := "unix:///tmp/podman.sock"

	cli, err := New(WithHost(host))
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()

	if got := cli.Host(); got != host {
		t.Errorf("Host() = %q, want %q", got, host)
	}
}

func TestWithVersion(t *testing.T) {
	cli, err := New(WithVersion("v6.2.1"))
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()

	if got := cli.ClientVersion(); got != "6.2.1" {
		t.Errorf("ClientVersion() = %q, want 6.2.1", got)
	}

	if !cli.manualVersion {
		t.Error("expected manual version")
	}
}

func TestWithHTTPClient(t *testing.T) {
	httpClient := &http.Client{}

	cli, err := New(WithHTTPClient(httpClient))
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()

	if cli.httpClient != httpClient {
		t.Error("custom HTTP client was not retained")
	}
}

func TestWithAPIVersionNegotiation(t *testing.T) {
	cli, err := New(WithAPIVersionNegotiation())
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()

	if !cli.negotiate {
		t.Error("API version negotiation is disabled")
	}
}

func TestFromEnv(t *testing.T) {
	t.Setenv("CONTAINER_HOST", "unix:///tmp/podman.sock")
	t.Setenv("PODMAN_API_VERSION", "6.2.1")

	cli, err := New(FromEnv)
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()

	if got := cli.Host(); got != "unix:///tmp/podman.sock" {
		t.Errorf("unexpected host: %q", got)
	}

	if got := cli.ClientVersion(); got != "6.2.1" {
		t.Errorf("unexpected version: %q", got)
	}
}

func TestInvalidOptions(t *testing.T) {
	tests := []struct {
		name string
		opt  Option
	}{
		{"empty host", WithHost("")},
		{"empty version", WithVersion("")},
		{"nil HTTP client", WithHTTPClient(nil)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := New(tt.opt)
			if err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestWithInvalidVersion(t *testing.T) {
	tests := []string{
		"invalid",
		"6.2",
		"6.2.1.0",
		"-6.2.1",
	}

	for _, value := range tests {
		t.Run(value, func(t *testing.T) {
			if _, err := New(WithVersion(value)); err == nil {
				t.Errorf("expected an error for %q", value)
			}
		})
	}
}
