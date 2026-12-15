package container

// UpdateOptions configures changes to an existing container.
type UpdateOptions struct {
	// Resources contains the resource constraints to update.
	Resources *ResourceLimits

	// RestartPolicy changes the container restart policy.
	// An empty value leaves the policy unchanged.
	RestartPolicy string

	// RestartRetries sets the maximum restart attempts
	// for the on-failure restart policy.
	RestartRetries *uint64
}
