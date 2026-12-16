package image

import (
	"testing"
	"time"

	"github.com/dbuettgen/podkit/api/types/registry"
)

func TestManifestFormatConstants(t *testing.T) {
	tests := []struct {
		name string
		got  ManifestFormat
		want string
	}{
		{
			name: "OCI",
			got:  ManifestFormatOCI,
			want: "oci",
		},
		{
			name: "Docker schema 1",
			got:  ManifestFormatV2S1,
			want: "v2s1",
		},
		{
			name: "Docker schema 2",
			got:  ManifestFormatV2S2,
			want: "v2s2",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.got) != tt.want {
				t.Errorf(
					"format = %q, want %q",
					tt.got,
					tt.want,
				)
			}
		})
	}
}

func TestCompressionFormatConstants(t *testing.T) {
	tests := []struct {
		name string
		got  CompressionFormat
		want string
	}{
		{
			name: "gzip",
			got:  CompressionFormatGzip,
			want: "gzip",
		},
		{
			name: "zstd",
			got:  CompressionFormatZstd,
			want: "zstd",
		},
		{
			name: "zstd chunked",
			got:  CompressionFormatZstdChunked,
			want: "zstd:chunked",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.got) != tt.want {
				t.Errorf(
					"compression format = %q, want %q",
					tt.got,
					tt.want,
				)
			}
		})
	}
}

func TestPushOptionsZeroValue(t *testing.T) {
	var opts PushOptions

	if opts.Auth != nil {
		t.Error("expected nil authentication")
	}

	if opts.Format != "" {
		t.Error("expected empty manifest format")
	}

	if opts.CompressionFormat != "" {
		t.Error("expected empty compression format")
	}

	if opts.CompressionLevel != nil {
		t.Error("expected nil compression level")
	}

	if opts.ForceCompressionFormat != nil {
		t.Error("expected nil force compression format")
	}

	if opts.RemoveSignatures != nil {
		t.Error("expected nil remove signatures")
	}

	if opts.TLSVerify != nil {
		t.Error("expected nil TLS verification")
	}

	if opts.Retry != nil {
		t.Error("expected nil retry")
	}

	if opts.RetryDelay != 0 {
		t.Error("expected zero retry delay")
	}
}

func TestPushOptionsExplicitValues(t *testing.T) {
	compressionLevel := 3
	forceCompression := true
	removeSignatures := true
	tlsVerify := false
	retry := uint64(3)

	auth := &registry.AuthConfig{
		Username:      "podkit",
		Password:      "test-password",
		ServerAddress: "127.0.0.1:5000",
	}

	opts := PushOptions{
		Auth:                   auth,
		Format:                 ManifestFormatOCI,
		CompressionFormat:      CompressionFormatZstd,
		CompressionLevel:       &compressionLevel,
		ForceCompressionFormat: &forceCompression,
		RemoveSignatures:       &removeSignatures,
		TLSVerify:              &tlsVerify,
		Retry:                  &retry,
		RetryDelay:             2 * time.Second,
	}

	if opts.Auth != auth {
		t.Error("unexpected authentication configuration")
	}

	if opts.Format != ManifestFormatOCI {
		t.Error("unexpected manifest format")
	}

	if opts.CompressionFormat != CompressionFormatZstd {
		t.Error("unexpected compression format")
	}

	if opts.CompressionLevel == nil ||
		*opts.CompressionLevel != 3 {
		t.Error("unexpected compression level")
	}

	if opts.ForceCompressionFormat == nil ||
		!*opts.ForceCompressionFormat {
		t.Error("expected forced compression format")
	}

	if opts.RemoveSignatures == nil ||
		!*opts.RemoveSignatures {
		t.Error("expected signature removal")
	}

	if opts.TLSVerify == nil || *opts.TLSVerify {
		t.Error("expected disabled TLS verification")
	}

	if opts.Retry == nil || *opts.Retry != 3 {
		t.Error("unexpected retry count")
	}

	if opts.RetryDelay != 2*time.Second {
		t.Error("unexpected retry delay")
	}
}

func TestPushOptionsExplicitZeroValues(t *testing.T) {
	disabled := false
	compressionLevel := 0
	retry := uint64(0)

	opts := PushOptions{
		CompressionLevel:       &compressionLevel,
		ForceCompressionFormat: &disabled,
		RemoveSignatures:       &disabled,
		TLSVerify:              &disabled,
		Retry:                  &retry,
	}

	if opts.CompressionLevel == nil ||
		*opts.CompressionLevel != 0 {
		t.Error("expected explicit zero compression level")
	}

	if opts.ForceCompressionFormat == nil ||
		*opts.ForceCompressionFormat {
		t.Error("expected explicit false force compression")
	}

	if opts.RemoveSignatures == nil ||
		*opts.RemoveSignatures {
		t.Error("expected explicit false signature removal")
	}

	if opts.TLSVerify == nil || *opts.TLSVerify {
		t.Error("expected explicit false TLS verification")
	}

	if opts.Retry == nil || *opts.Retry != 0 {
		t.Error("expected explicit zero retry count")
	}
}

func TestPushOptionsCustomFormats(t *testing.T) {
	opts := PushOptions{
		Format:            ManifestFormat("future-format"),
		CompressionFormat: CompressionFormat("future-compression"),
	}

	if string(opts.Format) != "future-format" {
		t.Error("custom manifest format was not preserved")
	}

	if string(opts.CompressionFormat) != "future-compression" {
		t.Error("custom compression format was not preserved")
	}
}
