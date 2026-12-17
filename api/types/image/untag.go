package image

// UntagOptions selects the names to remove from an image.
type UntagOptions struct {
	// Repository is the image repository to untag.
	Repository string

	// Tag is the image tag to remove.
	// An empty value leaves tag selection to the server.
	Tag string

	// All explicitly requests removal of every name.
	// It must not be combined with Repository or Tag.
	// This is an SDK-side option.
	All bool
}
