# Local Registry Integration Tests

This directory provides an isolated, authenticated OCI Distribution registry for Podkit integration testing.

The tests validate native image building, registry authentication, image publishing and image restoration.

## Requirements

- Linux with Podman
- Bash
- Go
- curl
- jq
- Standard Linux command-line utilities
- A running Podman API service
- Internet access for initial image downloads
- Available TCP port 5000
- A locally available linux/amd64 BusyBox 1.37 image
- Podman CLI support for image removal with --no-prune for the build roundtrip

The Podman CLI and Podkit must target the same local image store.

Run the tests without concurrent changes to the test resources.

## Registry Configuration

| Setting | Value |
| --- | --- |
| Address | `127.0.0.1:5000` |
| Container | `podkit-test-registry` |
| Username | `podkit` |
| Password | `podkit-integration-test` |
| Authentication | Basic Authentication |
| Password hashing | bcrypt |
| TLS | Disabled |

The registry is bound to the IPv4 loopback interface.

## Setup

From the repository root:

```sh
bash integration/registry/setup.sh
```

Ensure that the required base image is available:

```sh
podman pull --platform linux/amd64 docker.io/library/busybox:1.37
```

## Authentication Verification

Without credentials:

```sh
curl -i http://127.0.0.1:5000/v2/
```

Expected status: `401 Unauthorized`.

With invalid credentials:

```sh
curl -i \
    --user podkit:invalid-password \
    http://127.0.0.1:5000/v2/
```

Expected status: `401 Unauthorized`.

With valid credentials:

```sh
curl -i \
    --user podkit:podkit-integration-test \
    http://127.0.0.1:5000/v2/
```

Expected status: `200 OK`.

## Authenticated Push/Pull Roundtrip

Run the integration test:

```sh
bash integration/registry/roundtrip.sh
```

The roundtrip verifies:

- Authenticated native image push
- Registry manifest digest integrity
- Targeted local image removal
- Rejection of missing credentials
- Rejection of invalid credentials
- Authenticated native image pull
- Image ID preservation
- Image metadata preservation
- Root filesystem layer identity
- Image architecture and operating system
- Restored image execution
- Filesystem payload integrity

Each execution uses unique image references to avoid conflicts with existing images.

## Native Build/Push/Pull Roundtrip

The build roundtrip validates the complete native image workflow against the authenticated local registry.

It uses the Podkit image-build, image-push and image-pull examples to build, publish and restore an image through the native Libpod API.

Run the integration test:

```sh
bash integration/registry/build-roundtrip.sh
```

For repeated validation:

```sh
for iteration in 1 2 3; do
    bash integration/registry/build-roundtrip.sh || break
done
```

The build roundtrip verifies:

- Native image building
- Build arguments and labels
- Authenticated native image push
- Authenticated native image pull
- OCI manifest digest integrity
- OCI configuration digest integrity
- Root filesystem layer identity
- Preservation of the original image ID
- Preservation of image metadata and configuration
- Preservation of the registry manifest digest
- Byte-for-byte identical runtime output
- Preservation of the runtime environment
- Preservation of the working directory
- Preservation of the original base image

Build, push and pull operations use Podkit.

The Podman CLI is used for independent validation, runtime execution and targeted image removal.

## Cleanup and Diagnostics

Successful runs remove their final local test images and temporary working directories.

Failed runs preserve diagnostic files and may leave test resources available for investigation.

Intermediate build images may remain because the build roundtrip deliberately uses CLI image removal with --no-prune.

This CLI option is not a Podkit RemoveImage option.

Registry-side test content remains available until the registry fixture is removed.

After testing:

```sh
bash integration/registry/cleanup.sh
```

Registry cleanup removes:

- The managed registry container
- Its anonymous volumes
- Generated authentication files

Downloaded images and unrelated Podman resources are preserved.

## Security

The registry uses unencrypted HTTP and public, disposable test credentials.

It is intended exclusively for local integration testing.

Never expose it to external networks or reuse its credentials in production.

Generated authentication files are excluded from version control.

## Dependencies

The registry and its supporting tools are integration infrastructure.

They do not introduce external Go module dependencies into the Podkit SDK.

## Related Documentation

- [Podkit README](../../README.md)
- [Podkit Roadmap](../../ROADMAP.md)
- [Native Image Integration Tests](../image/README.md)
