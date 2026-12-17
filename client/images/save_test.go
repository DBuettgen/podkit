package images_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/dbuettgen/podkit/api/types/image"
	"github.com/dbuettgen/podkit/client"
)

func TestSaveImage(t *testing.T) {
	enabled := true
	disabled := false

	payload := []byte{0, 1, 2, 255, 17, 0, 42}

	tests := []struct {
		name      string
		source    string
		options   image.SaveOptions
		wantQuery url.Values
		status    int
	}{
		{
			name:      "default options",
			source:    "localhost/myapp:latest",
			wantQuery: url.Values{},
			status:    http.StatusOK,
		},
		{
			name:   "docker archive",
			source: "localhost/myapp:v1",
			options: image.SaveOptions{
				Format: image.SaveFormatDockerArchive,
			},
			wantQuery: url.Values{
				"format": {"docker-archive"},
			},
			status: http.StatusOK,
		},
		{
			name:   "OCI archive with explicit false",
			source: strings.Repeat("a", 64),
			options: image.SaveOptions{
				Format:   image.SaveFormatOCIArchive,
				Compress: &disabled,
			},
			wantQuery: url.Values{
				"format":   {"oci-archive"},
				"compress": {"false"},
			},
			status: http.StatusOK,
		},
		{
			name:   "OCI directory",
			source: "localhost/myapp",
			options: image.SaveOptions{
				Format: image.SaveFormatOCIDirectory,
			},
			wantQuery: url.Values{
				"format": {"oci-dir"},
			},
			status: http.StatusOK,
		},
		{
			name:   "docker directory with compression",
			source: "localhost/myapp",
			options: image.SaveOptions{
				Format:   image.SaveFormatDockerDirectory,
				Compress: &enabled,
			},
			wantQuery: url.Values{
				"format":   {"docker-dir"},
				"compress": {"true"},
			},
			status: http.StatusOK,
		},
		{
			name:      "missing image",
			source:    "missing",
			wantQuery: url.Values{},
			status:    http.StatusNotFound,
		},
		{
			name:      "server error",
			source:    "localhost/myapp",
			wantQuery: url.Values{},
			status:    http.StatusInternalServerError,
		},
		{
			name:      "bad request",
			source:    "localhost/myapp",
			wantQuery: url.Values{},
			status:    http.StatusBadRequest,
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
						url.PathEscape(tt.source) +
						"/get"

					if !strings.HasSuffix(r.URL.EscapedPath(), wantPath) {
						t.Errorf(
							"path = %q, want suffix %q",
							r.URL.EscapedPath(),
							wantPath,
						)
					}

					if r.URL.Query().Encode() != tt.wantQuery.Encode() {
						t.Errorf(
							"query = %q, want %q",
							r.URL.Query().Encode(),
							tt.wantQuery.Encode(),
						)
					}

					if tt.status != http.StatusOK {
						w.Header().Set(
							"Content-Type",
							"application/json",
						)
						w.WriteHeader(tt.status)
						_, _ = io.WriteString(
							w,
							`{"message":"save failed"}`,
						)
						return
					}

					w.Header().Set(
						"Content-Type",
						"application/x-tar",
					)
					_, _ = w.Write(payload)
				},
			))

			defer server.Close()

			cli, err := client.New(
				client.WithHost(server.URL),
			)
			if err != nil {
				t.Fatal(err)
			}
			defer cli.Close()

			stream, err := cli.Images().Save(
				context.Background(),
				tt.source,
				tt.options,
			)

			if tt.status != http.StatusOK {
				if stream != nil {
					stream.Close()
					t.Error("expected nil stream on API error")
				}

				var apiErr *client.APIError

				if !errors.As(err, &apiErr) {
					t.Fatalf("expected APIError, got %v", err)
				}

				if apiErr.StatusCode != tt.status {
					t.Errorf(
						"status = %d, want %d",
						apiErr.StatusCode,
						tt.status,
					)
				}
				return
			}

			if err != nil {
				t.Fatal(err)
			}

			defer stream.Close()

			got, err := io.ReadAll(stream)
			if err != nil {
				t.Fatal(err)
			}

			if !bytes.Equal(got, payload) {
				t.Errorf("archive payload changed")
			}
		})
	}
}

func TestSaveManyImages(t *testing.T) {
	enabled := true
	disabled := false

	references := []string{
		"localhost/first:v1",
		"localhost/second:v2",
	}

	wantQuery := url.Values{
		"references":                  references,
		"format":                      {"docker-archive"},
		"compress":                    {"false"},
		"ociAcceptUncompressedLayers": {"true"},
	}

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet {
				t.Errorf("unexpected method: %s", r.Method)
			}

			if !strings.HasSuffix(
				r.URL.EscapedPath(),
				"/libpod/images/export",
			) {
				t.Errorf("unexpected path: %s", r.URL)
			}

			if r.URL.Query().Encode() != wantQuery.Encode() {
				t.Errorf(
					"query = %q, want %q",
					r.URL.Query().Encode(),
					wantQuery.Encode(),
				)
			}

			_, _ = io.WriteString(w, "archive payload")
		},
	))

	defer server.Close()

	cli, err := client.New(
		client.WithHost(server.URL),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()

	stream, err := cli.Images().SaveMany(
		context.Background(),
		references,
		image.SaveManyOptions{
			SaveOptions: image.SaveOptions{
				Format:   image.SaveFormatDockerArchive,
				Compress: &disabled,
			},
			OCIAcceptUncompressedLayers: &enabled,
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	defer stream.Close()

	got, err := io.ReadAll(stream)
	if err != nil {
		t.Fatal(err)
	}

	if string(got) != "archive payload" {
		t.Error("archive payload changed")
	}
}
