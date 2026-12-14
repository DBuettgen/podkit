package client

import (
	"net/url"
	"testing"
)

func TestEscapePath(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  string
	}{
		{
			name:  "empty",
			value: "",
			want:  "",
		},
		{
			name:  "container ID",
			value: "abc123def456",
			want:  "abc123def456",
		},
		{
			name:  "container name",
			value: "my-container",
			want:  "my-container",
		},
		{
			name:  "image reference",
			value: "docker.io/library/nginx:alpine",
			want:  "docker.io%2Flibrary%2Fnginx:alpine",
		},
		{
			name:  "registry with port",
			value: "localhost:5000/nginx:latest",
			want:  "localhost:5000%2Fnginx:latest",
		},
		{
			name:  "image digest",
			value: "nginx@sha256:abc123",
			want:  "nginx@sha256:abc123",
		},
		{
			name:  "space",
			value: "my container",
			want:  "my%20container",
		},
		{
			name:  "question mark",
			value: "name?force=true",
			want:  "name%3Fforce=true",
		},
		{
			name:  "fragment",
			value: "name#fragment",
			want:  "name%23fragment",
		},
		{
			name:  "percent",
			value: "name%value",
			want:  "name%25value",
		},
		{
			name:  "slash",
			value: "foo/bar",
			want:  "foo%2Fbar",
		},
		{
			name:  "dot",
			value: ".",
			want:  "%2E",
		},
		{
			name:  "double dot",
			value: "..",
			want:  "%2E%2E",
		},
		{
			name:  "unicode",
			value: "größe",
			want:  "gr%C3%B6%C3%9Fe",
		},
		{
			name:  "already escaped",
			value: "foo%2Fbar",
			want:  "foo%252Fbar",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := escapePath(tt.value)

			if got != tt.want {
				t.Errorf(
					"escapePath(%q) = %q, want %q",
					tt.value, got, tt.want,
				)
			}
		})
	}
}

func TestEscapePathRoundTrip(t *testing.T) {
	values := []string{
		"my-container",
		"docker.io/library/nginx:alpine",
		"localhost:5000/nginx:latest",
		"nginx@sha256:abc123",
		"name?force=true",
		"name#fragment",
		"foo%2Fbar",
		".",
		"..",
		"größe",
	}

	for _, value := range values {
		t.Run(value, func(t *testing.T) {
			escaped := escapePath(value)

			decoded, err := url.PathUnescape(escaped)
			if err != nil {
				t.Fatal(err)
			}

			if decoded != value {
				t.Errorf(
					"decoded = %q, want %q",
					decoded, value,
				)
			}
		})
	}
}
