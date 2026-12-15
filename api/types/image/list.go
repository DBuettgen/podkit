package image

import "github.com/dbuettgen/podkit/api/types/filters"

// ListOptions configures the image listing operation.
type ListOptions struct {
	// All includes intermediate images.
	All bool

	// Filters restricts the images returned by the server.
	Filters filters.Args
}
