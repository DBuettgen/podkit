package images_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/dbuettgen/podkit/api/types/image"
	"github.com/dbuettgen/podkit/client"
)

func TestLoadImage(t *testing.T) {
	payload := []byte{0, 1, 2, 255, 17, 0, 42}

	tests := []struct {
		name       string
		status     int
		response   string
		want       image.LoadReport
		wantDecode bool
	}{
		{
			name:     "single image",
			status:   http.StatusOK,
			response: `{"Names":["localhost/myapp:v1"]}`,
			want: image.LoadReport{
				Names: []string{"localhost/myapp:v1"},
			},
		},
		{
			name:   "multiple images",
			status: http.StatusOK,
			response: `{"Names":[
				"localhost/first:v1",
				"localhost/second:v2"
			]}`,
			want: image.LoadReport{
				Names: []string{
					"localhost/first:v1",
					"localhost/second:v2",
				},
			},
		},
		{
			name:     "unknown response fields",
			status:   http.StatusOK,
			response: `{"Names":["localhost/myapp"],"FutureField":true}`,
			want: image.LoadReport{
				Names: []string{"localhost/myapp"},
			},
		},
		{
			name:     "empty names",
			status:   http.StatusOK,
			response: `{"Names":[]}`,
			want: image.LoadReport{
				Names: []string{},
			},
		},
		{
			name:     "null names",
			status:   http.StatusOK,
			response: `{"Names":null}`,
		},
		{
			name:     "invalid archive",
			status:   http.StatusInternalServerError,
			response: `{"message":"unable to load image"}`,
		},
		{
			name:     "bad request",
			status:   http.StatusBadRequest,
			response: `{"message":"invalid request"}`,
		},
		{
			name:       "malformed response",
			status:     http.StatusOK,
			response:   `{"Names":`,
			wantDecode: true,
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
						"/libpod/images/load",
					) {
						t.Errorf("unexpected path: %s", r.URL)
					}

					if r.URL.RawQuery != "" {
						t.Errorf("unexpected query: %s", r.URL.RawQuery)
					}

					if got := r.Header.Get("Content-Type"); got != "application/x-tar" {
						t.Errorf("unexpected content type: %s", got)
					}

					body, err := io.ReadAll(r.Body)
					if err != nil {
						t.Error(err)
					}

					if !bytes.Equal(body, payload) {
						t.Error("archive payload changed")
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

			report, err := cli.Images().Load(
				context.Background(),
				bytes.NewReader(payload),
			)

			if tt.status != http.StatusOK {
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
			} else if tt.wantDecode {
				if err == nil {
					t.Fatal("expected JSON decoding error")
				}
			} else if err != nil {
				t.Fatal(err)
			}

			if !reflect.DeepEqual(report, tt.want) {
				t.Errorf(
					"report = %#v, want %#v",
					report,
					tt.want,
				)
			}
		})
	}
}

func TestLoadImageNilReader(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			t.Error("nil reader sent an HTTP request")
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

	report, err := cli.Images().Load(
		context.Background(),
		nil,
	)

	if err == nil {
		t.Fatal("expected validation error")
	}

	if report.Names != nil {
		t.Errorf("expected zero report, got %#v", report)
	}
}
