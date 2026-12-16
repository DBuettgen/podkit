package image

import (
	"time"

	"github.com/dbuettgen/podkit/api/types/registry"
)

// PullPolicy defines when an image should be pulled from a registry.
type PullPolicy string

const (
	// PullPolicyAlways always attempts to pull the image.
	PullPolicyAlways PullPolicy = "always"

	// PullPolicyMissing pulls only when the image is not available locally.
	PullPolicyMissing PullPolicy = "missing"

	// PullPolicyNever uses only locally available images.
	PullPolicyNever PullPolicy = "never"

	// PullPolicyNewer pulls when the registry image digest differs.
	PullPolicyNewer PullPolicy = "newer"
)

// PullOptions contains optional parameters for pulling images.
type PullOptions struct {
	// Auth contains optional registry credentials.
	Auth *registry.AuthConfig

	// Policy controls when an image is pulled.
	// An empty value uses the server default.
	Policy PullPolicy

	// Architecture overrides the default target architecture.
	Architecture string

	// OS overrides the default target operating system.
	OS string

	// Variant overrides the default architecture variant.
	Variant string

	// AllTags pulls all tags from an image repository.
	AllTags bool

	// TLSVerify controls registry TLS verification.
	// A nil value preserves the server configuration.
	TLSVerify *bool

	// Retry specifies the number of retry attempts.
	// A nil value uses the server default.
	Retry *uint64

	// RetryDelay specifies the delay between retry attempts.
	// A zero value uses the server default.
	RetryDelay time.Duration
}
