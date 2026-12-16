package testutil

import (
	"errors"
	"io"
	"testing"

	"github.com/dbuettgen/podkit/api/types/image"
)

// PushDigest is a fixture digest used by image push tests.
const PushDigest = "sha256:a2937676a863574244c3ff5ce2baea48a1e60a84894d564681bdcccb005ab9f4"

// AssertPushCompletion verifies the final manifest digest
// and successful exhaustion of an image push stream.
func AssertPushCompletion(
	t testing.TB,
	stream interface {
		Next() (image.PushReport, error)
	},
	wantDigest string,
) {
	t.Helper()

	report, err := stream.Next()
	if err != nil {
		t.Fatal(err)
	}

	if report.ManifestDigest != wantDigest {
		t.Errorf(
			"digest = %q, want %q",
			report.ManifestDigest,
			wantDigest,
		)
	}

	_, err = stream.Next()

	if !errors.Is(err, io.EOF) {
		t.Fatalf("expected EOF, got %v", err)
	}
}

// BuildImageID is a fixture image ID used by image build tests.
const BuildImageID = "a45f15fbd1c41c6a7a325e5f8a02c87985f86fda496e6f8010687d28ea597b9a"
