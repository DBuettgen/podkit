package image

// RemoveOptions contains optional parameters for removing an image.
// The zero value preserves server defaults.
type RemoveOptions struct {
	// Force enables forced removal, which may also remove containers
	// associated with the image.
	Force *bool

	// Ignore suppresses errors when the specified image does not exist.
	Ignore *bool

	// LookupManifest enables lookup of manifest lists.
	LookupManifest *bool
}
