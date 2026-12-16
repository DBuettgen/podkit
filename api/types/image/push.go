package image

import (
	"time"

	"github.com/dbuettgen/podkit/api/types/registry"
)

// ManifestFormat identifies the manifest format of a pushed image.
type ManifestFormat string

const (
	ManifestFormatOCI  ManifestFormat = "oci"
	ManifestFormatV2S1 ManifestFormat = "v2s1"
	ManifestFormatV2S2 ManifestFormat = "v2s2"
)

// CompressionFormat identifies an image layer compression algorithm.
type CompressionFormat string

const (
	CompressionFormatGzip        CompressionFormat = "gzip"
	CompressionFormatZstd        CompressionFormat = "zstd"
	CompressionFormatZstdChunked CompressionFormat = "zstd:chunked"
)

// PushOptions contains optional parameters for pushing an image.
// The zero value preserves server defaults.
type PushOptions struct {
	// Auth contains credentials for the destination registry.
	Auth *registry.AuthConfig

	// Format specifies the destination manifest format.
	Format ManifestFormat

	// CompressionFormat specifies the layer compression algorithm.
	CompressionFormat CompressionFormat

	// CompressionLevel specifies the compression level.
	// Nil preserves the server default.
	CompressionLevel *int

	// ForceCompressionFormat prevents reuse of layers compressed
	// with a different algorithm.
	ForceCompressionFormat *bool

	// RemoveSignatures discards existing image signatures.
	RemoveSignatures *bool

	// TLSVerify controls registry TLS verification.
	// Nil preserves the server default.
	TLSVerify *bool

	// Retry specifies the number of server-side retry attempts.
	// Nil preserves the server default.
	Retry *uint64

	// RetryDelay specifies the delay between retry attempts.
	// Zero preserves the server default.
	RetryDelay time.Duration
}
