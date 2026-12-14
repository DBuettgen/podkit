package client

import (
	"testing"

	"github.com/dbuettgen/podkit/internal/socket"
)

func TestNew(t *testing.T) {
	cli, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()

	if got, want := cli.Host(), socket.Discover(); got != want {
		t.Errorf("Host() = %q, want %q", got, want)
	}

	if got := cli.ClientVersion(); got != DefaultAPIVersion {
		t.Errorf("ClientVersion() = %q, want %q", got, DefaultAPIVersion)
	}

	if cli.httpClient == nil {
		t.Fatal("HTTP client is nil")
	}
}

func TestNewInvalidHost(t *testing.T) {
	_, err := New(WithHost("invalid://localhost"))
	if err == nil {
		t.Fatal("expected an error for unsupported scheme")
	}
}

func TestNewExplicitHost(t *testing.T) {
	const host = "unix:///tmp/custom-podman.sock"

	cli, err := New(WithHost(host))
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()

	if got := cli.Host(); got != host {
		t.Errorf("Host() = %q, want %q", got, host)
	}
}

func TestClose(t *testing.T) {
	cli, err := New()
	if err != nil {
		t.Fatal(err)
	}

	if err := cli.Close(); err != nil {
		t.Fatal(err)
	}

	if err := cli.Close(); err != nil {
		t.Fatal(err)
	}
}
