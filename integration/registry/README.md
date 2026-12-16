# Local Registry Integration Environment

This directory provides a disposable, authenticated OCI Distribution registry for Podkit integration testing.

## Requirements

- Podman
- Bash
- curl
- Internet access for the initial container image downloads
- Available TCP port 5000

## Start the registry

```bash
./integration/registry/setup.sh
```

## Registry configuration

| Setting | Value |
| --- | --- |
| Address | `127.0.0.1:5000` |
| Username | `podkit` |
| Password | `podkit-integration-test` |
| Authentication | Basic Authentication |
| Password hashing | bcrypt |
| TLS | Disabled |
| Container | `podkit-test-registry` |

The registry is bound exclusively to the IPv4 loopback interface.

## Verify authentication

Without credentials:

```bash
curl -i http://127.0.0.1:5000/v2/
```

Expected status: `401 Unauthorized`.

With invalid credentials:

```bash
curl -i \
    --user podkit:invalid-password \
    http://127.0.0.1:5000/v2/
```

Expected status: `401 Unauthorized`.

With valid credentials:

```bash
curl -i \
    --user podkit:podkit-integration-test \
    http://127.0.0.1:5000/v2/
```

Expected status: `200 OK`.

## Cleanup

```bash
./integration/registry/cleanup.sh
```

Cleanup removes the managed registry container, its anonymous volumes, and generated authentication files. Downloaded container images and unrelated Podman resources are preserved.

## Security

This environment is intended exclusively for local integration testing.

The credentials are public test fixtures and must never be reused in production. Registry communication uses unencrypted HTTP. Do not expose the registry to external networks.

Generated authentication files are excluded from version control.

## Dependencies

The registry and password-generation container images are test infrastructure only. They do not introduce external Go module dependencies into Podkit.

## Authenticated Push/Pull Round Trip

The round-trip integration test validates image integrity across
an authenticated registry push and pull.

Start the local registry:

```bash
./integration/registry/setup.sh
```

Ensure the required base image is available:

```bash
podman pull docker.io/library/busybox:1.37
```

Run the integration test:

```bash
./integration/registry/roundtrip.sh
```

The test:

- Builds an isolated image with a unique filesystem payload.
- Pushes the image using the Podkit SDK.
- Verifies the manifest digest against the registry.
- Removes the original local test image.
- Verifies that unauthenticated pulls are rejected.
- Verifies that invalid credentials are rejected.
- Pulls the image using the Podkit SDK.
- Compares image IDs, configuration, root filesystem layers,
  manifest digests, architecture and operating system.
- Executes the restored image and verifies its filesystem payload.
- Removes temporary local images and build artifacts.

Each execution uses unique image references to avoid conflicts
with existing images.

Registry artifacts remain available until the registry environment
is removed.

Clean up the registry after testing:

```bash
./integration/registry/cleanup.sh
```

The registry uses HTTP and disposable test credentials.
It is intended exclusively for local integration testing.
