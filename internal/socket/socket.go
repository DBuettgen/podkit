package socket

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
)

const DefaultPath = "/run/podman/podman.sock"

// Discover returns the endpoint of a local Podman socket.
func Discover() string {
	if runtime.GOOS != "linux" {
		return endpoint(DefaultPath)
	}

	return discover(
		os.Getuid(),
		os.Getenv("XDG_RUNTIME_DIR"),
		isSocket,
	)
}

func discover(uid int, runtimeDir string, exists func(string) bool) string {
	if uid != 0 {
		if filepath.IsAbs(runtimeDir) {
			path := filepath.Join(runtimeDir, "podman", "podman.sock")

			if exists(path) {
				return endpoint(path)
			}
		}

		path := fmt.Sprintf("/run/user/%d/podman/podman.sock", uid)

		if exists(path) {
			return endpoint(path)
		}
	}

	return endpoint(DefaultPath)
}

func isSocket(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}

	return info.Mode()&os.ModeSocket != 0
}

func endpoint(path string) string {
	return (&url.URL{
		Scheme: "unix",
		Path:   path,
	}).String()
}
