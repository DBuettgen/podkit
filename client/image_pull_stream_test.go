package client

import (
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/dbuettgen/podkit/api/types/image"
)

func TestPullStreamReports(t *testing.T) {
	data := `
{"stream":"Getting image source signatures\n"}
{"stream":"Copying blob\n"}
{"images":["image123","image456"],"id":"image123"}
`

	stream := newPullStream(
		io.NopCloser(strings.NewReader(data)),
	)
	defer stream.Close()

	want := []image.PullReport{
		{
			Stream: "Getting image source signatures\n",
		},
		{
			Stream: "Copying blob\n",
		},
		{
			Images: []string{"image123", "image456"},
			ID:     "image123",
		},
	}

	for i, expected := range want {
		report, err := stream.Next()
		if err != nil {
			t.Fatal(err)
		}

		if !reflect.DeepEqual(report, expected) {
			t.Errorf("report %d = %+v, want %+v", i, report, expected)
		}
	}

	if _, err := stream.Next(); !errors.Is(err, io.EOF) {
		t.Errorf("error = %v, want EOF", err)
	}

	if _, err := stream.Next(); !errors.Is(err, io.EOF) {
		t.Errorf("repeated error = %v, want EOF", err)
	}
}

func TestPullStreamStructuredProgress(t *testing.T) {
	data := `
{"status":"pulling","pullProgress":{"status":"pulling","current":512,"total":1024,"progressComponentID":"sha256:abc"}}
{"status":"pulling","pullProgress":{"status":"success","current":1024,"total":1024,"progressComponentID":"sha256:abc"}}
{"status":"success","images":["image123"]}
`

	stream := newPullStream(
		io.NopCloser(strings.NewReader(data)),
	)
	defer stream.Close()

	report, err := stream.Next()
	if err != nil {
		t.Fatal(err)
	}

	if report.Status != image.PullStatusPulling {
		t.Error("unexpected pull status")
	}

	want := &image.PullProgress{
		Status:              image.PullProgressStatusPulling,
		Current:             512,
		Total:               1024,
		ProgressComponentID: "sha256:abc",
	}

	if !reflect.DeepEqual(report.Progress, want) {
		t.Errorf("unexpected progress: %+v", report.Progress)
	}

	report, err = stream.Next()
	if err != nil {
		t.Fatal(err)
	}

	if report.Progress == nil ||
		report.Progress.Status != image.PullProgressStatusSuccess {
		t.Error("expected completed component")
	}

	report, err = stream.Next()
	if err != nil {
		t.Fatal(err)
	}

	if report.Status != image.PullStatusSuccess {
		t.Error("expected successful pull")
	}

	if _, err := stream.Next(); !errors.Is(err, io.EOF) {
		t.Errorf("error = %v, want EOF", err)
	}
}

func TestPullStreamUnknownTotal(t *testing.T) {
	data := `
{"status":"pulling","pullProgress":{"status":"pulling","current":512,"total":-1}}
{"images":["image123"]}
`

	stream := newPullStream(
		io.NopCloser(strings.NewReader(data)),
	)
	defer stream.Close()

	report, err := stream.Next()
	if err != nil {
		t.Fatal(err)
	}

	if report.Progress == nil || report.Progress.Total != -1 {
		t.Error("expected unknown component size")
	}
}

func TestPullStreamCompletionReports(t *testing.T) {
	tests := []struct {
		name string
		data string
	}{
		{
			name: "legacy image ID",
			data: `{"id":"image123"}`,
		},
		{
			name: "image IDs",
			data: `{"images":["image123"]}`,
		},
		{
			name: "explicit success status",
			data: `{"status":"success"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stream := newPullStream(
				io.NopCloser(strings.NewReader(tt.data)),
			)
			defer stream.Close()

			if _, err := stream.Next(); err != nil {
				t.Fatal(err)
			}

			if _, err := stream.Next(); !errors.Is(err, io.EOF) {
				t.Errorf("error = %v, want EOF", err)
			}
		})
	}
}

func TestPullStreamErrors(t *testing.T) {
	tests := []struct {
		name    string
		data    string
		message string
	}{
		{
			name:    "authentication failure",
			data:    `{"error":"authentication required"}`,
			message: "authentication required",
		},
		{
			name:    "manifest unknown",
			data:    `{"error":"manifest unknown"}`,
			message: "manifest unknown",
		},
		{
			name:    "explicit error status",
			data:    `{"status":"error","error":"pull failed"}`,
			message: "pull failed",
		},
		{
			name:    "error status without message",
			data:    `{"status":"error"}`,
			message: "server reported a pull failure",
		},
		{
			name:    "error alongside stream output",
			data:    `{"stream":"Copying blob","error":"download failed"}`,
			message: "download failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stream := newPullStream(
				io.NopCloser(strings.NewReader(tt.data)),
			)
			defer stream.Close()

			report, err := stream.Next()

			var pullErr *PullError

			if !errors.As(err, &pullErr) {
				t.Fatalf("expected PullError, got %v", err)
			}

			if pullErr.Message != tt.message {
				t.Errorf(
					"message = %q, want %q",
					pullErr.Message,
					tt.message,
				)
			}

			if report.Error != "" && report.Error != tt.message {
				t.Error("unexpected report error")
			}

			if pullErr.Error() != "image pull: "+tt.message {
				t.Error("unexpected error formatting")
			}

			if _, nextErr := stream.Next(); nextErr != err {
				t.Error("expected persistent terminal error")
			}
		})
	}
}

func TestPullStreamErrorAfterProgress(t *testing.T) {
	data := `
{"stream":"Copying blob\n"}
{"error":"connection reset"}
`

	stream := newPullStream(
		io.NopCloser(strings.NewReader(data)),
	)
	defer stream.Close()

	if _, err := stream.Next(); err != nil {
		t.Fatal(err)
	}

	report, err := stream.Next()

	var pullErr *PullError

	if !errors.As(err, &pullErr) {
		t.Fatalf("expected PullError, got %v", err)
	}

	if report.Error != "connection reset" {
		t.Error("expected original error report")
	}
}

func TestPullStreamErrorAfterCompletion(t *testing.T) {
	data := `
{"images":["image123"]}
{"error":"additional image failed"}
`

	stream := newPullStream(
		io.NopCloser(strings.NewReader(data)),
	)
	defer stream.Close()

	if _, err := stream.Next(); err != nil {
		t.Fatal(err)
	}

	var pullErr *PullError

	if _, err := stream.Next(); !errors.As(err, &pullErr) {
		t.Errorf("expected PullError, got %v", err)
	}
}

func TestPullStreamIncomplete(t *testing.T) {
	tests := []struct {
		name    string
		data    string
		reports int
	}{
		{
			name: "empty stream",
		},
		{
			name:    "progress only",
			data:    `{"stream":"Copying blob"}`,
			reports: 1,
		},
		{
			name:    "structured progress only",
			data:    `{"status":"pulling"}`,
			reports: 1,
		},
		{
			name:    "empty image result",
			data:    `{"images":[]}`,
			reports: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stream := newPullStream(
				io.NopCloser(strings.NewReader(tt.data)),
			)
			defer stream.Close()

			for i := 0; i < tt.reports; i++ {
				if _, err := stream.Next(); err != nil {
					t.Fatal(err)
				}
			}

			if _, err := stream.Next(); !errors.Is(err, ErrIncompletePull) {
				t.Errorf("error = %v, want ErrIncompletePull", err)
			}
		})
	}
}

func TestPullStreamInvalidJSON(t *testing.T) {
	tests := []struct {
		name string
		data string
	}{
		{
			name: "malformed JSON",
			data: `{invalid}`,
		},
		{
			name: "truncated JSON",
			data: `{"stream":"Copying`,
		},
		{
			name: "unexpected array",
			data: `[]`,
		},
		{
			name: "invalid images",
			data: `{"images":123}`,
		},
		{
			name: "invalid progress",
			data: `{"pullProgress":"invalid"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stream := newPullStream(
				io.NopCloser(strings.NewReader(tt.data)),
			)
			defer stream.Close()

			_, err := stream.Next()

			if err == nil {
				t.Fatal("expected decoding error")
			}

			if errors.Is(err, io.EOF) {
				t.Error("invalid JSON must not produce EOF")
			}

			if _, nextErr := stream.Next(); nextErr != err {
				t.Error("expected persistent decoding error")
			}
		})
	}
}

func TestPullStreamUnknownFields(t *testing.T) {
	data := `{"images":["image123"],"futureField":{"value":true}}`

	stream := newPullStream(
		io.NopCloser(strings.NewReader(data)),
	)
	defer stream.Close()

	report, err := stream.Next()
	if err != nil {
		t.Fatal(err)
	}

	if len(report.Images) != 1 || report.Images[0] != "image123" {
		t.Error("unexpected image result")
	}
}

type pullTestReadCloser struct {
	io.Reader
	closed   bool
	closeErr error
}

func (r *pullTestReadCloser) Close() error {
	r.closed = true
	return r.closeErr
}

func TestPullStreamClose(t *testing.T) {
	body := &pullTestReadCloser{
		Reader: strings.NewReader(""),
	}

	stream := newPullStream(body)

	if err := stream.Close(); err != nil {
		t.Fatal(err)
	}

	if !body.closed {
		t.Error("expected underlying body to be closed")
	}
}

func TestPullStreamCloseError(t *testing.T) {
	want := errors.New("close failed")

	body := &pullTestReadCloser{
		Reader:   strings.NewReader(""),
		closeErr: want,
	}

	stream := newPullStream(body)

	if err := stream.Close(); !errors.Is(err, want) {
		t.Errorf("error = %v, want %v", err, want)
	}
}
