# Security Policy

The maintainers take the security of **CB-Tumblebug** (along with its companion multi-cloud driver engine, **CB-Spider**), its credential handling, and its AI/MCP interfaces seriously. We appreciate responsible disclosure from security researchers and users.

## Supported Versions

Security fixes are released for the latest published release line and the `main` branch. Users running older versions are encouraged to upgrade to the latest release on [CB-Tumblebug Releases](https://github.com/cloud-barista/cb-tumblebug/releases) (and [CB-Spider Releases](https://github.com/cloud-barista/cb-spider/releases)).

| Version | Supported |
| ------- | --------- |
| Latest minor release (see Releases) | :white_check_mark: |
| `main` branch (active development) | :white_check_mark: |
| Older releases | :x: |

## Reporting a Vulnerability

**Please do not report security vulnerabilities through public GitHub issues, pull requests, or discussions.**

### Preferred Channel: GitHub Private Vulnerability Reporting

Report vulnerabilities privately through GitHub Security Advisories:

- **CB-Tumblebug**: https://github.com/cloud-barista/cb-tumblebug/security/advisories/new
- **CB-Spider**: https://github.com/cloud-barista/cb-spider/security/advisories/new

### Alternative Channel: Email

If you are unable to use GitHub Security Advisories, contact the maintainers privately at:

- **Contact**: `contact-to-cloud-barista@googlegroups.com` (please mark the subject with `[SECURITY] CB-Tumblebug`)

### What to Include in Your Report

To help us reproduce and resolve the issue quickly, please include:

- A clear description of the vulnerability and potential impact
- Affected component and version(s) (e.g., CB-Tumblebug REST API, CB-Spider driver, MCP Server, AgentGateway, OpenBao integration, SSH/Bastion) and deployment mode (Kubernetes/Helm or Docker Compose)
- Step-by-step reproduction instructions, proof-of-concept request/payload, or logs (with any personal credentials redacted)
- Suggested remediation or mitigations, if known

## Response and Disclosure Timeline

We follow a coordinated vulnerability disclosure process aligned with CNCF security practices:

1. **Acknowledgment**: A maintainer will acknowledge receipt of your report within **3 business days**.
2. **Triage and Confirmation**: We will investigate, attempt to reproduce, and confirm severity within **7 business days**.
3. **Fix and Release**: For confirmed vulnerabilities, we will develop a fix, prepare a security release, and coordinate a CVE (via GitHub Security Advisories) when applicable.
4. **Coordinated Disclosure**: We follow a **90-day coordinated disclosure timeline** from initial report (or earlier by mutual agreement once a patched release is published).

## Security Bulletins

Published security advisories and release notes are announced through:

- [GitHub Security Advisories](https://github.com/cloud-barista/cb-tumblebug/security/advisories)
- [GitHub Releases](https://github.com/cloud-barista/cb-tumblebug/releases)
- [GitHub Discussions](https://github.com/cloud-barista/cb-tumblebug/discussions)

## Operational Security Best Practices

When running CB-Tumblebug in shared or production environments:

- **Never commit CSP credentials**: Keep `~/.cloud-barista/credentials.yaml` outside version control and encrypt credentials (`make enc-cred`, stored in OpenBao at runtime).
- **Replace default development credentials**: Change default API basic-auth credentials (`default:default`) and database passwords before exposing any endpoint outside `localhost`.
- **Protect MCP and Gateway endpoints**: Enable Envoy Gateway TLS, `agentgateway` with strict JWT/JWKS authentication (`make k-mcp-auth-on`), Kubernetes NetworkPolicies, and server-side FinOps budget guardrails when connecting AI agents.
- **Out of scope**: Outages or vulnerabilities originating exclusively inside third-party CSP APIs, or misconfigurations where default local-dev credentials are intentionally exposed to the public internet without access controls.
