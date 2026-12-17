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

	"github.com/dbuettgen/podkit/api/types/filters"
	"github.com/dbuettgen/podkit/api/types/image"
	"github.com/dbuettgen/podkit/client"
)

func TestPruneImages(t *testing.T) {
	enabled := true
	disabled := false

	tests := []struct {
		name      string
		options   image.PruneOptions
		wantQuery url.Values
		status    int
		response  string
		want      []image.PruneReport
		wantError bool
	}{
		{
			name: "default confirmed prune",
			options: image.PruneOptions{
				Confirm: true,
			},
			wantQuery: url.Values{},
			status:    http.StatusOK,
			response:  `[]`,
			want:      []image.PruneReport{},
		},
		{
			name: "filtered prune",
			options: image.PruneOptions{
				Confirm:    true,
				All:        &enabled,
				External:   &disabled,
				BuildCache: &disabled,
				Filters: filters.Args{
					"label": {"io.podkit.integration=test"},
					"until": {"24h"},
				},
			},
			wantQuery: url.Values{
				"all":        {"true"},
				"external":   {"false"},
				"buildcache": {"false"},
				"filters": {
					`{"label":["io.podkit.integration=test"],"until":["24h"]}`,
				},
			},
			status:   http.StatusOK,
			response: `[{"Id":"image1","Size":4096}]`,
			want: []image.PruneReport{
				{ID: "image1", Size: 4096},
			},
		},
		{
			name: "external and build cache",
			options: image.PruneOptions{
				Confirm:    true,
				All:        &disabled,
				External:   &enabled,
				BuildCache: &enabled,
			},
			wantQuery: url.Values{
				"all":        {"false"},
				"external":   {"true"},
				"buildcache": {"true"},
			},
			status:   http.StatusOK,
			response: `[]`,
			want:     []image.PruneReport{},
		},
		{
			name: "multiple reports",
			options: image.PruneOptions{
				Confirm: true,
			},
			wantQuery: url.Values{},
			status:    http.StatusOK,
			response: `[
				{"Id":"image1","Size":4096},
				{"Id":"image2","Size":8192}
			]`,
			want: []image.PruneReport{
				{ID: "image1", Size: 4096},
				{ID: "image2", Size: 8192},
			},
		},
		{
			name: "individual report errors",
			options: image.PruneOptions{
				Confirm: true,
			},
			wantQuery: url.Values{},
			status:    http.StatusOK,
			response: `[
				{"Id":"image1","Size":4096},
				{"Id":"image2","Size":0,"Err":"image is in use"}
			]`,
			want: []image.PruneReport{
				{ID: "image1", Size: 4096},
				{ID: "image2", Error: "image is in use"},
			},
			wantError: true,
		},
		{
			name: "null reports",
			options: image.PruneOptions{
				Confirm: true,
			},
			wantQuery: url.Values{},
			status:    http.StatusOK,
			response:  `null`,
		},
		{
			name: "server error",
			options: image.PruneOptions{
				Confirm: true,
			},
			wantQuery: url.Values{},
			status:    http.StatusInternalServerError,
			response:  `{"message":"prune failed"}`,
			wantError: true,
		},
		{
			name: "malformed response",
			options: image.PruneOptions{
				Confirm: true,
			},
			wantQuery: url.Values{},
			status:    http.StatusOK,
			response:  `[{"Id":`,
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					if r.Method != http.MethodPost {
						t.Errorf("unexpected method: %s", r.Method)
					}

					if !strings.HasSuffix(
						r.URL.Path,
						"/libpod/images/prune",
					) {
						t.Errorf("unexpected path: %s", r.URL)
					}

					if r.URL.Query().Encode() != tt.wantQuery.Encode() {
						t.Errorf(
							"query = %q, want %q",
							r.URL.Query().Encode(),
							tt.wantQuery.Encode(),
						)
					}

					body, err := io.ReadAll(r.Body)
					if err != nil {
						t.Error(err)
					}

					if len(body) != 0 {
						t.Errorf("unexpected body: %q", body)
					}

					w.Header().Set(
						"Content-Type",
						"application/json",
					)

					w.WriteHeader(tt.status)
					_, _ = io.WriteString(w, tt.response)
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

			reports, err := cli.Images().Prune(
				context.Background(),
				tt.options,
			)

			if (err != nil) != tt.wantError {
				t.Fatalf("unexpected error: %v", err)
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

			if !reflect.DeepEqual(reports, tt.want) {
				t.Errorf(
					"reports = %#v, want %#v",
					reports,
					tt.want,
				)
			}
		})
	}
}

func TestPruneImagesInvalidOptions(t *testing.T) {
	tests := []struct {
		name    string
		options image.PruneOptions
	}{
		{
			name: "missing confirmation",
		},
		{
			name: "multiple filter values",
			options: image.PruneOptions{
				Confirm: true,
				Filters: filters.Args{
					"label": {"first", "second"},
				},
			},
		},
		{
			name: "missing filter value",
			options: image.PruneOptions{
				Confirm: true,
				Filters: filters.Args{
					"label": {},
				},
			},
		},
		{
			name: "empty filter value",
			options: image.PruneOptions{
				Confirm: true,
				Filters: filters.Args{
					"label": {""},
				},
			},
		},
		{
			name: "dangling filter",
			options: image.PruneOptions{
				Confirm: true,
				Filters: filters.Args{
					"dangling": {"true"},
				},
			},
		},
		{
			name: "all filter",
			options: image.PruneOptions{
				Confirm: true,
				Filters: filters.Args{
					"all": {"true"},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					t.Error("invalid options sent an HTTP request")
					w.WriteHeader(http.StatusInternalServerError)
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

			reports, err := cli.Images().Prune(
				context.Background(),
				tt.options,
			)

			if err == nil {
				t.Fatal("expected validation error")
			}

			if reports != nil {
				t.Error("expected nil reports")
			}
		})
	}
}
