package transport

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/url"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name    string
		host    string
		wantErr bool
	}{
		{"unix", "unix:///tmp/podman.sock", false},
		{"tcp", "tcp://localhost:8080", false},
		{"http", "http://localhost:8080", false},
		{"https", "https://localhost:8443", false},
		{"empty unix path", "unix://", true},
		{"empty tcp host", "tcp://", true},
		{"empty http host", "http://", true},
		{"unsupported scheme", "ftp://localhost", true},
		{"missing scheme", "/tmp/podman.sock", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			endpoint, err := url.Parse(tt.host)
			if err != nil {
				t.Fatal(err)
			}

			tr, err := New(endpoint)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected an error")
				}
				return
			}

			if err != nil {
				t.Fatal(err)
			}

			if tr == nil {
				t.Fatal("transport is nil")
			}

			defer tr.CloseIdleConnections()

			if tr.DialContext == nil {
				t.Error("DialContext is nil")
			}
		})
	}
}

func TestUnixTransport(t *testing.T) {
	endpoint, err := url.Parse("unix:///tmp/podman.sock")
	if err != nil {
		t.Fatal(err)
	}

	tr, err := New(endpoint)
	if err != nil {
		t.Fatal(err)
	}
	defer tr.CloseIdleConnections()

	if !tr.DisableCompression {
		t.Error("compression should be disabled")
	}

	if tr.ForceAttemptHTTP2 {
		t.Error("HTTP/2 should be disabled")
	}
}

func TestTCPTransport(t *testing.T) {
	endpoint, err := url.Parse("tcp://localhost:8080")
	if err != nil {
		t.Fatal(err)
	}

	tr, err := New(endpoint)
	if err != nil {
		t.Fatal(err)
	}
	defer tr.CloseIdleConnections()

	if !tr.ForceAttemptHTTP2 {
		t.Error("HTTP/2 should be enabled")
	}

	if tr.MaxIdleConns != 100 {
		t.Errorf("unexpected MaxIdleConns: %d", tr.MaxIdleConns)
	}

	if tr.IdleConnTimeout != 90*time.Second {
		t.Errorf("unexpected IdleConnTimeout: %v", tr.IdleConnTimeout)
	}
}

func TestUnixSocketConnection(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix socket test is not supported on Windows")
	}

	socketPath := filepath.Join(t.TempDir(), "podman.sock")

	listener, err := net.Listen("unix", socketPath)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	server := &http.Server{
		Handler: http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/_ping" {
					t.Errorf("unexpected path: %q", r.URL.Path)
				}

				_, _ = io.WriteString(w, "OK")
			},
		),
	}

	go func() {
		_ = server.Serve(listener)
	}()
	defer server.Close()

	endpoint := &url.URL{
		Scheme: "unix",
		Path:   socketPath,
	}

	tr, err := New(endpoint)
	if err != nil {
		t.Fatal(err)
	}
	defer tr.CloseIdleConnections()

	client := &http.Client{
		Transport: tr,
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		"http://localhost/_ping",
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}

	if string(body) != "OK" {
		t.Errorf("unexpected response: %q", body)
	}
}
