package images_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	"github.com/dbuettgen/podkit/api/types/filters"
	"github.com/dbuettgen/podkit/api/types/image"
	"github.com/dbuettgen/podkit/errdefs"

	"github.com/dbuettgen/podkit/client"
)

func TestListImages(t *testing.T) {
	const imageID = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet {
				t.Errorf("method = %q, want GET", r.Method)
			}

			want := "/v5.0.0/libpod/images/json"

			if r.URL.Path != want {
				t.Errorf(
					"path = %q, want %q",
					r.URL.Path,
					want,
				)
			}

			if got := r.URL.Query().Get("all"); got != "true" {
				t.Errorf("all = %q, want true", got)
			}

			w.Header().Set(
				"Content-Type",
				"application/json",
			)

			fmt.Fprintf(w, `[
				{
					"Id":%q,
					"ParentId":"parent123",
					"RepoTags":[
						"docker.io/library/nginx:alpine",
						"localhost/nginx:test"
					],
					"RepoDigests":[
						"docker.io/library/nginx@sha256:abc123"
					],
					"Created":1700000000,
					"Size":64000000,
					"SharedSize":10000000,
					"VirtualSize":64000000,
					"Labels":{
						"app":"podkit"
					},
					"Containers":2,
					"ReadOnly":true,
					"Dangling":false,
					"Arch":"amd64",
					"Os":"linux",
					"Digest":"sha256:abc123",
					"ConfigDigest":"sha256:def456",
					"History":[
						"localhost/nginx:old"
					],
					"Names":[
						"docker.io/library/nginx:alpine",
						"localhost/nginx:test"
					],
					"IsManifestList":false,
					"FutureField":true
				}
			]`, imageID)
		},
	))
	defer server.Close()

	c, err := client.New(
		client.WithHost(server.URL),
		client.WithVersion("5.0.0"),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	images, err := c.ListImages(
		context.Background(),
		image.ListOptions{
			All: true,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(images) != 1 {
		t.Fatalf("images = %d, want 1", len(images))
	}

	got := images[0]

	if got.ID != imageID {
		t.Errorf("ID = %q, want %q", got.ID, imageID)
	}

	if got.ParentID != "parent123" {
		t.Errorf("unexpected parent ID: %q", got.ParentID)
	}

	wantTags := []string{
		"docker.io/library/nginx:alpine",
		"localhost/nginx:test",
	}

	if !reflect.DeepEqual(got.RepoTags, wantTags) {
		t.Errorf("unexpected tags: %v", got.RepoTags)
	}

	wantDigests := []string{
		"docker.io/library/nginx@sha256:abc123",
	}

	if !reflect.DeepEqual(got.RepoDigests, wantDigests) {
		t.Errorf("unexpected digests: %v", got.RepoDigests)
	}

	wantCreated := time.Unix(1700000000, 0).UTC()

	if !got.Created.Time.Equal(wantCreated) {
		t.Errorf("unexpected creation time: %v", got.Created)
	}

	if got.Size != 64000000 {
		t.Errorf("unexpected size: %d", got.Size)
	}

	if got.SharedSize != 10000000 {
		t.Errorf("unexpected shared size: %d", got.SharedSize)
	}

	if got.VirtualSize != 64000000 {
		t.Errorf("unexpected virtual size: %d", got.VirtualSize)
	}

	if got.Labels["app"] != "podkit" {
		t.Errorf("unexpected labels: %v", got.Labels)
	}

	if got.Containers != 2 {
		t.Errorf("unexpected container count: %d", got.Containers)
	}

	if !got.ReadOnly {
		t.Error("expected read-only image")
	}

	if got.Dangling {
		t.Error("unexpected dangling image")
	}

	if got.Arch != "amd64" {
		t.Errorf("unexpected architecture: %q", got.Arch)
	}

	if got.OS != "linux" {
		t.Errorf("unexpected operating system: %q", got.OS)
	}

	if got.Digest != "sha256:abc123" {
		t.Errorf("unexpected digest: %q", got.Digest)
	}

	if got.ConfigDigest != "sha256:def456" {
		t.Errorf("unexpected config digest: %q", got.ConfigDigest)
	}

	if !reflect.DeepEqual(
		got.History,
		[]string{"localhost/nginx:old"},
	) {
		t.Errorf("unexpected history: %v", got.History)
	}

	if !reflect.DeepEqual(got.Names, wantTags) {
		t.Errorf("unexpected names: %v", got.Names)
	}

	if got.IsManifestList == nil {
		t.Fatal("expected manifest list information")
	}

	if *got.IsManifestList {
		t.Error("unexpected manifest list")
	}
}

func TestListImagesOptions(t *testing.T) {
	args := filters.New()
	args.Add("dangling", "false")
	args.Add("label", "app=podkit")
	args.Add("reference", "docker.io/library/nginx:*")

	tests := []struct {
		name        string
		opts        image.ListOptions
		wantAll     string
		wantFilters filters.Args
	}{
		{
			name:    "defaults",
			wantAll: "false",
		},
		{
			name: "all images",
			opts: image.ListOptions{
				All: true,
			},
			wantAll: "true",
		},
		{
			name: "filters",
			opts: image.ListOptions{
				Filters: args,
			},
			wantAll:     "false",
			wantFilters: args,
		},
		{
			name: "all with filters",
			opts: image.ListOptions{
				All:     true,
				Filters: args,
			},
			wantAll:     "true",
			wantFilters: args,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					q := r.URL.Query()

					if got := q.Get("all"); got != tt.wantAll {
						t.Errorf(
							"all = %q, want %q",
							got,
							tt.wantAll,
						)
					}

					raw := q.Get("filters")

					if tt.wantFilters == nil {
						if q.Has("filters") {
							t.Errorf(
								"unexpected filters: %q",
								raw,
							)
						}
					} else {
						var got filters.Args

						if err := json.Unmarshal(
							[]byte(raw),
							&got,
						); err != nil {
							t.Errorf(
								"decode filters: %v",
								err,
							)
						}

						if !reflect.DeepEqual(
							got,
							tt.wantFilters,
						) {
							t.Errorf(
								"filters = %v, want %v",
								got,
								tt.wantFilters,
							)
						}
					}

					fmt.Fprint(w, `[]`)
				},
			))
			defer server.Close()

			c, err := client.New(client.WithHost(server.URL))
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()

			_, err = c.ListImages(
				context.Background(),
				tt.opts,
			)
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestListImagesPreservesImages(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprint(w, `[
				{
					"Id":"tagged-image",
					"RepoTags":["localhost/app:latest"],
					"IsManifestList":false
				},
				{
					"Id":"untagged-image",
					"RepoTags":null,
					"Dangling":true
				},
				{
					"Id":"manifest-image",
					"RepoTags":["localhost/multiarch:latest"],
					"IsManifestList":true
				},
				{
					"Id":"intermediate-image",
					"RepoTags":[],
					"ParentId":"parent-image"
				}
			]`)
		},
	))
	defer server.Close()

	c, err := client.New(client.WithHost(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	images, err := c.ListImages(
		context.Background(),
		image.ListOptions{
			All: true,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(images) != 4 {
		t.Fatalf("images = %d, want 4", len(images))
	}

	wantIDs := []string{
		"tagged-image",
		"untagged-image",
		"manifest-image",
		"intermediate-image",
	}

	for i, want := range wantIDs {
		if images[i].ID != want {
			t.Errorf(
				"image %d = %q, want %q",
				i,
				images[i].ID,
				want,
			)
		}
	}

	if !images[1].Dangling {
		t.Error("expected dangling image")
	}

	if images[1].IsManifestList != nil {
		t.Error("expected missing manifest information")
	}

	if images[2].IsManifestList == nil ||
		!*images[2].IsManifestList {
		t.Error("expected manifest list")
	}
}

func TestListImagesEmpty(t *testing.T) {
	for _, body := range []string{"[]", "null"} {
		t.Run(body, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					fmt.Fprint(w, body)
				},
			))
			defer server.Close()

			c, err := client.New(client.WithHost(server.URL))
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()

			images, err := c.ListImages(
				context.Background(),
				image.ListOptions{},
			)
			if err != nil {
				t.Fatal(err)
			}

			if len(images) != 0 {
				t.Errorf(
					"images = %d, want 0",
					len(images),
				)
			}
		})
	}
}

func TestListImagesAPIErrors(t *testing.T) {
	tests := []struct {
		name   string
		status int
		check  func(error) bool
	}{
		{
			name:   "invalid filters",
			status: http.StatusBadRequest,
			check:  errdefs.IsInvalidParameter,
		},
		{
			name:   "unauthorized",
			status: http.StatusUnauthorized,
			check:  errdefs.IsUnauthorized,
		},
		{
			name:   "forbidden",
			status: http.StatusForbidden,
			check:  errdefs.IsForbidden,
		},
		{
			name:   "system error",
			status: http.StatusInternalServerError,
			check:  errdefs.IsSystem,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set(
						"Content-Type",
						"application/json",
					)

					w.WriteHeader(tt.status)

					fmt.Fprintf(
						w,
						`{"message":%q}`,
						tt.name,
					)
				},
			))
			defer server.Close()

			c, err := client.New(client.WithHost(server.URL))
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()

			images, err := c.ListImages(
				context.Background(),
				image.ListOptions{},
			)

			if !tt.check(err) {
				t.Errorf("unexpected error: %v", err)
			}

			if images != nil {
				t.Errorf("expected nil images, got %v", images)
			}
		})
	}
}

func TestListImagesInvalidJSON(t *testing.T) {
	tests := []string{
		"invalid json",
		`[{"Id":"abc123"`,
		`{"Id":"abc123"}`,
		`[{"Size":"invalid"}]`,
		`[{"Created":"invalid"}]`,
	}

	for _, body := range tests {
		t.Run(body, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					fmt.Fprint(w, body)
				},
			))
			defer server.Close()

			c, err := client.New(client.WithHost(server.URL))
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()

			images, err := c.ListImages(
				context.Background(),
				image.ListOptions{},
			)

			if err == nil {
				t.Fatal("expected decoding error")
			}

			if images != nil {
				t.Errorf("expected nil images, got %v", images)
			}
		})
	}
}

func TestListImagesCanceled(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			t.Error("unexpected request")
		},
	))
	defer server.Close()

	c, err := client.New(client.WithHost(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	images, err := c.ListImages(
		ctx,
		image.ListOptions{},
	)

	if !errors.Is(err, context.Canceled) {
		t.Errorf(
			"error = %v, want context.Canceled",
			err,
		)
	}

	if images != nil {
		t.Errorf("expected nil images, got %v", images)
	}
}
