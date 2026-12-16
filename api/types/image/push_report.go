package image

// PushReport represents a report emitted by an image push operation.
type PushReport struct {
	// Stream contains human-readable progress output.
	Stream string `json:"stream,omitempty"`

	// Error contains a server-side push failure.
	Error string `json:"error,omitempty"`

	// ManifestDigest identifies the successfully pushed manifest.
	ManifestDigest string `json:"manifestdigest,omitempty"`
}
