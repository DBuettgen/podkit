package image

import "github.com/dbuettgen/podkit/api/types/registry"

// BuildFormat specifies the output image manifest format.
type BuildFormat string

const (
	// BuildFormatOCI specifies the OCI image manifest format.
	BuildFormatOCI BuildFormat = "application/vnd.oci.image.manifest.v1+json"

	// BuildFormatDocker specifies the Docker V2 image manifest format.
	BuildFormatDocker BuildFormat = "application/vnd.docker.distribution.manifest.v2+json"
)

// BuildOptions configures an image build.
type BuildOptions struct {
	// Containerfile specifies the Containerfile path within the build context.
	Containerfile string

	// Tags specifies the references assigned to the resulting image.
	Tags []string

	// BuildArgs specifies build-time argument values.
	BuildArgs map[string]string

	// Labels specifies labels added to the resulting image.
	Labels map[string]string

	// Target specifies the target stage of a multi-stage build.
	Target string

	// NoCache disables the use of cached build layers.
	NoCache *bool

	// Layers enables intermediate image layer caching.
	Layers *bool

	// Remove removes intermediate containers after a successful build.
	Remove *bool

	// ForceRemove removes intermediate containers even if the build fails.
	ForceRemove *bool

	// PullPolicy controls when base images are pulled.
	PullPolicy PullPolicy

	// Format specifies the output image manifest format.
	// If empty, OCI is used explicitly for native build cache compatibility.
	Format BuildFormat

	// Platform specifies the target platform, such as linux/amd64.
	Platform string

	// AuthConfigs specifies authentication for registries used during the build.
	AuthConfigs registry.AuthConfigs

	// TLSVerify controls TLS certificate verification for registry connections.
	TLSVerify *bool

	// Quiet suppresses build progress output.
	Quiet *bool
}
