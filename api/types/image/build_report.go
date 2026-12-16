package image

// BuildReport represents a report emitted during an image build.
type BuildReport struct {
	Stream      string            `json:"stream,omitempty"`
	Error       string            `json:"error,omitempty"`
	ErrorDetail *BuildErrorDetail `json:"errorDetail,omitempty"`
}

// BuildErrorDetail contains additional information about a build failure.
type BuildErrorDetail struct {
	Message string `json:"message,omitempty"`
}
