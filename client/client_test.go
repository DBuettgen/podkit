package client

import "testing"

func TestNew(t *testing.T) {
	cli, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()

	if got := cli.Host(); got != DefaultHost {
		t.Errorf("Host() = %q, want %q", got, DefaultHost)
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
