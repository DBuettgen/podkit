package client

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPing(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet {
				t.Errorf("unexpected method: %s", r.Method)
			}

			if r.URL.Path != "/_ping" {
				t.Errorf("unexpected path: %s", r.URL.Path)
			}

			w.Header().Set("API-Version", "1.41")
			w.Header().Set("Libpod-API-Version", "6.2.1")
			w.Header().Set("OSType", "linux")
			w.WriteHeader(http.StatusOK)

			_, _ = w.Write([]byte("OK"))
		},
	))
	defer server.Close()

	cli, err := New(WithHost(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()

	ping, err := cli.Ping(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	if ping.APIVersion != "1.41" {
		t.Errorf("unexpected API version: %q", ping.APIVersion)
	}

	if ping.LibpodAPIVersion != "6.2.1" {
		t.Errorf("unexpected Libpod version: %q", ping.LibpodAPIVersion)
	}

	if ping.OSType != "linux" {
		t.Errorf("unexpected OS type: %q", ping.OSType)
	}
}
