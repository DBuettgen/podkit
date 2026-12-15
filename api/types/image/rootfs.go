package image

// RootFS describes the root filesystem of an image.
type RootFS struct {
	Type string `json:"Type"`

	// Layers contains the ordered, uncompressed layer digests.
	Layers []string `json:"Layers"`
}
