package images_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	"github.com/dbuettgen/podkit/api/types/image"
	"github.com/dbuettgen/podkit/errdefs"

	"github.com/dbuettgen/podkit/client"
)

func TestInspectImage(t *testing.T) {
	const imageID = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet {
				t.Errorf("method = %q, want GET", r.Method)
			}

			want := "/v5.0.0/libpod/images/" +
				"docker.io%2Flibrary%2Fnginx:alpine/json"

			if got := r.URL.EscapedPath(); got != want {
				t.Errorf("path = %q, want %q", got, want)
			}

			if r.URL.RawQuery != "" {
				t.Errorf("unexpected query: %q", r.URL.RawQuery)
			}

			w.Header().Set(
				"Content-Type",
				"application/json",
			)

			fmt.Fprintf(w, `{
				"Id":%q,
				"Digest":"sha256:manifest123",
				"RepoTags":[
					"docker.io/library/nginx:alpine"
				],
				"RepoDigests":[
					"docker.io/library/nginx@sha256:manifest123"
				],
				"Parent":"parent123",
				"Comment":"Test image",
				"Created":"2026-12-09T21:18:33Z",
				"Config":{
					"User":"1000",
					"ExposedPorts":{
						"80/tcp":{},
						"443/tcp":{}
					},
					"Env":[
						"APP_ENV=production",
						"PATH=/usr/bin:/bin"
					],
					"Entrypoint":[
						"/docker-entrypoint.sh"
					],
					"Cmd":[
						"nginx",
						"-g",
						"daemon off;"
					],
					"Volumes":{
						"/data":{}
					},
					"WorkingDir":"/app",
					"Labels":{
						"app":"podkit"
					},
					"StopSignal":"SIGQUIT"
				},
				"Version":"1.0",
				"Author":"Podkit",
				"Architecture":"amd64",
				"Os":"linux",
				"Size":70448659,
				"VirtualSize":70448659,
				"GraphDriver":{
					"Name":"overlay",
					"Data":{
						"UpperDir":"/storage/diff"
					}
				},
				"RootFS":{
					"Type":"layers",
					"Layers":[
						"sha256:layer1",
						"sha256:layer2"
					]
				},
				"Labels":{
					"app":"podkit"
				},
				"Annotations":{
					"org.opencontainers.image.title":"nginx"
				},
				"ManifestType":"application/vnd.oci.image.manifest.v1+json",
				"User":"1000",
				"History":[
					{
						"created":"2026-12-09T21:18:33Z",
						"created_by":"RUN apk add nginx",
						"author":"Podkit",
						"comment":"build layer",
						"empty_layer":false
					},
					{
						"created_by":"CMD nginx",
						"empty_layer":true
					}
				],
				"NamesHistory":[
					"localhost/nginx:old"
				],
				"Healthcheck":{
					"Test":["CMD","true"],
					"Interval":30000000000,
					"Timeout":5000000000,
					"StartPeriod":10000000000,
					"Retries":3
				},
				"FutureField":true
			}`, imageID)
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

	got, err := c.InspectImage(
		context.Background(),
		"docker.io/library/nginx:alpine",
	)
	if err != nil {
		t.Fatal(err)
	}

	if got.ID != imageID {
		t.Errorf("ID = %q, want %q", got.ID, imageID)
	}

	if got.Digest != "sha256:manifest123" {
		t.Errorf("unexpected digest: %q", got.Digest)
	}

	if got.Parent != "parent123" {
		t.Errorf("unexpected parent: %q", got.Parent)
	}

	if got.Comment != "Test image" {
		t.Errorf("unexpected comment: %q", got.Comment)
	}

	if got.Author != "Podkit" || got.Version != "1.0" {
		t.Errorf("unexpected author or version: %+v", got)
	}

	wantCreated := time.Date(
		2026, 12, 9, 21, 18, 33, 0, time.UTC,
	)

	if !got.Created.Time.Equal(wantCreated) {
		t.Errorf("unexpected creation time: %v", got.Created)
	}

	if got.Architecture != "amd64" || got.OS != "linux" {
		t.Errorf(
			"unexpected platform: %s/%s",
			got.OS,
			got.Architecture,
		)
	}

	if got.Size != 70448659 ||
		got.VirtualSize != 70448659 {
		t.Errorf("unexpected image sizes: %+v", got)
	}

	if got.User != "1000" {
		t.Errorf("unexpected user: %q", got.User)
	}

	if got.ManifestType !=
		"application/vnd.oci.image.manifest.v1+json" {
		t.Errorf("unexpected manifest type: %q", got.ManifestType)
	}

	if !reflect.DeepEqual(
		got.RepoTags,
		[]string{"docker.io/library/nginx:alpine"},
	) {
		t.Errorf("unexpected tags: %v", got.RepoTags)
	}

	if !reflect.DeepEqual(
		got.RepoDigests,
		[]string{
			"docker.io/library/nginx@sha256:manifest123",
		},
	) {
		t.Errorf("unexpected digests: %v", got.RepoDigests)
	}

	if got.Labels["app"] != "podkit" {
		t.Errorf("unexpected labels: %v", got.Labels)
	}

	if got.Annotations["org.opencontainers.image.title"] != "nginx" {
		t.Errorf("unexpected annotations: %v", got.Annotations)
	}

	if got.Config == nil {
		t.Fatal("expected image configuration")
	}

	wantConfig := &image.Config{
		User: "1000",
		ExposedPorts: map[string]struct{}{
			"80/tcp":  {},
			"443/tcp": {},
		},
		Env: []string{
			"APP_ENV=production",
			"PATH=/usr/bin:/bin",
		},
		Entrypoint: []string{
			"/docker-entrypoint.sh",
		},
		Cmd: []string{
			"nginx",
			"-g",
			"daemon off;",
		},
		Volumes: map[string]struct{}{
			"/data": {},
		},
		WorkingDir: "/app",
		Labels: map[string]string{
			"app": "podkit",
		},
		StopSignal: "SIGQUIT",
	}

	if !reflect.DeepEqual(got.Config, wantConfig) {
		t.Errorf(
			"config = %+v, want %+v",
			got.Config,
			wantConfig,
		)
	}

	wantDriver := &image.GraphDriver{
		Name: "overlay",
		Data: map[string]string{
			"UpperDir": "/storage/diff",
		},
	}

	if !reflect.DeepEqual(got.GraphDriver, wantDriver) {
		t.Errorf("unexpected graph driver: %+v", got.GraphDriver)
	}

	wantRootFS := &image.RootFS{
		Type: "layers",
		Layers: []string{
			"sha256:layer1",
			"sha256:layer2",
		},
	}

	if !reflect.DeepEqual(got.RootFS, wantRootFS) {
		t.Errorf("unexpected rootfs: %+v", got.RootFS)
	}

	if len(got.History) != 2 {
		t.Fatalf("history = %d, want 2", len(got.History))
	}

	first := got.History[0]

	if first.CreatedBy != "RUN apk add nginx" ||
		first.Author != "Podkit" ||
		first.Comment != "build layer" ||
		first.EmptyLayer {
		t.Errorf("unexpected history entry: %+v", first)
	}

	if !first.Created.Time.Equal(wantCreated) {
		t.Errorf("unexpected history timestamp: %v", first.Created)
	}

	if !got.History[1].EmptyLayer {
		t.Error("expected empty history layer")
	}

	if !got.History[1].Created.IsZero() {
		t.Error("expected missing history timestamp")
	}

	if !reflect.DeepEqual(
		got.NamesHistory,
		[]string{"localhost/nginx:old"},
	) {
		t.Errorf("unexpected names history: %v", got.NamesHistory)
	}

	wantHealth := &image.HealthConfig{
		Test:        []string{"CMD", "true"},
		Interval:    int64(30 * time.Second),
		Timeout:     int64(5 * time.Second),
		StartPeriod: int64(10 * time.Second),
		Retries:     3,
	}

	if !reflect.DeepEqual(got.HealthCheck, wantHealth) {
		t.Errorf("unexpected healthcheck: %+v", got.HealthCheck)
	}
}

func TestInspectImageReferences(t *testing.T) {
	tests := []struct {
		name      string
		reference string
		wantPath  string
	}{
		{
			name:      "short name",
			reference: "nginx:alpine",
			wantPath:  "nginx:alpine",
		},
		{
			name:      "short ID",
			reference: "1ee6c31b8203",
			wantPath:  "1ee6c31b8203",
		},
		{
			name:      "qualified name",
			reference: "docker.io/library/nginx:alpine",
			wantPath:  "docker.io%2Flibrary%2Fnginx:alpine",
		},
		{
			name:      "registry port",
			reference: "localhost:5000/team/app:latest",
			wantPath:  "localhost:5000%2Fteam%2Fapp:latest",
		},
		{
			name:      "digest reference",
			reference: "docker.io/library/nginx@sha256:abc123",
			wantPath:  "docker.io%2Flibrary%2Fnginx@sha256:abc123",
		},
		{
			name:      "digest ID",
			reference: "sha256:abc123",
			wantPath:  "sha256:abc123",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					want := "/v5.0.0/libpod/images/" +
						tt.wantPath + "/json"

					if got := r.URL.EscapedPath(); got != want {
						t.Errorf(
							"path = %q, want %q",
							got,
							want,
						)
					}

					fmt.Fprint(w, `{"Id":"abc123"}`)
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

			result, err := c.InspectImage(
				context.Background(),
				tt.reference,
			)
			if err != nil {
				t.Fatal(err)
			}

			if result.ID != "abc123" {
				t.Errorf("unexpected ID: %q", result.ID)
			}
		})
	}
}

func TestInspectImageOptionalFields(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{
			name: "missing optional fields",
			body: `{"Id":"abc123"}`,
		},
		{
			name: "null optional fields",
			body: `{
				"Id":"abc123",
				"Created":null,
				"Config":null,
				"RootFS":null,
				"GraphDriver":null,
				"Healthcheck":null,
				"History":null
			}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					fmt.Fprint(w, tt.body)
				},
			))
			defer server.Close()

			c, err := client.New(client.WithHost(server.URL))
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()

			result, err := c.InspectImage(
				context.Background(),
				"abc123",
			)
			if err != nil {
				t.Fatal(err)
			}

			if result.ID != "abc123" {
				t.Errorf("unexpected ID: %q", result.ID)
			}

			if result.Config != nil ||
				result.RootFS != nil ||
				result.GraphDriver != nil ||
				result.HealthCheck != nil {
				t.Errorf("unexpected optional fields: %+v", result)
			}

			if !result.Created.IsZero() {
				t.Error("expected zero creation time")
			}

			if result.History != nil {
				t.Error("expected nil history")
			}
		})
	}
}

func TestInspectImageAPIErrors(t *testing.T) {
	tests := []struct {
		name   string
		status int
		check  func(error) bool
	}{
		{
			name:   "not found",
			status: http.StatusNotFound,
			check:  errdefs.IsNotFound,
		},
		{
			name:   "invalid parameter",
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

			result, err := c.InspectImage(
				context.Background(),
				"missing",
			)

			if !tt.check(err) {
				t.Errorf("unexpected error: %v", err)
			}

			if !reflect.DeepEqual(result, image.Inspect{}) {
				t.Errorf("expected zero result: %+v", result)
			}
		})
	}
}

func TestInspectImageInvalidJSON(t *testing.T) {
	tests := []string{
		"invalid json",
		`{"Id":"abc123"`,
		`[{"Id":"abc123"}]`,
		`{"Size":"invalid"}`,
		`{"Created":"invalid"}`,
		`{"Config":[]}`,
		`{"RootFS":{"Layers":[123]}}`,
		`{"History":"invalid"}`,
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

			result, err := c.InspectImage(
				context.Background(),
				"abc123",
			)

			if err == nil {
				t.Fatal("expected decoding error")
			}

			if !reflect.DeepEqual(result, image.Inspect{}) {
				t.Errorf("expected zero result: %+v", result)
			}
		})
	}
}

func TestInspectImageCanceled(t *testing.T) {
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

	result, err := c.InspectImage(ctx, "nginx:alpine")

	if !errors.Is(err, context.Canceled) {
		t.Errorf(
			"error = %v, want context.Canceled",
			err,
		)
	}

	if !reflect.DeepEqual(result, image.Inspect{}) {
		t.Errorf("expected zero result: %+v", result)
	}
}
