# CB-Tumblebug Roadmap

This roadmap outlines the planned technical direction for **CB-Tumblebug** (together with its companion multi-cloud driver engine, **CB-Spider**). Priorities evolve openly with community feedback via [GitHub Issues](https://github.com/cloud-barista/cb-tumblebug/issues) and [GitHub Discussions](https://github.com/cloud-barista/cb-tumblebug/discussions).

> **Current Baseline (`v0.14.x`)**: Unified multi-cloud orchestration across 10 CSPs and 194+ regions, live asset catalog (98k+ specs, 234k+ images, 94% hourly pricing, 10k+ latency pairs), Kubernetes/Helm deployment (Envoy Gateway, etcd, PostgreSQL, OpenBao, OTel/ntfy), 10,456-VM verified lifecycle scale, Managed K8s & RDBMS, Object Storage, OpenTofu/MC-Terrarium VPN integration, and a production-hardened MCP server (67 tools).

---

## Strategic Pillars

### 1. Stability, Reliability, and High-Scale Performance
- **Ultra-Large-Scale Lifecycle Hardening**: Further reduce provisioning, bulk state control (suspend/resume/terminate), and cleanup latency beyond the 10,000+ VM baseline while preserving zero-orphan and low-memory guarantees.
- **High-Availability (HA) Control Plane**: Evolve CB-Tumblebug from single-replica deployment toward stateless/leader-elected multi-replica Kubernetes deployments with safe concurrent coordination.
- **State Reconciliation and Drift Recovery**: Expand automated drift detection, tombstone recovery, and self-healing reconciliation across VMs, networking, storage, Kubernetes clusters, and RDBMS resources.
- **End-to-End Multi-Cloud Regression Testing**: Broaden automated CI/E2E verification suites across CSPs and resource lifecycles to strengthen pre-1.0 to v1.0 stability.

### 2. Expanded CSP and Cloud Resource Coverage
- **Broader Provider Ecosystem**: Expand support across global hyperscalers, regional/sovereign clouds, OpenStack-based private clouds, neoclouds, and federated AI Data Centers (AIDCs), including smoother runtime onboarding of custom OpenStack endpoints.
- **Deeper Resource Maturity**: Advance partial/WIP capabilities in the [14x10 Resource Coverage Matrix](./README.md) across Managed Kubernetes (including cluster upgrades, autoscaling, and CSI integration), L4/L7 Load Balancers, Cross-CSP Site-to-Site VPN (OpenTofu/MC-Terrarium), Object Storage, Managed RDBMS, and Global DNS.
- **Cloud-Agnostic Custom Images**: Strengthen `buildAgnosticImage` snapshot and golden-image distribution workflows across all supported CSPs.

### 3. Provisioning Automation and Optimization
- **Autopilot Provisioning & Smart Fallback**: Enhance declarative multi-region/multi-zone spread provisioning (`Autopilot Provision`) to automatically handle CSP capacity stockouts (e.g., `InsufficientInstanceCapacity`), quota walls, and zone failures with pre-flight review gates.
- **Cost- and Latency-Aware Placement**: Improve multi-criteria optimization across hourly/spot pricing, inter-region RTT latency, data locality, and workload constraints.
- **Declarative Templates & Cloud-Native Operations**: Expand reusable infrastructure, security group, Kubernetes, and post-deployment `initScript` templates, alongside smoother integration with Kubernetes-native workflows and GitOps tools.

### 4. Multi-Cloud Asset Intelligence Catalog Expansion
- **Broader Automated Harvesting**: Expand continuous collection and normalization of global compute specs, accelerator metadata (GPU/NPU), curated OS & AI images, availability zones, and region metadata across all integrated CSPs.
- **Richer Pricing & Availability Signals**: Improve live pricing coverage (on-demand, spot/preemptible, storage, and managed service pricing) and real-time zone/SKU availability tracking.
- **Enhanced Latency & Topology Analytics**: Periodically refresh and expand cross-cloud inter-region RTT latency matrices and queryable catalog APIs for automated placement and FinOps analysis.

### 5. AI Inference and Accelerator Infrastructure
- **Accelerator Diversity (NVIDIA, AMD, and Emerging NPUs)**: Expand spec discovery, image curation, driver bootstrapping, and workload orchestration beyond NVIDIA GPUs to AMD GPUs and emerging AI accelerators / NPUs.
- **Federated AIDC and Neocloud GPU Pooling**: Make it seamless to pool GPU/NPU capacity across hyperscalers, sovereign clouds, and OpenStack-based neoclouds or regional AIDCs into a single logical inference or training cluster.
- **Turnkey AI Serving & Golden Images**: Maintain reproducible multi-cloud blueprints and CUDA/ROCm/NPU golden-image workflows for Kubernetes, KServe, vLLM, Ollama, Ray, and distributed observability (OTel/Prometheus/Loki/Grafana).

### 6. AI-Native Interfaces and Autonomous Operations (MCP)
- **Next-Generation MCP Server Capabilities**: Continuously refine CB-Tumblebug's MCP toolset for higher agent reliability, richer semantic discovery, token-efficient structured responses, and multi-step planning workflows so AI assistants can safely operate multi-cloud infrastructure end to end.
- **Zero-Trust AI Governance & FinOps Guardrails**: Advance `agentgateway` integration, scoped JWT/OAuth/OIDC authorization, fine-grained RBAC, auditable etcd mutation journaling, secret redaction, and multi-tier budget ceilings with Human-in-the-Loop (HITL) approval workflows.
- **Global AI Agent Execution Sandboxes**: Standardize isolated, ephemeral multi-cloud VM sandboxes for AI agents with automated lifecycle cleanup and Object Storage artifact persistence.

---

## Release Horizon

| Milestone | Focus Areas |
| --------- | ----------- |
| **Near-Term (`v0.15` - `v0.16`)** | Stability & performance hardening, expanded CSP/resource parity (Managed K8s, NLB, VPN, custom images), richer catalog & pricing coverage, enhanced Autopilot provisioning, AMD GPU / NPU groundwork, and next-gen MCP + FinOps workflows. |
| **Mid-to-Long-Term (`v1.0` & Beyond)** | Stable v1.0 REST & MCP API contracts, HA multi-replica Kubernetes control plane, comprehensive multi-accelerator (GPU/NPU) & federated AIDC orchestration, full drift reconciliation, and broad community-driven provider/plugin ecosystem. |

## How to Influence the Roadmap

- **Feature Proposals**: Open a [GitHub Issue](https://github.com/cloud-barista/cb-tumblebug/issues/new) or start a thread in [GitHub Discussions](https://github.com/cloud-barista/cb-tumblebug/discussions).
- **Contributions**: See [CONTRIBUTING.md](./CONTRIBUTING.md) to help implement roadmap items or add new CSP/use-case capabilities.
