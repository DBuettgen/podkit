# Podkit

[![CI](https://github.com/dbuettgen/podkit/actions/workflows/ci.yml/badge.svg)](https://github.com/dbuettgen/podkit/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/dbuettgen/podkit.svg)](https://pkg.go.dev/github.com/dbuettgen/podkit)
[![License](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](LICENSE)

A native Go SDK for the Podman Libpod API.

Podkit provides an idiomatic, typed Go client for interacting with Podman through its native REST API, without relying on the Podman CLI or the Docker compatibility API.

## Overview

Podkit originated from [Tidefly](https://github.com/tidefly-oss/tidefly-plane) and is being developed as an independent, general-purpose SDK for applications integrating with Podman.

The long-term goal is comprehensive coverage of the native Libpod API, complemented by higher-level workload management and Compose support.

## Features

- Native Libpod REST API client
- Automatic rootless and rootful socket discovery on Linux
- Unix socket and HTTP(S) transports
- API version negotiation and validation
- Context-aware HTTP requests
- Structured API errors and error classification
- Typed request options and response models
- Custom HTTP client support
- Streaming response processing
- Multiplexed stream decoding
- Registry authentication
- No external Go module dependencies

## API Coverage

| API area | Implemented capabilities | Status |
| --- | --- | --- |
| Core | Connection, ping, transports, API versions, error handling | Available |
| Containers | Create, list, inspect, exists, lifecycle, update, logs, stats, diff, top, export, healthchecks | Partial |
| Images | List, inspect, exists, pull, push, build, remove | Partial |
| Registry | Authentication and authenticated image transfers | Available |
| Pods | Pod lifecycle and management | Planned |
| Networks | Network lifecycle and container connectivity | Planned |
| Volumes | Volume lifecycle and management | Planned |
| Exec and attach | Interactive execution and terminal streams | Planned |
| Secrets | Secret management | Planned |
| Manifests | Dedicated manifest management | Planned |
| System | Events, storage management and maintenance | Partial |
| SSH | Remote transport | Planned |
| Compose | Provider integration and native orchestration | Planned |

API families marked as partial already contain implemented functionality but do not yet provide complete endpoint coverage.

See [ROADMAP.md](ROADMAP.md) for the complete development roadmap.

## Project Status

Podkit is under active development and has not yet reached its first stable release.

Public APIs may change before v1.0.0.

Implemented operations are covered by unit tests, HTTP contract tests and selected live integration tests.

Compatibility is established for tested operations and environments rather than assumed across all Podman versions.

## Installation

```sh
go get github.com/dbuettgen/podkit@main
```

Use the Go version declared in [go.mod](go.mod).

## Quick Start

Enable the rootless Podman API socket on a systemd-based Linux host:

```sh
systemctl --user enable --now podman.socket
```

Connect to Podman:

```go
package main

import (
    "context"
    "fmt"
    "log"
    "time"

    "github.com/dbuettgen/podkit/client"
)

func main() {
    ctx, cancel := context.WithTimeout(
        context.Background(),
        5*time.Second,
    )
    defer cancel()

    cli, err := client.New(
        client.FromEnv,
        client.WithAPIVersionNegotiation(),
    )
    if err != nil {
        log.Fatal(err)
    }
    defer cli.Close()

    if _, err := cli.Ping(ctx); err != nil {
        log.Fatal(err)
    }

    if err := cli.NegotiateAPIVersion(ctx); err != nil {
        log.Fatal(err)
    }

    fmt.Println("Connected to Podman")
    fmt.Println("Host:", cli.Host())
    fmt.Println("API version:", cli.ClientVersion())
}
```

## Configuration

Podkit supports explicit client options and environment-based configuration.

| Variable | Description |
| --- | --- |
| `CONTAINER_HOST` | Podman API endpoint |
| `PODMAN_API_VERSION` | Fixed Libpod API version |

Environment variables are loaded when `client.FromEnv` is provided.

To configure a specific socket:

```go
cli, err := client.New(
    client.WithHost("unix:///run/podman/podman.sock"),
    client.WithAPIVersionNegotiation(),
)
```

Treat access to the Podman API socket as privileged access to the corresponding Podman environment.

Use trusted endpoints and appropriate transport security.

## Examples

The [examples](examples/) directory contains executable examples for container management and native image operations.

### Core

| Example | Description |
| --- | --- |
| [quickstart](examples/quickstart/) | Connect to Podman |

### Containers

| Example | Description |
| --- | --- |
| [containers](examples/containers/) | List containers |
| [create](examples/create/) | Create a container |
| [control](examples/control/) | Control containers |
| [lifecycle](examples/lifecycle/) | Manage container lifecycle |
| [manage](examples/manage/) | Manage containers |
| [inspect](examples/inspect/) | Inspect containers |
| [exists](examples/exists/) | Check container existence |
| [update](examples/update/) | Update containers |
| [logs](examples/logs/) | Read container logs |
| [stats](examples/stats/) | Read container statistics |
| [top](examples/top/) | Inspect container processes |
| [diff](examples/diff/) | Inspect filesystem changes |
| [export](examples/export/) | Export container filesystems |
| [healthcheck](examples/healthcheck/) | Execute healthchecks |

### Images

| Example | Description |
| --- | --- |
| [images](examples/images/) | List images |
| [image-exists](examples/image-exists/) | Check image existence |
| [image-inspect](examples/image-inspect/) | Inspect an image |
| [image-pull](examples/image-pull/) | Pull an image |
| [image-push](examples/image-push/) | Push an image |
| [image-build](examples/image-build/) | Build an image |
| [image-remove](examples/image-remove/) | Remove an image |

## Testing

Podkit uses multiple layers of testing:

- Unit tests
- HTTP contract tests
- JSON serialization tests
- Transport tests
- Response lifecycle tests
- Race detection
- Live Podman integration tests

Live integration coverage includes:

- Authenticated registry push and pull
- Native image build, push and pull round trips
- Native image removal
- Missing-image error handling
- Multi-tag image removal
- Container dependency conflicts
- Forced removal
- Empty local manifest list removal
- Resource inventory preservation

Integration documentation:

- [Registry integration tests](integration/registry/README.md)
- [Image integration tests](integration/image/README.md)

Integration tools and container fixtures are development infrastructure, not SDK runtime dependencies.

Run live integration tests only against an appropriate local Podman environment and follow the documented safety requirements.

## Roadmap

Podkit aims to provide comprehensive native Libpod API coverage.

- [x] Core SDK infrastructure
- [x] Transport configuration
- [x] Structured error handling
- [x] API version negotiation
- [x] Automatic socket discovery
- [x] Initial container API coverage
- [x] Initial image API coverage
- [x] Registry authentication
- [x] Native image pull, push, build, removal, tagging, untagging, save, load, pruning and history
- [x] Initial live integration tests
- [ ] Complete container API
- [ ] Complete image API
- [ ] Volume API
- [ ] Network API
- [ ] Pod API
- [ ] Secrets and manifest management
- [ ] Exec and attach
- [ ] System events and maintenance
- [ ] SSH transport
- [ ] High-level workload management
- [ ] podman-compose interoperability
- [ ] Native Compose orchestration
- [ ] Stable SDK release

See [ROADMAP.md](ROADMAP.md) for detailed milestones and acceptance criteria.

## Development

```sh
git clone https://github.com/dbuettgen/podkit.git
cd podkit

go build ./...
go vet ./...
go test -race -cover ./...
```

## Contributing

Contributions, bug reports and feature requests are welcome.

See [CONTRIBUTING.md](CONTRIBUTING.md) for development guidelines.

For security-related issues, see [SECURITY.md](SECURITY.md).

## License

Podkit is licensed under the [Apache License 2.0](LICENSE).

## Disclaimer

Podkit is an independent open-source project and is not affiliated with or endorsed by the Podman project.
