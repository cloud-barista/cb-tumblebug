# Contributing to CB-Tumblebug

Thank you for your interest in contributing to **CB-Tumblebug**! We welcome contributions of all kinds from both new and experienced contributors across all organizations.

## Ways to Contribute

- **Bug Reports & Feature Requests**: Open an issue on [GitHub Issues](https://github.com/cloud-barista/cb-tumblebug/issues).
- **Code & Tests**: Fix bugs, add unit/integration tests, improve CSP support, or implement items on the [Roadmap](./ROADMAP.md).
- **Documentation & Use Cases**: Improve guides under `docs/`, add deployment templates under `init/templates/`, or contribute use-case scripts under `scripts/usecases/`.
- **Reviews & Community Support**: Help answer questions in [GitHub Discussions](https://github.com/cloud-barista/cb-tumblebug/discussions) and review open pull requests.

## Code of Conduct

Participation in this project is governed by our [Code of Conduct](./CODE_OF_CONDUCT.md) (adopting the CNCF Code of Conduct). By participating, you agree to uphold this standard.

## Development Setup

1. **Fork and clone** the repository:
   ```bash
   git clone https://github.com/<your-username>/cb-tumblebug.git
   cd cb-tumblebug
   git remote add upstream https://github.com/cloud-barista/cb-tumblebug.git
   ```
2. **Run locally** on Kubernetes (Helm + kind) or Docker Compose:
   ```bash
   make k-up     # Kubernetes / Helm stack (recommended)
   # or
   make compose  # Docker Compose stack
   ```
3. **Run unit tests** before opening a pull request:
   ```bash
   go test ./...
   ```
4. **Update Swagger docs** if you changed REST API annotations or models:
   ```bash
   make swag
   ```

## Pull Request Process

1. Create a descriptive branch from `main` (e.g., `feat/my-feature` or `fix/issue-123`).
2. Keep pull requests focused and include unit tests or verification notes where applicable.
3. Follow clear commit messages (Conventional Commits such as `feat(scope): ...`, `fix(scope): ...`, `docs: ...` are encouraged).
4. **Sign off every commit with DCO** (see below).
5. Open a pull request against `cloud-barista/cb-tumblebug:main`. Maintainers listed in [MAINTAINERS.md](./MAINTAINERS.md) will review and merge approved PRs.

## Developer Certificate of Origin (DCO) & License

All contributions to CB-Tumblebug are licensed under the **Apache License 2.0** ([LICENSE](./LICENSE)).

Every commit must include a `Signed-off-by` trailer certifying the [Developer Certificate of Origin (DCO)](https://developercertificate.org/):

```bash
git commit -s -m "feat(infra): describe your change"
```

This adds:

```text
Signed-off-by: Your Name <your.email@example.com>
```

## Security and Credential Safety

- **Never commit cloud credentials or secrets** (such as `~/.cloud-barista/credentials.yaml`, `credentials.conf`, SSH private keys, or API tokens). Always keep credentials outside the repository and use `make gen-cred` / `make enc-cred` (stored in OpenBao at runtime).
- **Do not report security vulnerabilities publicly.** Follow the private reporting process in [SECURITY.md](./SECURITY.md).

## Helpful Project Links

- [Roadmap](./ROADMAP.md)
- [Maintainers](./MAINTAINERS.md)
- [Governance](./GOVERNANCE.md)
- [Adopters](./ADOPTERS.md)
- [Security Policy](./SECURITY.md)
- [Code of Conduct](./CODE_OF_CONDUCT.md)
- [Developer Guides & Feature Docs](./docs/)
