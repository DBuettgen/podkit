package container

// KillOptions configures a container signal request.
type KillOptions struct {
	// Signal is the signal name or number to send.
	// An empty value uses the server default.
	Signal string
}
