# CB-Tumblebug Governance

This document describes the lightweight, open, vendor-neutral governance model for **CB-Tumblebug**. As the project grows, this governance model will evolve openly through community consensus.

## Principles

CB-Tumblebug follows open-source, community-driven principles:

- **Open and Transparent**: Design proposals, roadmap discussions, reviews, and release decisions take place in public via GitHub Issues, Pull Requests, and Discussions.
- **Vendor Neutral**: Technical decisions are made in the best interest of the project and its users, not any single vendor or organization.
- **Welcoming and Meritocratic**: Anyone can participate and earn greater responsibility through sustained, constructive contributions.

## Community Roles

### Contributors
Anyone who participates in the community by opening issues, reviewing pull requests, contributing code, documentation, tests, or helping other users.

### Reviewers
Contributors who have demonstrated strong familiarity with CB-Tumblebug's codebase and conventions. Reviewers are listed in [OWNERS](./OWNERS) and [MAINTAINERS.md](./MAINTAINERS.md) and review pull requests for correctness, maintainability, and test quality.

### Maintainers (Approvers)
Maintainers have merge authority (`/approve`) and share responsibility for:

- Guiding technical architecture and the [Roadmap](./ROADMAP.md)
- Reviewing and approving pull requests
- Managing releases and security responses ([SECURITY.md](./SECURITY.md))
- Upholding the [Code of Conduct](./CODE_OF_CONDUCT.md)
- Growing a diverse, multi-organization maintainer base

Active maintainers are listed in [MAINTAINERS.md](./MAINTAINERS.md) and [OWNERS](./OWNERS).

## Becoming a Reviewer or Maintainer

1. **Nomination**: An existing maintainer nominates a candidate in a public GitHub issue or pull request (or private maintainer review if sensitive) based on sustained, quality contributions over time (typically 3+ months for Reviewers, 6+ months for Maintainers).
2. **Approval**: Approval requires consensus (at least a majority of active maintainers with no unresolved objections) within 7 days.
3. **Onboarding**: Upon approval, the new Reviewer or Maintainer is added to [MAINTAINERS.md](./MAINTAINERS.md) and [OWNERS](./OWNERS) via a pull request.

## Stepping Down and Emeritus Status

Maintainers who are unable to remain active for an extended period (e.g., 6+ months of inactivity without prior notice) may voluntarily step down or be transitioned to **Emeritus Maintainer** status after maintainers attempt to reach out. Emeritus maintainers are always welcome to return when ready.

## Decision Making

- **Day-to-day changes**: Standard bug fixes and feature PRs require review and `/approve` by an active maintainer.
- **Significant architectural or breaking changes**: Proposed via a GitHub Issue or design PR to allow community discussion before implementation. Decisions are reached by **lazy consensus** (no objections after a reasonable review window, typically 5-7 business days) or, if disagreement persists, by a simple majority vote of active maintainers.
- **Governance changes**: Modifications to `GOVERNANCE.md` require supermajority (at least 2/3) approval of active maintainers via a public pull request.

## Code of Conduct and Security

- All community interactions are governed by [CODE_OF_CONDUCT.md](./CODE_OF_CONDUCT.md).
- Vulnerability handling follows [SECURITY.md](./SECURITY.md).
