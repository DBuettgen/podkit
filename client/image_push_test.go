package client

import (
	"context"
	"testing"
	"time"

	"github.com/dbuettgen/podkit/api/types/image"
)

func TestPushImageInvalidArguments(t *testing.T) {
	tests := []struct {
		name        string
		source      string
		destination string
		opts        image.PushOptions
	}{
		{
			name:        "empty source",
			destination: "localhost:5000/test:latest",
		},
		{
			name:        "whitespace source",
			source:      "   ",
			destination: "localhost:5000/test:latest",
		},
		{
			name:   "empty destination",
			source: "busybox:1.37",
		},
		{
			name:        "whitespace destination",
			source:      "busybox:1.37",
			destination: "   ",
		},
		{
			name:        "negative retry delay",
			source:      "busybox:1.37",
			destination: "localhost:5000/test:latest",
			opts: image.PushOptions{
				RetryDelay: -time.Second,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &Client{}

			stream, err := c.PushImage(
				context.Background(),
				tt.source,
				tt.destination,
				tt.opts,
			)

			if err == nil {
				t.Fatal("expected validation error")
			}

			if stream != nil {
				t.Fatal("expected nil stream")
			}
		})
	}
}
