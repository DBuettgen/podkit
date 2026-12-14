# Security Policy

## Supported Versions

Podkit is currently in early development and has not yet reached its first stable release.

Security fixes are applied to the main development branch.

| Version | Supported |
| --- | --- |
| `main` | Yes |
| Older development revisions | No |

## Reporting a Vulnerability

Please report security vulnerabilities privately through GitHub Security Advisories:

https://github.com/dbuettgen/podkit/security/advisories/new

Do not disclose vulnerabilities through public issues, pull requests, or discussions before they have been reviewed.

When submitting a report, please include:

- A description of the vulnerability
- Affected versions or commit hashes
- Steps to reproduce the issue
- Potential security impact
- Relevant logs or proof-of-concept code, if available

Remove credentials, access tokens, and other sensitive information from your report.

Reports will be reviewed as maintainer availability permits.

## Security Considerations

Podkit communicates directly with the Podman API. Access to a Podman socket can grant significant control over containers and the host environment.

Applications using Podkit should:

- Prefer rootless Podman where possible.
- Restrict access to Podman sockets.
- Avoid exposing unauthenticated Podman API endpoints.
- Use secure transport for remote connections.
- Avoid logging credentials or sensitive API payloads.
- Treat container configuration and external input as untrusted.

Podkit does not provide an additional authorization boundary around the Podman API.

## Responsible Disclosure

Please allow reasonable time for investigation and remediation before publicly disclosing a reported vulnerability.
