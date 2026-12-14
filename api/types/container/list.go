package container

import "github.com/dbuettgen/podkit/api/types/filters"

// ListOptions configures a container list request.
type ListOptions struct {
	// All includes stopped containers.
	All bool

	// Limit limits the number of recently created containers.
	Limit int

	// Size includes container filesystem sizes.
	Size bool

	// Sync synchronizes container state with the OCI runtime.
	Sync bool

	// Filters restricts the returned containers.
	Filters filters.Args
}
