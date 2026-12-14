package container

// StopOptions configures a container stop request.
type StopOptions struct {
	// Timeout is the grace period in seconds before forcibly stopping
	// the container. A nil value uses the container's configured timeout.
	Timeout *uint64
}
