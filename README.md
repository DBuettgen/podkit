# Podkit

[![CI](https://github.com/dbuettgen/podkit/actions/workflows/ci.yml/badge.svg)](https://github.com/dbuettgen/podkit/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/dbuettgen/podkit.svg)](https://pkg.go.dev/github.com/dbuettgen/podkit)
[![License](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](LICENSE)

A native Go SDK for the Podman Libpod API.

Podkit provides an idiomatic Go client for interacting with Podman through its native REST API, without relying on the Podman CLI or the Docker compatibility layer.

## Overview

Podkit originated from [Tidefly](https://github.com/tidefly-oss/tidefly-plane) and is being developed as an independent, general-purpose SDK for applications that integrate with Podman.

The project focuses on a clean public API, predictable behavior, minimal dependencies, and testability.

## Features

- Native Libpod REST API client
- Automatic rootless and rootful socket discovery on Linux
- Unix socket and HTTP(S) transports
- Automatic API version negotiation
- API version parsing and validation
- Context-aware HTTP requests
- Structured API errors and error classification
- Custom HTTP client support
- No external dependencies

## Project Status

Podkit is under active development and has not yet reached its first stable release. Public APIs may change before v1.0.0.

## Installation

```sh
go get github.com/dbuettgen/podkit@main
```

## Quick Start

Start the rootless Podman API service:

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

    ping, err := cli.Ping(ctx)
    if err != nil {
        log.Fatal(err)
    }

    if err := cli.NegotiateAPIVersion(ctx); err != nil {
        log.Fatal(err)
    }

    fmt.Println("Connected to Podman")
    fmt.Println("Host:", cli.Host())
    fmt.Println("API version:", ping.LibpodAPIVersion)
    fmt.Println("Client version:", cli.ClientVersion())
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

## Roadmap

- [x] Core HTTP client
- [x] Transport configuration
- [x] Structured error handling
- [x] API version negotiation
- [x] API version validation
- [x] Automatic socket discovery
- [ ] Container API
- [ ] Image API
- [ ] Pod API
- [ ] Network API
- [ ] Volume API
- [ ] Exec and attach
- [ ] Streaming and events
- [ ] SSH transport
- [ ] Integration tests
- [ ] Initial release

## Development

```sh
git clone https://github.com/dbuettgen/podkit.git
cd podkit

go build ./...
go vet ./...
go test -race -cover ./...
```

## Contributing

Contributions, bug reports, and feature requests are welcome.

See [CONTRIBUTING.md](CONTRIBUTING.md) for development guidelines.

For security-related issues, see [SECURITY.md](SECURITY.md).

## License

Podkit is licensed under the [Apache License 2.0](LICENSE).

## Disclaimer

Podkit is an independent open-source project and is not affiliated with or endorsed by the Podman project.
