# Native Image Save

Exports locally stored images through the native Podman Libpod API.

## Usage

Export an image using the server-selected format:

    go run ./examples/image-save IMAGE > image.tar

Export a Docker archive:

    go run ./examples/image-save \
        -format docker-archive \
        IMAGE > image.tar

Export multiple images:

    go run ./examples/image-save \
        -format docker-archive \
        IMAGE1 IMAGE2 > images.tar

## Supported Formats

- oci-archive
- docker-archive
- oci-dir
- docker-dir

## SDK Usage

    stream, err := cli.Images().Save(
        ctx,
        "localhost/myapp:latest",
        image.SaveOptions{
            Format: image.SaveFormatOCIArchive,
        },
    )
    if err != nil {
        return err
    }
    defer stream.Close()

    _, err = io.Copy(destination, stream)

## Behavior

- Streams binary archive data without buffering the complete image.
- Supports single-image and multi-image exports.
- Preserves server-selected defaults.
- Supports optional compression.
- Requires the caller to close returned streams.
- Does not remove or modify local images.

Validated against Podman 6.2.1.
