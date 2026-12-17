# Native Image Tagging

Adds an additional name to a locally stored image using
the native Podman Libpod API.

## Usage

    go run ./examples/image-tag SOURCE REPOSITORY [TAG]

## Examples

Tag an existing image:

    go run ./examples/image-tag \
        localhost/myapp:latest \
        localhost/myapp \
        v1.0.0

Tag an image using the server-selected default tag:

    go run ./examples/image-tag \
        localhost/myapp:v1.0.0 \
        localhost/myapp

## SDK Usage

    err := cli.Images().Tag(
        ctx,
        "localhost/myapp:latest",
        image.TagOptions{
            Repository: "localhost/myapp",
            Tag:        "v1.0.0",
        },
    )

## Behavior

- Supports local image names and IDs.
- Preserves the underlying image identity.
- Does not build or push the image.
- Delegates default tag selection to Podman.
- Returns structured API errors.

Validated against Podman 6.2.1.
