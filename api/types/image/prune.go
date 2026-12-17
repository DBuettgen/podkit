package image

import "github.com/dbuettgen/podkit/api/types/filters"

// PruneOptions configures the removal of unused images.
type PruneOptions struct {
	// Confirm explicitly authorizes this destructive operation.
	// This is an SDK-side option.
	Confirm bool

	// All includes unused images, not just dangling images.
	All *bool

	// External permits pruning images used by external containers.
	External *bool

	// BuildCache includes persistent build cache.
	BuildCache *bool

	// Filters restricts the images selected by the server.
	// Each filter key must have exactly one non-empty value.
	Filters filters.Args
}
