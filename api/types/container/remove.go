package container

// RemoveOptions configures a container removal request.
type RemoveOptions struct {
	// Force allows removal of a running container.
	Force bool

	// Volumes removes associated anonymous volumes.
	Volumes bool

	// Timeout is the grace period in seconds when force is enabled.
	Timeout *uint64
}

// RemoveReport describes the result of a container removal.
type RemoveReport struct {
	ID    string `json:"Id"`
	Error string `json:"Err,omitempty"`
}
