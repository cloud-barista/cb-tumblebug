# CB-Tumblebug Multi-Cloud Use Cases (English)

> 🌐 **Language**: **English** | [한국어](../ko/README.md) · [⬆️ Use Case Root](../README.md)

This catalog documents every reproducible workload in [`scripts/usecases/`](../../../scripts/usecases/), explaining **what** each use case is, **why** it matters in a multi-cloud architecture, and **how** to deploy and operate it via **CB-MapUI**, the **CB-Tumblebug REST API**, or direct **SSH**.

---

## 📚 Use Case Catalog

### 🤖 Agentic AI & Large Language Models

| Use Case | Description | Script Source | CB-MapUI Category |
|---|---|---|---|
| **[⭐ Hermes Agent Multi-Cloud PoC](hermes-agent.md)** | Reproducible self-hosted autonomous AI agent (**Nous Research Hermes Agent** + vLLM or KServe + Gateway/Dashboard/nginx + Discord/ntfy/Tavily + pre-seeded DevOps skills). | `scripts/usecases/llm/deployHermesAgent.sh` | `🤖 LLM (vLLM)` / `🚀 KServe` |
| **[⭐ Multi-Cloud LLM Serving](llm-serving.md)** | Unified NVIDIA CUDA & AMD ROCm GPU drivers, vLLM & Ollama multi-model serving, Open WebUI aggregation, Netdata live monitoring, and legacy FastAPI server. | `scripts/usecases/llm/` | `🤖 LLM (vLLM)`, `🤖 LLM (Ollama)` |
| **[⭐ Heterogeneous GPU LLM Benchmarking & Telemetry](llm-benchmark-telemetry.md)** | Automated cross-cloud GPU benchmarking (`GuideLLM >= 0.7`), single-port Telegraf telemetry gateway (`DCGM`/`ROCm` + `vLLM` + `Node Exporter`), Prometheus/Grafana, CSV export, and plotting suite. | `scripts/usecases/llm/telemetry/`, `benchmark_results/` | `📊 LLM Benchmark` |
| **[⭐ Distributed LLM Inference (`llm-d`)](llm-distributed-inference-llmd.md)** | Kubernetes-native KV-cache-aware LLM routing via Gateway API Inference Extension (`InferencePool`/EPP), Istio/kgateway, LeaderWorkerSet, and multi-replica vLLM. | `scripts/usecases/llm/deploy-llm-d.sh` | `☸️ Kubernetes` (`1-alt`, `10–13`) |

### ☸️ Kubernetes & Cloud-Native AI Platforms

| Use Case | Description | Script Source | CB-MapUI Category |
|---|---|---|---|
| **[Multi-Cloud Kubernetes Cluster & Networking](kubernetes-multicloud-cluster.md)** | Self-managed `kubeadm` clusters with Flannel or Cilium CNI, Hubble UI service map, cross-cloud WireGuard mesh VPN, GPU workers, and external NAT/SAN kubeconfig re-issuance. | `scripts/usecases/k8s/` | `☸️ Kubernetes`, `🌐 Network` |
| **[KServe AI & LLM Model Serving](kserve-model-serving.md)** | Lightweight KServe (`RawDeployment`) multi-LLM vLLM serving, GPU Time-Slicing & NVIDIA MIG partitioning, auto-discovering Open WebUI, DCGM/vLLM Grafana monitoring, private registry, and A/B/C serving examples. | `scripts/usecases/kserve/` | `🚀 KServe (LLM Serving)` |
| **[Federated MCP & Model Registry (`agentgateway`)](mcp-agentgateway.md)** | AI-operated Hugging Face-style model catalog backed by governed write/read-only FastMCP adapters, optional KServe live adapter, and `agentgateway` per-consumer route views. | `scripts/usecases/mcp/` | `🔌 MCP (agentgateway)` |

### ☁️ Distributed Computing, Storage & Nested Clouds

| Use Case | Description | Script Source | CB-MapUI Category |
|---|---|---|---|
| **[Multi-Cloud Ray Distributed Computing](ray-distributed-computing.md)** | Distributed Python/ML cluster (`Ray Head` + Dashboard + embedded Prometheus/Grafana + multi-cloud `Ray Workers`). | `scripts/usecases/ray/` | `🔬 ML (Ray)` |
| **[Nested OpenStack Clouds & Dynamic CSP Registration](openstack-nested-cloud.md)** | Self-hosted OpenStack `2025.2` (DevStack or persistent Docker Kolla-Ansible) on bare-metal cloud VMs with zero-restart runtime CSP registration back into CB-Tumblebug. | `scripts/usecases/openstack/` | `☁️ OpenStack (Kolla-Ansible)`, `☁️ OpenStack (DevStack)` |
| **[Multi-Cloud Ceph Distributed Storage](ceph-distributed-storage.md)** | Containerized Ceph Reef (`18.2.0`) storage cluster via `cephadm` with HTTPS Dashboard (`:8443`) and interactive Flask RADOS demo app. | `scripts/usecases/ceph/` | *(Custom Remote Command / API)* |

### 📊 Observability, Real-Time & Web Applications

| Use Case | Description | Script Source | CB-MapUI Category |
|---|---|---|---|
| **[Elastic Stack (ELK + Filebeat) Logging](elastic-stack-logging.md)** | Full-lifecycle centralized Elasticsearch/Logstash/Kibana `8.3.0` server and cross-cloud Filebeat log shippers (`.deb` & `.rpm`). | `scripts/usecases/elastic-stack/` | *(App Lifecycle / Custom Command)* |
| **[Weave Scope Live Topology Visualization](weavescope-topology-monitoring.md)** | Real-time host/container/pod topology graph in both Multi-Cloud VM Mesh (`:4040`) and self-contained Kubernetes `containerd` (`:30040`) modes. | `scripts/usecases/weavescope/` | `📊 Monitoring`, `☸️ Kubernetes` |
| **[Jitsi Meet Self-Hosted Video Conferencing](jitsi-video-conferencing.md)** | Production-tuned WebRTC conferencing with automated Let's Encrypt TLS, 1080p AV1/VP9 video, 100 MB UDP kernel buffers, and large-meeting OS limits. | `scripts/usecases/jitsi/` | `🔧 Utility` |
| **[Nginx Multi-Cloud Web & Static App Hosting](nginx-web-hosting.md)** | Host-IP geo-location web landing pages for Route53/NLB verification plus automated archive extraction and sample HTML5 Game Center. | `scripts/usecases/nginx/` | `🔧 Utility` |
| **[Xonotic Multi-Cloud FPS Game Server](xonotic-game-server.md)** | Dedicated `systemd` arena FPS game server with configurable AI bots for latency-sensitive regional placement demos. | `scripts/usecases/xonotic/` | `🎮 Game` |

---

## ⚙️ How Cloud-Barista Automates These Use Cases

Rather than running brittle, hand-edited SSH scripts VM by VM, Cloud-Barista layers four mechanisms that make every use case reproducible across any cloud provider:

### 1. CB-MapUI Remote Command Composer (`http://localhost:1324`)

When you select an Infra in **CB-MapUI** and open **Remote Command**:
- **Guided Categories & Ordered Steps**: Every major use case appears as a numbered workflow tab (e.g., `🤖 LLM (vLLM)`, `📊 LLM Benchmark`, `☸️ Kubernetes`, `🚀 KServe`, `🔌 MCP`, `☁️ OpenStack`).
- **Automatic Label Targeting**: Selecting a step automatically sets the right `labelSelector` (such as `accelerator=gpu`, `role=control`, `role=node`, `role=observability`, `role=head`, `role=worker`) so commands hit only the intended nodes in parallel.
- **Consolidated Parameter Form & Secret Masking**: `<PLACEHOLDER>` variables in scripts are auto-detected into clean form inputs with VRAM-grouped model presets (24 GB / 48 GB / 80 GB) and masked password fields for tokens (`HF_TOKEN`, `DISCORD_TOKEN`, `TAVILY_API_KEY`, `HERMES_API_KEY`).
- **App Readiness Check (Security Group & Disk)**: Before execution, CB-MapUI inspects the target Infra's Security Group rules and root disk sizes against each application's requirements (`SCRIPT_APP_REQUIREMENTS`) and provides a one-click **Open Required Ports** action (with a **My IP `/32`** restriction toggle for unauthenticated UIs).
- **Real-Time SSE Streaming & Clickable Outputs**: Async execution streams stdout/stderr per node live over Server-Sent Events and turns script markers (`$$ENDPOINT[Label](url)`, `$$FILEPATH[Label](path)`, `$$CREDENTIAL[...]`, `$$CMD[...]`) into clickable buttons.

### 2. CB-Tumblebug Dynamic Built-in Functions (`$$Func(...)`)

CB-Tumblebug evaluates built-in template functions *before* dispatching commands over Bastion SSH, eliminating hardcoded IP addresses across clouds:

| Built-in Function | What It Resolves | Common Use Case Example |
|---|---|---|
| `$$Func(GetPublicIP(target=this, prefix=..., postfix=...))` | Current (or named `<infra>.<node>`) node's Public IP | Open WebUI / Dashboard URLs, Ray Head IP, Nginx landing page |
| `$$Func(GetPublicIPs(label='accelerator=gpu', separator=..., prefix=..., postfix=...))` | List of Public IPs matching a label selector | Auto-wiring all GPU VMs into Open WebUI, Prometheus, and GuideLLM |
| `$$Func(GetPrivateIPs(separator=...))` | List of Private IPs across the Infra | Cross-cloud NAT & Weave Scope mesh |
| `$$Func(GetNodeIds(label='accelerator=gpu', separator=' '))` | Matching Node IDs in the same order as `GetPublicIPs` | Labeling GuideLLM benchmark CSVs by cloud/GPU node name |
| `$$Func(AssignTask(task='m1, m2, m3'))` | Assigns a distinct item from a comma-separated list to each node | Pulling different Ollama models in parallel across multi-cloud GPUs |
| `$$Func(GetInfraId())` / `$$Func(GetNodeId())` | Current Infra ID / Node ID | Unique OpenStack CSP names (`openstack-<infra>-<node>`), Xonotic hostnames |
| `$$Func(GetLocationLatitude())` / `GetLocationLongitude()` / `GetLocationDisplay()` | Host node's geographic coordinates & region label | Plotting nested OpenStack clouds at their exact global location on CB-MapUI |

### 3. Ready-to-Use Built-in Infra Templates (`init/templates/`)

Running `make init` pre-loads reusable Infra and Security Group templates in the `system` namespace that match these use cases directly:
- `infra-aws-gpu-simple` — Quick AWS NVIDIA L4 + L40S GPU Infra (`accelerator=gpu`)
- `infra-usecase-llm-bench` — Multi-CSP heterogeneous GPU benchmark Infra (Alibaba A10/L20, AWS L4/L40S, Azure AMD V710, GCP L4 + `role=observability` manager)
- `infra-usecase-k8s-ai` — K8s + KServe / MCP AI cluster (`role=control`, `accelerator=gpu,role=node`, `role=node`)
- `infra-usecase-llm-d-high` — High-VRAM GPU K8s cluster for `llm-d`
- `infra-usecase-multi-openstack-base` — 9-region global AWS `m5.metal` bare-metal Infra for nested OpenStack clouds
- `infra-usecase-aws-ap-northeast-2-web` + `sg-usecase-web` — Minimal web hosting demo Infra
