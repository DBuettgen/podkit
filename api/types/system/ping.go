package system

// Ping contains metadata returned by the Podman API.
type Ping struct {
	APIVersion       string
	LibpodAPIVersion string
	OSType           string
}
