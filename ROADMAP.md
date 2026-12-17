# Podkit Roadmap

## Mission

Build a comprehensive, idiomatic Go SDK for the native Podman Libpod API, with predictable behavior, typed interfaces, strong test coverage and minimal dependencies.

The long-term scope includes low-level API bindings, higher-level workload management and Compose-compatible application orchestration.

## Engineering Principles

- Native Libpod API first.
- No implicit dependency on the Podman CLI.
- Idiomatic Go interfaces.
- Typed public request and response models.
- Explicit handling of destructive operations.
- Context cancellation and predictable resource ownership.
- Preserve API error and response semantics.
- Reuse shared transport and error-handling infrastructure.
- Keep the core SDK free of external Go module dependencies.
- Validate API contracts against real Podman environments.
- Document version-specific behavior and unsupported features.

Optional higher-level modules may introduce dependencies when justified, without adding them to the core SDK.

The remaining endpoint lists are development targets. Audit them against the existing implementation and supported Libpod versions before starting each milestone.

## Milestone Overview

| Milestone | Scope | Status |
| --- | --- | --- |
| 1 | Core SDK | Completed |
| 2 | Container API | In progress |
| 3 | Image and Registry API | In progress |
| 4 | Volume API | Planned |
| 5 | Network API | Planned |
| 6 | Pod API | Planned |
| 7 | Advanced Libpod APIs | Planned |
| 8 | Remote Connectivity and Reliability | Planned |
| 9 | High-Level Workload Management | Planned |
| 10 | Compose Support | Planned |
| 11 | Stable SDK | Planned |

## Milestone 1 — Core SDK

- [x] Core HTTP client
- [x] Unix socket transport
- [x] HTTP(S) transport
- [x] Rootless and rootful socket discovery on Linux
- [x] Environment-based configuration
- [x] API version negotiation
- [x] API version validation
- [x] Context-aware requests
- [x] Structured API errors
- [x] Error classification
- [x] Custom HTTP client support
- [x] Shared JSON streaming utilities
- [x] Multiplexed stream decoding

## Milestone 2 — Container API

### Implemented

- [x] Container creation
- [x] Container listing
- [x] Container inspection
- [x] Container existence checks
- [x] Container lifecycle management
- [x] Container wait and exit-status handling
- [x] Container rename
- [x] Container removal
- [x] Container updates
- [x] Container logs
- [x] Container statistics
- [x] Container filesystem diff
- [x] Container process inspection
- [x] Container export
- [x] Container healthchecks

### Remaining and Advanced Coverage

- [ ] Audit existing lifecycle and control endpoint coverage
- [ ] Complete remaining lifecycle operations
- [ ] Container archive operations
- [ ] Container filesystem copy operations
- [ ] Exec session creation
- [ ] Exec session inspection
- [ ] Exec session startup
- [ ] Exec terminal resizing
- [ ] Container attach
- [ ] Interactive terminal support
- [ ] Container terminal resizing
- [ ] Container commit
- [ ] Container mounting and unmounting where supported
- [ ] Checkpoint and restore where supported
- [ ] Container pruning
- [ ] Complete container API contract coverage
- [ ] Complete container API integration coverage

## Milestone 3 — Image and Registry API

### Implemented

- [x] Image listing
- [x] Image inspection
- [x] Image existence checks
- [x] Registry authentication
- [x] Native image pull
- [x] Native image push
- [x] Native image build
- [x] Native image removal
- [x] Image tagging
- [x] Image untagging
- [x] Image save and archive export
- [x] Multi-image archive export
- [x] Image load
- [x] Image pruning
- [x] Image history

### Integration Coverage

- [x] Authenticated push and pull integration tests
- [x] Native build round-trip integration tests
- [x] Native image removal integration tests
- [x] Image tagging and untagging round-trip tests
- [x] Image save and load round-trip tests
- [x] Isolated image pruning integration tests
- [x] Native image history integration tests
- [ ] Extended registry authentication compatibility tests
- [ ] External-container pruning integration tests
- [ ] Persistent build-cache pruning integration tests

### Remaining Native Operations

- [ ] Image search
- [ ] Image import
- [ ] Image filesystem changes
- [ ] Image dependency tree
- [ ] Image name resolution
- [ ] Batch image removal
- [ ] Server-side image loading
- [ ] Server-side build contexts
- [ ] Image SCP where supported
- [ ] Audit image mounting and unmounting API availability

### Advanced Coverage

- [ ] Audit native image endpoints and supported API versions
- [ ] Audit image build option coverage
- [ ] Audit image pull and push option coverage
- [ ] Extended image inspection options
- [ ] Complete image API contract coverage
- [ ] Complete image API integration coverage

Manifest lists, OCI image indexes and multi-architecture
workflows are tracked under Milestone 7.

## Milestone 4 — Volume API

- [ ] Typed volume options and reports
- [ ] Volume creation
- [ ] Volume listing
- [ ] Volume inspection
- [ ] Volume existence checks
- [ ] Volume removal
- [ ] Volume pruning
- [ ] Volume import and export where supported
- [ ] Driver-specific options
- [ ] Volume labels and filters
- [ ] Persistence testing
- [ ] Container volume integration tests
- [ ] Resource ownership and cleanup tests

## Milestone 5 — Network API

- [ ] Typed network options and reports
- [ ] Network creation
- [ ] Network listing
- [ ] Network inspection
- [ ] Network existence checks
- [ ] Container connection
- [ ] Container disconnection
- [ ] Network configuration updates where supported
- [ ] IPAM configuration
- [ ] Subnet and gateway configuration
- [ ] IPv4 support
- [ ] IPv6 support
- [ ] Network aliases
- [ ] DNS configuration
- [ ] Network removal
- [ ] Network pruning
- [ ] Multi-container connectivity integration tests
- [ ] Rootless networking integration tests

## Milestone 6 — Pod API

- [ ] Typed pod options and reports
- [ ] Pod creation
- [ ] Pod listing
- [ ] Pod inspection
- [ ] Pod existence checks
- [ ] Pod startup
- [ ] Pod shutdown
- [ ] Pod restart
- [ ] Pod pause
- [ ] Pod unpause
- [ ] Pod kill
- [ ] Pod statistics
- [ ] Pod process inspection
- [ ] Pod removal
- [ ] Pod pruning
- [ ] Infra container configuration
- [ ] Shared namespace integration tests
- [ ] Multi-container pod integration tests

## Milestone 7 — Advanced Libpod APIs

### System API

- [ ] Complete system information coverage
- [ ] Complete version information coverage
- [ ] Streaming system events
- [ ] Storage usage and disk accounting
- [ ] System maintenance and pruning
- [ ] System resource filtering

### Secrets API

- [ ] Secret creation
- [ ] Secret listing
- [ ] Secret inspection
- [ ] Secret existence checks
- [ ] Secret removal
- [ ] Secret driver options
- [ ] Secret injection integration tests
- [ ] Secure handling of sensitive data

### Manifest API

- [ ] Manifest creation
- [ ] Manifest inspection
- [ ] Manifest existence checks
- [ ] Manifest image addition
- [ ] Manifest image removal
- [ ] Manifest annotations
- [ ] Manifest publishing
- [ ] Manifest removal
- [ ] OCI image index support
- [ ] Multi-architecture integration tests

### Additional Native APIs

- [ ] Kubernetes YAML deployment operations where exposed
- [ ] Kubernetes YAML generation where exposed
- [ ] Artifact management where exposed
- [ ] Quadlet operations where exposed
- [ ] Systemd unit generation where exposed
- [ ] Remaining supported native Libpod endpoints

## Milestone 8 — Remote Connectivity and Reliability

### Remote Connectivity

- [ ] SSH transport
- [ ] Remote connection configuration
- [ ] SSH authentication
- [ ] SSH host key verification
- [ ] TLS configuration review
- [ ] Custom certificate authority support
- [ ] Mutual TLS configuration where applicable

### Reliability

- [ ] Streaming cancellation
- [ ] Event reconnection policies
- [ ] Explicit retry policies
- [ ] Timeout consistency
- [ ] Error-handling consistency
- [ ] Large payload testing
- [ ] Long-running stream testing
- [ ] Concurrent client usage testing
- [ ] Resource lifecycle verification

### Compatibility

- [x] Local rootless integration validation against Podman 6.2.1
- [ ] Extended rootless integration environments
- [ ] Rootful integration environments
- [ ] Remote Podman integration environments
- [ ] Supported Podman version compatibility matrix
- [ ] Platform-specific compatibility documentation
- [ ] CI-based compatibility testing

## Milestone 9 — High-Level Workload Management

- [ ] Reusable container configuration helpers
- [ ] Resource dependency graphs
- [ ] Resource ownership tracking
- [ ] Idempotent workload operations
- [ ] Workload health management
- [ ] Workload readiness management
- [ ] Explicit update policies
- [ ] Explicit recreation policies
- [ ] Explicit cleanup of owned workload resources
- [ ] Partial-failure handling
- [ ] Rollback policies

This layer will build on the native SDK rather than replace the low-level API.

## Milestone 10 — Compose Support

The goal is to support multi-service application workloads through both explicit podman-compose interoperability and native Compose orchestration.

### Compose Project Model

- [ ] Support compose.yaml and compose.yml
- [ ] Support legacy Compose filenames
- [ ] Typed project configuration
- [ ] Typed service configuration
- [ ] Typed network configuration
- [ ] Typed volume configuration
- [ ] Config and secret definitions
- [ ] Environment variable interpolation
- [ ] Environment files
- [ ] Multiple Compose files
- [ ] Configuration merge semantics
- [ ] Project names
- [ ] Profiles
- [ ] Configuration validation

### Native Compose Orchestration

- [ ] Project resource planning
- [ ] Service dependency graphs
- [ ] Service dependency ordering
- [ ] Healthcheck-based startup dependencies
- [ ] Image pull integration
- [ ] Image build integration
- [ ] Network provisioning
- [ ] Volume provisioning
- [ ] Port mappings
- [ ] Service discovery
- [ ] Service creation
- [ ] Service startup
- [ ] Service shutdown
- [ ] Service restart
- [ ] Service removal
- [ ] Service scaling
- [ ] Project status
- [ ] Project logs
- [ ] Service execution
- [ ] Service attach
- [ ] Workload recreation
- [ ] Workload reconciliation
- [ ] Project resource ownership
- [ ] Idempotent project lifecycle management

### Planned Compose Operations

- [ ] up
- [ ] down
- [ ] start
- [ ] stop
- [ ] restart
- [ ] build
- [ ] pull
- [ ] push
- [ ] ps
- [ ] logs
- [ ] exec
- [ ] run
- [ ] config
- [ ] rm

### Podman Compose Interoperability

- [ ] Optional integration with the podman-compose provider
- [ ] Explicit external provider selection and execution
- [ ] Provider version detection
- [ ] Provider capability detection
- [ ] Compatibility tests against podman-compose
- [ ] Compose Specification conformance tests
- [ ] Multi-service application integration tests
- [ ] Rootless Compose workflows
- [ ] Native Compose implementation coverage documentation

### Architecture

The preferred long-term architecture is a native Compose orchestration layer built on the core Libpod SDK.

External Compose providers may be supported through a separate, explicit adapter.

Provider execution must not become an implicit requirement of the core SDK.

YAML parsing and other optional dependencies should be isolated in a separate module if required.

The native implementation will establish its supported Compose Specification coverage through documented capabilities and conformance tests.

## Milestone 11 — Stable SDK

### API Completeness

- [ ] Maintain a native endpoint coverage inventory
- [ ] Review all public API names and signatures
- [ ] Review public request and response models
- [ ] Document supported and unsupported options
- [ ] Complete native Libpod endpoint coverage for declared versions

### Quality Assurance

- [ ] Establish a supported Podman version policy
- [ ] Complete cross-version contract testing
- [ ] Complete cross-version integration testing
- [ ] Complete rootless and rootful testing
- [ ] Review concurrency guarantees
- [ ] Review resource lifecycle guarantees
- [ ] Complete security and transport review
- [ ] Establish regression testing requirements

### Release Engineering

- [ ] Automated CI quality gates
- [ ] Automated releases
- [ ] Semantic versioning
- [ ] Changelog maintenance
- [ ] Migration documentation
- [ ] Public API stability guarantees
- [ ] Compatibility documentation
- [ ] Publish stable v1.0.0 release

Early v0.x releases may be published before the complete roadmap is implemented.

## Definition of Done

A native API operation is considered complete when it has:

- A validated native REST API contract
- Typed request options and response models
- Correct query parameter handling
- Correct path encoding
- Context-aware execution
- Consistent API error behavior
- Correct response body lifecycle management
- Unit tests
- HTTP contract tests
- Integration tests where feasible
- Documented limitations
- Documented destructive side effects

Complete API coverage means covering the supported native Libpod endpoints of the declared compatibility versions.

It does not imply support for every Podman CLI command, platform-specific feature or future API version.

## References

- [Podman Libpod API](https://docs.podman.io/en/latest/_static/api.html)
- [Compose Specification](https://compose-spec.github.io/compose-spec/)
- [Podman Compose documentation](https://docs.podman.io/en/latest/markdown/podman-compose.1.html)
- [podman-compose](https://github.com/containers/podman-compose)
