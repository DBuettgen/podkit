package client

import (
	"net/http"
	"testing"
)

func TestNewAPIError(t *testing.T) {
	body := []byte(`{
		"message": "container not found",
		"cause": "no such container"
	}`)

	err := newAPIError(
		http.StatusNotFound,
		http.MethodGet,
		"/libpod/containers/test/json",
		body,
	)

	if err.StatusCode != http.StatusNotFound {
		t.Errorf("unexpected status code: %d", err.StatusCode)
	}

	if err.Method != http.MethodGet {
		t.Errorf("unexpected method: %q", err.Method)
	}

	if err.Path != "/libpod/containers/test/json" {
		t.Errorf("unexpected path: %q", err.Path)
	}

	if err.Message != "container not found" {
		t.Errorf("unexpected message: %q", err.Message)
	}

	if err.Cause != "no such container" {
		t.Errorf("unexpected cause: %q", err.Cause)
	}
}

func TestAPIErrorError(t *testing.T) {
	tests := []struct {
		name string
		body string
		want string
	}{
		{
			name: "message and cause",
			body: `{"message":"not found","cause":"missing container"}`,
			want: "GET /test: status 404: not found: missing container",
		},
		{
			name: "message only",
			body: `{"message":"not found"}`,
			want: "GET /test: status 404: not found",
		},
		{
			name: "duplicate cause",
			body: `{"message":"not found","cause":"not found"}`,
			want: "GET /test: status 404: not found",
		},
		{
			name: "plain text",
			body: "not found",
			want: "GET /test: status 404: not found",
		},
		{
			name: "empty body",
			body: "",
			want: "GET /test: status 404",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := newAPIError(
				http.StatusNotFound,
				http.MethodGet,
				"/test",
				[]byte(tt.body),
			)

			if got := err.Error(); got != tt.want {
				t.Errorf("Error() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestAPIErrorHTTPStatusCode(t *testing.T) {
	err := &APIError{
		StatusCode: http.StatusConflict,
	}

	if got := err.HTTPStatusCode(); got != http.StatusConflict {
		t.Errorf("HTTPStatusCode() = %d, want %d",
			got, http.StatusConflict)
	}
}
