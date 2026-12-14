# Contributing to Podkit

Thank you for your interest in contributing to Podkit.

Contributions of all kinds are welcome, including bug fixes, new API endpoints, tests, documentation, and examples.

## Getting Started

1. Fork the repository.
2. Clone your fork.
3. Create a branch for your changes.
4. Implement and test your changes.
5. Submit a pull request.

## Development Requirements

- Go, as specified in `go.mod`
- Git
- Podman for manual API testing

A running Podman instance is not required for unit tests.

## Development Guidelines

Podkit aims to provide a clean, idiomatic Go SDK for the native Podman Libpod API.

When contributing:

- Prefer the Go standard library.
- Avoid unnecessary external dependencies.
- Use the native Libpod API rather than the Docker compatibility API.
- Accept `context.Context` for operations involving network requests.
- Reuse the existing request and response infrastructure.
- Handle errors explicitly.
- Keep public APIs consistent and predictable.
- Document exported types and functions.
- Add tests for new functionality and bug fixes.
- Keep changes focused and avoid unrelated refactoring.

## Project Structure

| Directory | Purpose |
| --- | --- |
| `api/` | Public API types and version utilities |
| `client/` | Public client and API operations |
| `errdefs/` | Error classification |
| `internal/` | Internal implementation details |
| `examples/` | Runnable usage examples |

## Testing

Before submitting a pull request, run:

```sh
go fmt ./...
go build ./...
go vet ./...
go test -race -cover ./...
```

Unit tests should be deterministic and should not depend on a running Podman instance.

HTTP API operations should generally be tested using `net/http/httptest`.

## Commit Messages

Use clear and descriptive commit messages. Conventional Commits are preferred.

Examples:

```text
feat: add container list endpoint
fix: handle empty API responses
test: add transport unit tests
docs: update quickstart example
refactor: simplify request handling
ci: update test workflow
```

## Pull Requests

Pull requests should:

- Describe the purpose of the change.
- Reference related issues where applicable.
- Include relevant tests.
- Pass all CI checks.
- Update documentation when public behavior changes.

For larger architectural changes, open an issue before starting implementation.

## Reporting Bugs

When reporting a bug, include:

- Podkit version or commit hash
- Podman version
- Go version
- Operating system
- Steps to reproduce
- Expected and actual behavior

Do not include credentials, tokens, or other sensitive information.

## Security

Do not report security vulnerabilities through public issues.

Follow the instructions in [SECURITY.md](SECURITY.md).

## License

By submitting a contribution, you agree to license your contribution under the Apache License 2.0.
