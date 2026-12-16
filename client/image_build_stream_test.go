package client

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/dbuettgen/podkit/api/types/image"
)

const testBuildImageID = "a45f15fbd1c41c6a7a325e5f8a02c87985f86fda496e6f8010687d28ea597b9a"

func newTestBuildStream(
	t *testing.T,
	reports ...image.BuildReport,
) *BuildStream {
	t.Helper()

	var body strings.Builder
	encoder := json.NewEncoder(&body)

	for _, report := range reports {
		if err := encoder.Encode(report); err != nil {
			t.Fatalf("encode build report: %v", err)
		}
	}

	stream := newBuildStream(
		io.NopCloser(strings.NewReader(body.String())),
	)

	t.Cleanup(func() {
		_ = stream.Close()
	})

	return stream
}

func TestBuildStreamSuccess(t *testing.T) {
	stream := newTestBuildStream(t,
		image.BuildReport{
			Stream: "STEP 1/2: FROM busybox\n",
		},
		image.BuildReport{
			Stream: "STEP 2/2: RUN echo hello\n",
		},
		image.BuildReport{
			Stream: testBuildImageID + "\n",
		},
	)

	expected := []string{
		"STEP 1/2: FROM busybox\n",
		"STEP 2/2: RUN echo hello\n",
		testBuildImageID + "\n",
	}

	for i, want := range expected {
		report, err := stream.Next()
		if err != nil {
			t.Fatalf("read report %d: %v", i, err)
		}

		if report.Stream != want {
			t.Fatalf("report %d: got %q, want %q",
				i, report.Stream, want)
		}

		if stream.ImageID() != "" {
			t.Fatal("image ID exposed before completion")
		}
	}

	_, err := stream.Next()
	if !errors.Is(err, io.EOF) {
		t.Fatalf("expected EOF, got %v", err)
	}

	if stream.ImageID() != testBuildImageID {
		t.Fatalf("unexpected image ID: %q", stream.ImageID())
	}

	_, err = stream.Next()
	if !errors.Is(err, io.EOF) {
		t.Fatalf("expected repeated EOF, got %v", err)
	}
}

func TestBuildStreamQuietSuccess(t *testing.T) {
	stream := newTestBuildStream(t,
		image.BuildReport{
			Stream: testBuildImageID + "\n",
		},
	)

	report, err := stream.Next()
	if err != nil {
		t.Fatalf("read quiet build report: %v", err)
	}

	if report.Stream != testBuildImageID+"\n" {
		t.Fatalf("unexpected report: %q", report.Stream)
	}

	if stream.ImageID() != "" {
		t.Fatal("image ID exposed before EOF")
	}

	_, err = stream.Next()
	if !errors.Is(err, io.EOF) {
		t.Fatalf("expected EOF, got %v", err)
	}

	if stream.ImageID() != testBuildImageID {
		t.Fatalf("unexpected image ID: %q", stream.ImageID())
	}
}

func TestBuildStreamErrors(t *testing.T) {
	tests := []struct {
		name    string
		report  image.BuildReport
		message string
	}{
		{
			name: "error field",
			report: image.BuildReport{
				Error: "build failed",
			},
			message: "build failed",
		},
		{
			name: "error detail",
			report: image.BuildReport{
				ErrorDetail: &image.BuildErrorDetail{
					Message: "detailed build failure",
				},
			},
			message: "detailed build failure",
		},
		{
			name: "error field takes precedence",
			report: image.BuildReport{
				Error: "primary error",
				ErrorDetail: &image.BuildErrorDetail{
					Message: "secondary error",
				},
			},
			message: "primary error",
		},
		{
			name: "error with progress output",
			report: image.BuildReport{
				Stream: "RUN command failed\n",
				Error:  "exit status 42",
			},
			message: "exit status 42",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stream := newTestBuildStream(t, tt.report)

			report, err := stream.Next()

			var buildErr *BuildError
			if !errors.As(err, &buildErr) {
				t.Fatalf("expected BuildError, got %v", err)
			}

			if buildErr.Message != tt.message {
				t.Fatalf("unexpected message: %q",
					buildErr.Message)
			}

			if err.Error() != "image build: "+tt.message {
				t.Fatalf("unexpected error: %v", err)
			}

			if report.Stream != tt.report.Stream {
				t.Fatal("progress output was not preserved")
			}

			if report.Error != tt.report.Error {
				t.Fatal("error report was not preserved")
			}

			if tt.report.ErrorDetail != nil {
				if report.ErrorDetail == nil ||
					report.ErrorDetail.Message !=
						tt.report.ErrorDetail.Message {
					t.Fatal("error detail was not preserved")
				}
			}

			if stream.ImageID() != "" {
				t.Fatal("failed build exposed an image ID")
			}

			_, repeatedErr := stream.Next()
			if repeatedErr != err {
				t.Fatalf("expected terminal error, got %v",
					repeatedErr)
			}
		})
	}
}

func TestBuildStreamIncomplete(t *testing.T) {
	tests := []struct {
		name    string
		reports []image.BuildReport
	}{
		{
			name: "empty stream",
		},
		{
			name: "progress only",
			reports: []image.BuildReport{
				{Stream: "STEP 1/2: FROM busybox\n"},
			},
		},
		{
			name: "short image ID",
			reports: []image.BuildReport{
				{Stream: "a45f15fbd1c4\n"},
			},
		},
		{
			name: "embedded image ID",
			reports: []image.BuildReport{
				{Stream: "Built " + testBuildImageID + "\n"},
			},
		},
		{
			name: "candidate followed by progress",
			reports: []image.BuildReport{
				{Stream: testBuildImageID + "\n"},
				{Stream: "Build still running\n"},
			},
		},
		{
			name: "candidate followed by empty report",
			reports: []image.BuildReport{
				{Stream: testBuildImageID + "\n"},
				{},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stream := newTestBuildStream(t, tt.reports...)

			for range tt.reports {
				if _, err := stream.Next(); err != nil {
					t.Fatalf("read build report: %v", err)
				}
			}

			_, err := stream.Next()
			if !errors.Is(err, ErrIncompleteBuild) {
				t.Fatalf("expected ErrIncompleteBuild, got %v",
					err)
			}

			if stream.ImageID() != "" {
				t.Fatal("incomplete build exposed an image ID")
			}

			_, repeatedErr := stream.Next()
			if !errors.Is(repeatedErr, ErrIncompleteBuild) {
				t.Fatalf("unexpected terminal error: %v",
					repeatedErr)
			}
		})
	}
}

func TestBuildStreamFakeImageID(t *testing.T) {
	fakeID := strings.Repeat("a", 64)

	stream := newTestBuildStream(t,
		image.BuildReport{
			Stream: fakeID + "\n",
		},
		image.BuildReport{
			Stream: "Build continued after fake image ID\n",
		},
		image.BuildReport{
			Stream: testBuildImageID + "\n",
		},
	)

	for range 3 {
		if _, err := stream.Next(); err != nil {
			t.Fatalf("read build report: %v", err)
		}

		if stream.ImageID() != "" {
			t.Fatal("image ID exposed before completion")
		}
	}

	_, err := stream.Next()
	if !errors.Is(err, io.EOF) {
		t.Fatalf("expected EOF, got %v", err)
	}

	if stream.ImageID() != testBuildImageID {
		t.Fatalf("unexpected image ID: %q", stream.ImageID())
	}
}

func TestBuildStreamFakeImageIDThenFailure(t *testing.T) {
	stream := newTestBuildStream(t,
		image.BuildReport{
			Stream: strings.Repeat("a", 64) + "\n",
		},
		image.BuildReport{
			Error: "exit status 42",
		},
	)

	if _, err := stream.Next(); err != nil {
		t.Fatalf("read fake image ID: %v", err)
	}

	if stream.ImageID() != "" {
		t.Fatal("fake image ID exposed")
	}

	_, err := stream.Next()

	var buildErr *BuildError
	if !errors.As(err, &buildErr) {
		t.Fatalf("expected BuildError, got %v", err)
	}

	if stream.ImageID() != "" {
		t.Fatal("failed build exposed an image ID")
	}
}

func TestBuildStreamMalformedJSON(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{
			name: "invalid JSON",
			body: "not JSON",
		},
		{
			name: "truncated JSON",
			body: `{"stream":"unfinished`,
		},
		{
			name: "invalid field type",
			body: `{"stream":42}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stream := newBuildStream(
				io.NopCloser(strings.NewReader(tt.body)),
			)
			defer stream.Close()

			_, err := stream.Next()
			if err == nil {
				t.Fatal("expected decoder error")
			}

			if errors.Is(err, io.EOF) ||
				errors.Is(err, ErrIncompleteBuild) {
				t.Fatalf("unexpected error: %v", err)
			}

			if !strings.Contains(
				err.Error(), "read image build stream",
			) {
				t.Fatalf("missing error context: %v", err)
			}

			if stream.ImageID() != "" {
				t.Fatal("invalid stream exposed an image ID")
			}
		})
	}
}

func TestBuildStreamImageIDThenMalformedJSON(t *testing.T) {
	body := `{"stream":"` + testBuildImageID + `\n"}` +
		"\n" + `{"stream":`

	stream := newBuildStream(
		io.NopCloser(strings.NewReader(body)),
	)
	defer stream.Close()

	if _, err := stream.Next(); err != nil {
		t.Fatalf("read image ID report: %v", err)
	}

	_, err := stream.Next()
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("expected unexpected EOF, got %v", err)
	}

	if stream.ImageID() != "" {
		t.Fatal("corrupted stream exposed an image ID")
	}
}

func TestBuildStreamImageIDThenReadError(t *testing.T) {
	tests := []struct {
		name string
		err  error
	}{
		{
			name: "canceled",
			err:  context.Canceled,
		},
		{
			name: "deadline exceeded",
			err:  context.DeadlineExceeded,
		},
		{
			name: "transport failure",
			err:  errors.New("connection reset"),
		},
		{
			name: "unexpected EOF",
			err:  io.ErrUnexpectedEOF,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := io.MultiReader(
				strings.NewReader(
					`{"stream":"`+testBuildImageID+`\n"}`+"\n",
				),
				buildStreamErrorReader{err: tt.err},
			)

			stream := newBuildStream(io.NopCloser(body))
			defer stream.Close()

			if _, err := stream.Next(); err != nil {
				t.Fatalf("read image ID report: %v", err)
			}

			_, err := stream.Next()
			if !errors.Is(err, tt.err) {
				t.Fatalf("expected %v, got %v", tt.err, err)
			}

			if stream.ImageID() != "" {
				t.Fatal("interrupted stream exposed an image ID")
			}
		})
	}
}

type buildStreamErrorReader struct {
	err error
}

func (r buildStreamErrorReader) Read([]byte) (int, error) {
	return 0, r.err
}

type buildStreamTestBody struct {
	io.Reader
	closeCalls int
	closeErr   error
}

func (b *buildStreamTestBody) Close() error {
	b.closeCalls++
	return b.closeErr
}

func TestBuildStreamClose(t *testing.T) {
	body := &buildStreamTestBody{
		Reader: strings.NewReader(""),
	}

	stream := newBuildStream(body)

	if err := stream.Close(); err != nil {
		t.Fatalf("close build stream: %v", err)
	}

	if body.closeCalls != 1 {
		t.Fatalf("unexpected close count: %d", body.closeCalls)
	}
}

func TestBuildStreamCloseError(t *testing.T) {
	expected := errors.New("close failure")

	body := &buildStreamTestBody{
		Reader:   strings.NewReader(""),
		closeErr: expected,
	}

	stream := newBuildStream(body)

	if err := stream.Close(); !errors.Is(err, expected) {
		t.Fatalf("expected %v, got %v", expected, err)
	}
}

func TestIsBuildImageID(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  bool
	}{
		{"valid image ID", testBuildImageID, true},
		{"all digits", strings.Repeat("1", 64), true},
		{"lowercase hex", strings.Repeat("f", 64), true},
		{"empty", "", false},
		{"too short", strings.Repeat("a", 63), false},
		{"too long", strings.Repeat("a", 65), false},
		{"uppercase", strings.Repeat("A", 64), false},
		{"non hexadecimal", strings.Repeat("g", 64), false},
		{"prefixed", "sha256:" + testBuildImageID, false},
		{"whitespace", testBuildImageID + "\n", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isBuildImageID(tt.value); got != tt.want {
				t.Fatalf("isBuildImageID(%q) = %t, want %t",
					tt.value, got, tt.want)
			}
		})
	}
}
