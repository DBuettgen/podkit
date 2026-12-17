# Native Image Integration Tests

This directory contains live integration tests for native Podkit image operations.

## Image Removal Roundtrip

The removal roundtrip validates the native Libpod image removal contract through the Podkit SDK.

It verifies request behavior, response semantics, error classification and resource preservation against a running Podman API service.

### Requirements

- Linux with a local Podman environment
- A running Podman API service
- Go
- Bash
- curl
- jq
- Standard Linux command-line utilities
- A locally available linux/amd64 BusyBox 1.37 image
- Podkit and the Podman CLI targeting the same image store

Enable the rootless API socket on a systemd-based host:

```sh
systemctl --user enable --now podman.socket
```

If the required base image is not available, download it explicitly:

```sh
podman pull --platform linux/amd64 docker.io/library/busybox:1.37
```

### Usage

From the repository root:

```sh
bash integration/image/remove-roundtrip.sh
```

Preserve diagnostic evidence after a successful run:

```sh
PODKIT_KEEP_EVIDENCE=1 \
    bash integration/image/remove-roundtrip.sh
```

### Test Coverage

| Test case | Expected result |
| --- | --- |
| Removal by name | Successful removal |
| Removal by ID | Successful removal |
| Missing image with default options | HTTP 404 |
| Missing image with Ignore=false | HTTP 404 |
| Missing image with Ignore=true | Successful response |
| Multi-tag image, first tag | Untagged without image deletion |
| Multi-tag image, final tag | Successful removal |
| Image with dependent container | HTTP 409 |
| Typed dependency conflict classification | HTTP 409 |
| Forced removal | Image and owned container removed |
| Empty manifest with LookupManifest=false | Successful removal |
| Empty manifest with LookupManifest=true | Successful removal |

### Acceptance Criteria

| Metric | Expected result |
| --- | ---: |
| Removal requests | 12 |
| Successful responses | 8 |
| Expected HTTP 404 responses | 2 |
| Expected HTTP 409 responses | 2 |
| Unexpected failures | 0 |
| Removed fixture images and manifests | 6 |
| Removed fixture containers | 1 |

The original resource inventory must be restored after the complete roundtrip.

### Contract Validation

The roundtrip verifies:

- Optional boolean query parameter behavior
- Native removal reports
- Structured API errors
- Conflict error classification
- Preservation of zero-value reports on API errors
- Removal by image name
- Removal by full image ID
- Missing-image behavior
- Preservation of an image when only one tag is removed
- Protection of an image with container dependencies
- Explicit forced removal of an owned test container and image
- Empty manifest list removal
- Exact fixture inventory changes

### Resource Preservation

The integration test captures a dynamic baseline of the existing Podman resource inventory.

It verifies preservation of:

- Existing image identities
- Existing image metadata
- Existing containers
- Existing container states
- Existing volumes
- The original base image

Image inventory comparisons use unique full image IDs because Podman may return multiple inventory records for an image with multiple tags.

Complete inventory records are retained for independent metadata comparisons.

Time-dependent container status descriptions are excluded from normalized inventory comparisons.

Container identity and actual state remain independently verified.

## Safety

The roundtrip creates uniquely named fixtures and verifies their ownership before removal.

It includes a controlled forced-removal test.

Run it against an isolated or disposable local Podman environment.

Do not perform concurrent image or container mutations during the test.

The test does not perform global image pruning.

Ownership and inventory checks are not atomic and do not provide protection against concurrent external storage modifications.

## Cleanup and Diagnostics

Successful runs remove their test fixtures and temporary diagnostic workspace.

Failed runs preserve diagnostic evidence and may leave test fixtures for investigation.

No additional automatic Podman resource cleanup is performed after a failure.

Diagnostic workspaces are created under:

```text
/tmp/podkit-remove-roundtrip.*
```

Each complete successful run generates a machine-readable final acceptance report:

```text
final/result.json
```

Use `PODKIT_KEEP_EVIDENCE=1` to retain the workspace and report.

## Validated Environment

Runtime validation was performed against:

| Component | Version |
| --- | --- |
| Podman | 6.2.1 |
| Libpod API | 6.2.1 |
| Go | 1.27.5 |
| Operating system | Linux |
| Architecture | amd64 |

The complete removal roundtrip passed with all twelve expected request results and no unexpected failures.

These results establish compatibility for the tested operations and environment, not exhaustive cross-version compatibility.

## Native API Contract

The native single-image removal endpoint is:

```text
DELETE /libpod/images/{name}
```

The SDK supports the following removal options:

| Option | Description |
| --- | --- |
| `Force` | Force removal, potentially removing associated containers |
| `Ignore` | Ignore missing images |
| `LookupManifest` | Enable manifest lookup behavior |

The SDK preserves the distinction between omitted optional boolean values and explicitly provided true or false values.

The native removal report contains:

- `Deleted`
- `Untagged`
- `ExitCode`
- `Errors`

The SDK does not expose a NoPrune option for this endpoint on the tested API.

See [Podman issue #30528](https://github.com/podman-container-tools/podman/issues/30528).

Forced removal may remove associated containers.

The returned removal report may not enumerate every image removed by the server.

## Validated Scope and Limitations

- Manifest testing covers empty local manifest lists.
- Ordinary image existence checks and manifest existence checks may differ.
- Successful HTTP status codes are not directly captured by the SDK example.
- Expected API error statuses are verified.
- Safety checks are not atomic.
- Complete manifest API coverage remains outside the scope of this roundtrip.
- Cross-version compatibility requires additional validation.

## Dependencies

The Podman CLI and integration tools are used for fixture preparation and independent validation.

They are not runtime dependencies of the Podkit SDK.

## Related Documentation

- [Podkit README](../../README.md)
- [Podkit Roadmap](../../ROADMAP.md)
- [Registry Integration Tests](../registry/README.md)

## Image Tagging and Untagging Roundtrip

Run the combined native integration test:

    bash integration/image/tag-roundtrip.sh

Preserve diagnostic evidence:

    PODKIT_KEEP_EVIDENCE=1 bash integration/image/tag-roundtrip.sh

The roundtrip validates:

- Tagging by image name and ID
- Default tag selection
- Missing-image error responses
- Explicit tag removal
- Default tag removal
- Explicit removal of all tags
- Preservation of the untagged image
- Preservation of unrelated image metadata
- Restoration of the original image inventory

The test uses a uniquely named scratch image with ownership labels.
It does not perform forced removal or global pruning.

Validated against Podman 6.2.1.

## Image Save/Load Roundtrip

Run the native archive integration test:

    bash integration/image/save-load-roundtrip.sh

Preserve diagnostic evidence:

    PODKIT_KEEP_EVIDENCE=1 bash integration/image/save-load-roundtrip.sh

The roundtrip validates:

- OCI archive export and restoration
- Docker archive export and restoration through standard input
- Multi-image archive export and restoration
- Original image IDs
- Image configuration and labels
- Repository tags
- Root filesystem layer identity
- Rejection of invalid archives
- Preservation of unrelated image metadata
- Restoration of the original image inventory

The test creates uniquely named scratch images.
It does not delete existing user images or perform global pruning.

Runtime execution and cross-format manifest digest equality
are outside the scope of this roundtrip.

Validated against Podman 6.2.1.

## Native Image Prune Roundtrip

Run from the repository root:

    bash integration/image/prune-roundtrip.sh

The roundtrip creates a dedicated Podman storage environment
with a VFS driver and a separate Unix API socket.

It verifies:

- Filtered dangling-image pruning
- Filtered pruning of unused tagged images
- Unfiltered pruning within isolated storage
- Exact removed image identities
- Preservation of container-dependent images
- Restoration of the isolated resource inventory
- Preservation of the original Podman resource inventory

The isolated storage identity is verified before every
prune request. The API service is stopped after execution.

Diagnostic workspaces are retained for inspection.

External-container and persistent build-cache options are
covered by HTTP contract tests, but not by live fixtures
in this roundtrip.

Validated against Podman 6.2.1.

## Native Image History Verification

Requires locally available BusyBox 1.37 and Nginx Alpine images.

Run from the repository root:

    bash integration/image/history-verify.sh

The integration test verifies:

- Single-entry and multi-entry image histories
- Equality between native REST responses and SDK responses
- Image name and ID lookup equivalence
- HTTP 404 handling
- Preservation of the original image inventory

The test performs read-only operations and does not download,
create or remove images.

Validated against Podman 6.2.1.
