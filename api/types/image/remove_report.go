package image

// RemoveReport represents the result of an image removal operation.
type RemoveReport struct {
	// Deleted contains the image IDs reported as deleted by the server.
	// The list may not include every image removed during the operation.
	Deleted []string `json:"Deleted"`

	// Untagged contains the image references reported as untagged.
	Untagged []string `json:"Untagged"`

	// ExitCode contains the server-reported operation exit code.
	ExitCode int `json:"ExitCode"`

	// Errors contains error messages reported by the server.
	Errors []string `json:"Errors"`
}
