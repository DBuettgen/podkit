package client

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dbuettgen/podkit/api/types/image"
)

func TestLegacyImageStreamErrors(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		incomplete error
	}{
		{
			name: "server_error",
			body: `{"error":"fixture failure"}`,
		},
		{
			name:       "incomplete_build",
			incomplete: ErrIncompleteBuild,
		},
		{
			name:       "incomplete_pull",
			incomplete: ErrIncompletePull,
		},
		{
			name:       "incomplete_push",
			incomplete: ErrIncompletePush,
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
					w.WriteHeader(http.StatusOK)
					fmt.Fprint(w, tt.body)
				},
			))
			defer server.Close()

			cli, err := New(WithHost(server.URL))
			if err != nil {
				t.Fatal(err)
			}
			defer cli.Close()

			ctx := context.Background()

			if tt.incomplete == nil ||
				tt.incomplete == ErrIncompleteBuild {
				t.Run("build", func(t *testing.T) {
					stream, err := cli.BuildImage(
						ctx,
						strings.NewReader("build context"),
						image.BuildOptions{},
					)
					if err != nil {
						t.Fatal(err)
					}
					defer stream.Close()

					_, first := stream.Next()

					if tt.incomplete != nil {
						if !errors.Is(first, ErrIncompleteBuild) {
							t.Fatalf("unexpected error: %v", first)
						}
					} else {
						var failure *BuildError
						if !errors.As(first, &failure) {
							t.Fatalf("unexpected error type: %T", first)
						}
					}

					_, repeated := stream.Next()

					if first != repeated {
						t.Error("terminal error identity changed")
					}
				})
			}

			if tt.incomplete == nil ||
				tt.incomplete == ErrIncompletePull {
				t.Run("pull", func(t *testing.T) {
					stream, err := cli.PullImage(
						ctx,
						"busybox:latest",
						image.PullOptions{},
					)
					if err != nil {
						t.Fatal(err)
					}
					defer stream.Close()

					_, first := stream.Next()

					if tt.incomplete != nil {
						if !errors.Is(first, ErrIncompletePull) {
							t.Fatalf("unexpected error: %v", first)
						}
					} else {
						var failure *PullError
						if !errors.As(first, &failure) {
							t.Fatalf("unexpected error type: %T", first)
						}
					}

					_, repeated := stream.Next()

					if first != repeated {
						t.Error("terminal error identity changed")
					}
				})
			}

			if tt.incomplete == nil ||
				tt.incomplete == ErrIncompletePush {
				t.Run("push", func(t *testing.T) {
					stream, err := cli.PushImage(
						ctx,
						"busybox:latest",
						"localhost:5000/test:latest",
						image.PushOptions{},
					)
					if err != nil {
						t.Fatal(err)
					}
					defer stream.Close()

					_, first := stream.Next()

					if tt.incomplete != nil {
						if !errors.Is(first, ErrIncompletePush) {
							t.Fatalf("unexpected error: %v", first)
						}
					} else {
						var failure *PushError
						if !errors.As(first, &failure) {
							t.Fatalf("unexpected error type: %T", first)
						}
					}

					_, repeated := stream.Next()

					if first != repeated {
						t.Error("terminal error identity changed")
					}
				})
			}
		})
	}
}
