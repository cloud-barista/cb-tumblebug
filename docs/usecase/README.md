# CB-Tumblebug Multi-Cloud Use Cases

> 🌐 **Select Language**: **[English Catalog](en/README.md)** | **[한국어 카탈로그](ko/README.md)**

This directory documents all reproducible multi-cloud deployment use cases backed by [`scripts/usecases/`](../../scripts/usecases/) and automated through **CB-Tumblebug** (Remote Command API, dynamic `$$Func(...)` variables, Infra Templates) and **CB-MapUI** (Predefined Script Categories, App Readiness port/disk checks, and real-time SSE streaming).

---

## ⭐ Featured Use Case

- **Hermes Agent Multi-Cloud PoC** — [English](en/hermes-agent.md) | [한국어](ko/hermes-agent.md)
  - Reproducible, self-hosted deployment of autonomous agentic AI workloads (**Nous Research Hermes Agent + vLLM / KServe + Gateway/Dashboard/nginx + Discord/ntfy/Tavily + pre-seeded DevOps skills**) across multiple cloud providers via [`scripts/usecases/llm/deployHermesAgent.sh`](../../scripts/usecases/llm/deployHermesAgent.sh).

---

## 📚 Complete Use Case Matrix

| Domain | Use Case | Scripts Directory | English | 한국어 |
|---|---|---|---|---|
| **Agentic AI & LLMs** | **Hermes Agent Multi-Cloud PoC** | `scripts/usecases/llm/deployHermesAgent.sh` | [EN](en/hermes-agent.md) | [KO](ko/hermes-agent.md) |
| **Agentic AI & LLMs** | **Multi-Cloud LLM Serving (vLLM, Ollama, Open WebUI)** | `scripts/usecases/llm/` | [EN](en/llm-serving.md) | [KO](ko/llm-serving.md) |
| **Agentic AI & LLMs** | **Heterogeneous GPU LLM Benchmarking & Telemetry** | `scripts/usecases/llm/telemetry/` | [EN](en/llm-benchmark-telemetry.md) | [KO](ko/llm-benchmark-telemetry.md) |
| **Agentic AI & LLMs** | **Distributed LLM Inference (`llm-d`)** | `scripts/usecases/llm/deploy-llm-d.sh` | [EN](en/llm-distributed-inference-llmd.md) | [KO](ko/llm-distributed-inference-llmd.md) |
| **Kubernetes & Cloud-Native AI** | **Multi-Cloud Kubernetes Cluster & Networking** | `scripts/usecases/k8s/` | [EN](en/kubernetes-multicloud-cluster.md) | [KO](ko/kubernetes-multicloud-cluster.md) |
| **Kubernetes & Cloud-Native AI** | **KServe AI & LLM Model Serving** | `scripts/usecases/kserve/` | [EN](en/kserve-model-serving.md) | [KO](ko/kserve-model-serving.md) |
| **Kubernetes & Cloud-Native AI** | **Federated MCP & Model Registry (`agentgateway`)** | `scripts/usecases/mcp/` | [EN](en/mcp-agentgateway.md) | [KO](ko/mcp-agentgateway.md) |
| **Distributed Systems & Clouds** | **Multi-Cloud Ray Distributed Computing** | `scripts/usecases/ray/` | [EN](en/ray-distributed-computing.md) | [KO](ko/ray-distributed-computing.md) |
| **Distributed Systems & Clouds** | **Nested OpenStack Clouds & Dynamic CSP Registration** | `scripts/usecases/openstack/` | [EN](en/openstack-nested-cloud.md) | [KO](ko/openstack-nested-cloud.md) |
| **Distributed Systems & Clouds** | **Multi-Cloud Ceph Distributed Storage** | `scripts/usecases/ceph/` | [EN](en/ceph-distributed-storage.md) | [KO](ko/ceph-distributed-storage.md) |
| **Observability** | **Elastic Stack (ELK + Filebeat) Logging** | `scripts/usecases/elastic-stack/` | [EN](en/elastic-stack-logging.md) | [KO](ko/elastic-stack-logging.md) |
| **Observability** | **Weave Scope Live Topology Visualization** | `scripts/usecases/weavescope/` | [EN](en/weavescope-topology-monitoring.md) | [KO](ko/weavescope-topology-monitoring.md) |
| **Real-Time & Web Apps** | **Jitsi Meet Self-Hosted Video Conferencing** | `scripts/usecases/jitsi/` | [EN](en/jitsi-video-conferencing.md) | [KO](ko/jitsi-video-conferencing.md) |
| **Real-Time & Web Apps** | **Nginx Multi-Cloud Web & Static App Hosting** | `scripts/usecases/nginx/` | [EN](en/nginx-web-hosting.md) | [KO](ko/nginx-web-hosting.md) |
| **Real-Time & Web Apps** | **Xonotic Multi-Cloud FPS Game Server** | `scripts/usecases/xonotic/` | [EN](en/xonotic-game-server.md) | [KO](ko/xonotic-game-server.md) |

---

## 🔗 Related Documentation

- [CB-Tumblebug Feature Guides](../feature_guide/README.md) ([한국어](../feature_guide/ko/README.md))
- [Remote Command Execution & File Transfer](../feature_guide/remote-command-and-file-transfer.md)
- [Infra Provisioning & `postScript`](../feature_guide/infra-provisioning.md)
- [Resource Template Management](../feature_guide/resource-template-management.md)
