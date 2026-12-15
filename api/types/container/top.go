package container

// TopOptions configures a container process listing.
type TopOptions struct {
	// Descriptors selects the process information to display.
	// An empty slice uses the server defaults.
	Descriptors []string
}

// TopResponse contains the process table of a container.
type TopResponse struct {
	Titles    []string   `json:"Titles"`
	Processes [][]string `json:"Processes"`
}
