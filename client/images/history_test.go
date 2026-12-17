package images_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/dbuettgen/podkit/api/types/image"
	"github.com/dbuettgen/podkit/client"
)

func TestHistoryImage(t *testing.T) {
	const response = `[
		{
			"Id": "image-id",
			"Created": 1700000000,
			"CreatedBy": "COPY payload.txt /payload.txt",
			"Tags": ["localhost/example:latest"],
			"Size": 4096,
			"Comment": "build step",
			"UnknownField": true
		},
		{
			"Id": "<missing>",
			"Created": 1699999999,
			"CreatedBy": "FROM scratch",
			"Tags": null,
			"Size": 0,
			"Comment": ""
		}
	]`

	expected := []image.HistoryEntry{
		{
			ID:        "image-id",
			Created:   1700000000,
			CreatedBy: "COPY payload.txt /payload.txt",
			Tags:      []string{"localhost/example:latest"},
			Size:      4096,
			Comment:   "build step",
		},
		{
			ID:        "<missing>",
			Created:   1699999999,
			CreatedBy: "FROM scratch",
		},
	}

	tests := []struct {
		name      string
		reference string
	}{
		{
			name:      "image name",
			reference: "localhost/example:latest",
		},
		{
			name:      "image ID",
			reference: strings.Repeat("a", 64),
		},
		{
			name:      "registry reference",
			reference: "registry.example:5000/team/example:stable",
		},
		{
			name:      "digest reference",
			reference: "docker.io/library/example@sha256:" + strings.Repeat("b", 64),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					if r.Method != http.MethodGet {
						t.Errorf("unexpected method: %s", r.Method)
					}

					wantPath := "/libpod/images/" +
						url.PathEscape(tt.reference) +
						"/history"

					if !strings.HasSuffix(r.URL.EscapedPath(), wantPath) {
						t.Errorf(
							"path = %q, want suffix %q",
							r.URL.EscapedPath(),
							wantPath,
						)
					}

					if r.URL.RawQuery != "" {
						t.Errorf("unexpected query: %s", r.URL.RawQuery)
					}

					w.Header().Set("Content-Type", "application/json")
					_, _ = io.WriteString(w, response)
				},
			))
			defer server.Close()

			cli, err := client.New(client.WithHost(server.URL))
			if err != nil {
				t.Fatal(err)
			}
			defer cli.Close()

			history, err := cli.Images().History(
				context.Background(),
				tt.reference,
			)
			if err != nil {
				t.Fatal(err)
			}

			if !reflect.DeepEqual(history, expected) {
				t.Errorf("history = %#v, want %#v", history, expected)
			}
		})
	}
}

func TestHistoryImageResponses(t *testing.T) {
	tests := []struct {
		name     string
		status   int
		body     string
		expected []image.HistoryEntry
		wantErr  bool
	}{
		{
			name:     "empty history",
			status:   http.StatusOK,
			body:     `[]`,
			expected: []image.HistoryEntry{},
		},
		{
			name:   "null history",
			status: http.StatusOK,
			body:   `null`,
		},
		{
			name:    "missing image",
			status:  http.StatusNotFound,
			body:    `{"message":"image not found","response":404}`,
			wantErr: true,
		},
		{
			name:    "server error",
			status:  http.StatusInternalServerError,
			body:    `{"message":"internal error","response":500}`,
			wantErr: true,
		},
		{
			name:    "malformed response",
			status:  http.StatusOK,
			body:    `[{"Id":`,
			wantErr: true,
		},
		{
			name:    "invalid field type",
			status:  http.StatusOK,
			body:    `[{"Size":"invalid"}]`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(tt.status)
					_, _ = io.WriteString(w, tt.body)
				},
			))
			defer server.Close()

			cli, err := client.New(client.WithHost(server.URL))
			if err != nil {
				t.Fatal(err)
			}
			defer cli.Close()

			history, err := cli.Images().History(
				context.Background(),
				"localhost/example:latest",
			)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}

				if history != nil {
					t.Errorf("expected nil history, got %#v", history)
				}

				if tt.status != http.StatusOK {
					var apiErr *client.APIError

					if !errors.As(err, &apiErr) {
						t.Fatalf("expected APIError, got %v", err)
					}

					if apiErr.StatusCode != tt.status {
						t.Errorf("unexpected status: %d", apiErr.StatusCode)
					}
				}

				return
			}

			if err != nil {
				t.Fatal(err)
			}

			if !reflect.DeepEqual(history, tt.expected) {
				t.Errorf("history = %#v, want %#v", history, tt.expected)
			}
		})
	}
}

func TestHistoryImageCanceledContext(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			t.Error("unexpected request with canceled context")
		},
	))
	defer server.Close()

	cli, err := client.New(client.WithHost(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	history, err := cli.Images().History(
		ctx,
		"localhost/example:latest",
	)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context cancellation, got %v", err)
	}

	if history != nil {
		t.Errorf("expected nil history, got %#v", history)
	}
}
