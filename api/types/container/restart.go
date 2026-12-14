package container

// RestartOptions configures a container restart request.
type RestartOptions struct {
	// Timeout is the grace period in seconds before forcibly stopping
	// the container during restart.
	Timeout *uint64
}
