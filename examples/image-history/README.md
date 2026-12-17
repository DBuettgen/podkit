# Native Image History

Retrieves image build history through the native Podman Libpod API.

## Usage

    go run ./examples/image-history docker.io/library/busybox:1.37

The image can be identified by name, ID or digest reference.

## Behavior

- Returns typed image history entries.
- Preserves server-provided entry ordering.
- Preserves creation timestamps, commands, tags, sizes and comments.
- Returns structured API errors for missing images.
- Supports context cancellation.
- Does not modify local images.

History entries are not necessarily equivalent to filesystem layers.

Validated against Podman 6.2.1.
