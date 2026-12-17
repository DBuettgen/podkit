package image

// TagOptions configures an additional name for an image.
type TagOptions struct {
	// Repository is the target image repository.
	Repository string

	// Tag is the target image tag.
	// An empty value leaves tag selection to the server.
	Tag string
}
