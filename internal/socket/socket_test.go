package socket

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDiscover(t *testing.T) {
	tests := []struct {
		name       string
		uid        int
		runtimeDir string
		sockets    []string
		want       string
	}{
		{
			name:       "rootless runtime directory",
			uid:        1000,
			runtimeDir: "/custom/runtime",
			sockets: []string{
				"/custom/runtime/podman/podman.sock",
			},
			want: "unix:///custom/runtime/podman/podman.sock",
		},
		{
			name: "rootless fallback",
			uid:  1000,
			sockets: []string{
				"/run/user/1000/podman/podman.sock",
			},
			want: "unix:///run/user/1000/podman/podman.sock",
		},
		{
			name:       "runtime directory takes precedence",
			uid:        1000,
			runtimeDir: "/custom/runtime",
			sockets: []string{
				"/custom/runtime/podman/podman.sock",
				"/run/user/1000/podman/podman.sock",
			},
			want: "unix:///custom/runtime/podman/podman.sock",
		},
		{
			name:       "missing runtime socket",
			uid:        1000,
			runtimeDir: "/custom/runtime",
			sockets: []string{
				"/run/user/1000/podman/podman.sock",
			},
			want: "unix:///run/user/1000/podman/podman.sock",
		},
		{
			name:       "relative runtime directory",
			uid:        1000,
			runtimeDir: "relative",
			sockets: []string{
				"relative/podman/podman.sock",
			},
			want: "unix:///run/podman/podman.sock",
		},
		{
			name: "rootful",
			uid:  0,
			want: "unix:///run/podman/podman.sock",
		},
		{
			name: "no socket found",
			uid:  1000,
			want: "unix:///run/podman/podman.sock",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			exists := func(path string) bool {
				for _, socket := range tt.sockets {
					if path == socket {
						return true
					}
				}

				return false
			}

			got := discover(tt.uid, tt.runtimeDir, exists)

			if got != tt.want {
				t.Errorf("discover() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestIsSocketMissing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.sock")

	if isSocket(path) {
		t.Error("missing file was identified as a socket")
	}
}

func TestIsSocketRegularFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "podman.sock")

	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}

	if isSocket(path) {
		t.Error("regular file was identified as a socket")
	}
}
