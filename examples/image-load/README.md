# Native Image Load

Restores images from archives through the native Podman Libpod API.

## Usage

Load an image archive:

    go run ./examples/image-load image.tar

Load an archive from standard input:

    go run ./examples/image-load - < image.tar

## SDK Usage

    report, err := cli.Images().Load(ctx, archive)

The archive is supplied as an io.Reader.
The returned LoadReport contains the loaded image names.

## Behavior

- Streams archive data directly to the Podman API.
- Supports OCI and Docker image archives.
- Supports archives containing multiple images.
- Returns a typed completion report.
- Preserves native API errors.
- Does not require external Go dependencies.

Loading archives may create or update local image references.
Only load trusted archives.

Validated against Podman 6.2.1.
