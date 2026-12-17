# Native Image Untagging

Removes image names through the native Podman Libpod API
without deleting the underlying image.

## Usage

Remove a specific tag:

    go run ./examples/image-untag SOURCE REPOSITORY TAG

Remove the default tag:

    go run ./examples/image-untag SOURCE REPOSITORY

Explicitly remove every tag:

    go run ./examples/image-untag -all SOURCE

## SDK Usage

    err := cli.Images().Untag(
        ctx,
        "localhost/myapp:latest",
        image.UntagOptions{
            Repository: "localhost/myapp",
            Tag:        "stable",
        },
    )

## Safety

Removing every tag requires an explicit All option.
Empty options are rejected before an HTTP request is sent.

Validated against Podman 6.2.1.
