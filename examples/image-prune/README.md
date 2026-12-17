# Native Image Prune

Removes unused images through the native Podman Libpod API.

## Usage

Use an explicitly selected, isolated Podman API service:

    go run ./examples/image-prune \
        -host "$ISOLATED_PODMAN_HOST" \
        -confirm \
        -filter label=io.podkit.integration.prune=target

## Options

| Option | Description |
| --- | --- |
| `-host` | Explicit Podman API endpoint |
| `-confirm` | Required authorization |
| `-all` | Include unused tagged images |
| `-external` | Include images used by external containers |
| `-build-cache` | Include persistent build cache |
| `-filter` | Restrict image selection |

## Safety

Image pruning is destructive and does not provide a dry-run mode.

The SDK requires explicit confirmation and rejects ambiguous
filter configurations. Each filter key accepts exactly one
non-empty value.

Filters named `all` or `dangling` are rejected. Use the typed
`All` option instead.

The example requires an explicit API endpoint and does not
automatically discover the default Podman socket.

Prune reports are returned as JSON, including individual
resource errors when provided by the server.
