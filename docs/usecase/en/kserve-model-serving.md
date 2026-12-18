# KServe AI & LLM Model Serving on Kubernetes

> 🌐 **Language**: **English** | [한국어](../ko/kserve-model-serving.md) · [📚 All Use Cases](README.md)

**Deploy a lightweight, Knative/Istio-free KServe (`RawDeployment`) MLOps serving platform with multi-LLM vLLM endpoints, GPU Time-Slicing & MIG partitioning, Open WebUI auto-discovery, DCGM/vLLM Grafana monitoring, in-cluster private container registry, and hands-on A/B/C serving-method demos.**

- **Scripts Directory**: [`scripts/usecases/kserve/`](../../../scripts/usecases/kserve/) & [`scripts/usecases/kserve/examples/`](../../../scripts/usecases/kserve/examples/)
- **CB-MapUI Category**: `🚀 KServe (LLM Serving)` (15 guided steps + optional GPU sharing, Hermes Agent, Registry & Examples)
- **Built-in Infra Template**: `infra-usecase-k8s-ai`

---

## Overview

**[KServe](https://kserve.github.io/website/)** is the standard Kubernetes serving framework for both classical ML (scikit-learn, XGBoost, LightGBM, ONNX, PyTorch, TensorFlow) and Generative AI / LLM workloads (`InferenceService` CRD with Hugging Face / vLLM runtimes).

This CB-Tumblebug use case deploys **KServe `v0.19.0` in `RawDeployment` mode** — deliberately eliminating heavy Knative/Istio control-plane overhead while preserving standard `InferenceService` APIs. On top of it, the scripts deliver:
- **Multi-Model vLLM Serving** with auto-detected tool parsers, `deploymentStrategy: Recreate` (preventing single-GPU RollingUpdate deadlocks), and per-model NodePort APIs (`30800`, `30801`, ...).
- **GPU Sharing & Isolation**: Software **GPU Time-Slicing** (for L4/L40S/A10 with `--gpu-mem-util`) and hardware-isolated **NVIDIA MIG Partitioning** (for A100/H100 via GPU Operator `mig-manager`).
- **Auto-Discovering Open WebUI** (`:30080`) that connects to *all* deployed Hugging Face `InferenceService` instances automatically.
- **Full GPU & LLM Monitoring** (`kube-prometheus-stack` with DCGM + vLLM Grafana dashboards on `:30300`).
- **Hermes Agent Integration** (connecting [Hermes Agent](hermes-agent.md) in `hermes-only` mode to KServe's `:30800/openai/v1` endpoint).
- **A/B/C Non-LLM Serving Comparison Demos** (`examples/`): Serving the exact same scikit-learn handwritten-digit model via **(A) KServe standard runtime (zero image build)**, **(B) KServe custom image via in-cluster private registry (`:30500`)**, and **(C) plain Kubernetes Deployment + FastAPI**.

### Why This Use Case Matters

1. **Production MLOps Without Heavy Service Mesh Bloat**: `RawDeployment` mode lets teams run standardized `InferenceService` manifests on any CB-Tumblebug Kubernetes cluster in minutes, without maintaining Knative Serving or Istio.
2. **Maximizing Expensive Multi-Cloud GPU Utilization**: Instead of wasting a 48 GB L40S or 80 GB A100/H100 on a single 7B model, operators can enable Time-Slicing (`config-gpu-timeslicing.sh`) or MIG (`config-gpu-mig.sh`) per node on mixed-GPU clusters and co-host multiple LLMs cleanly.
3. **Educational & Architectural Clarity (Methods A vs. B vs. C)**: Demonstrates side-by-side when standard KServe runtimes eliminate container build pipelines versus when custom containers or plain Deployments make sense — directly tying into the **[MCP + agentgateway](mcp-agentgateway.md)** model registry demo.

---

## Architecture

```mermaid
flowchart TB
    Users["Users (Browser / API / Hermes Agent)"]
    Users -->|"Open WebUI :30080"| WebUI
    Users -->|"OpenAI API :30800 / :30801"| ISVC1
    Users -->|"Grafana :30300"| Grafana

    subgraph K8s["CB-Tumblebug K8s Cluster (KServe RawDeployment)"]
        subgraph Stack["Platform Components"]
            SC["local-path StorageClass"]
            GPUOp["NVIDIA GPU Operator<br/>(driver.enabled=false, mig.strategy=single)"]
            CM["cert-manager v1.16.2"]
            KS["KServe v0.19.0 Controller"]
            Reg["Optional Private Registry :30500<br/>(vNet-internal only)"]
        end

        subgraph Serving["InferenceServices & Apps"]
            ISVC1["InferenceService: llm (vLLM)<br/>NodePort :30800 (/openai/v1)"]
            ISVC2["InferenceService: llm2 (vLLM)<br/>NodePort :30801 (/openai/v1)"]
            WebUI["Open WebUI Deployment<br/>(auto-discovers all HF ISVCs)"]
            Ex["Optional A/B/C ML Examples<br/>(sklearn / custom / plain)"]
        end

        subgraph Obs["Monitoring (namespace: monitoring)"]
            Prom["Prometheus<br/>(DCGM + KServe ServiceMonitors)"]
            Grafana["Grafana :30300<br/>(DCGM & vLLM Dashboards)"]
            Prom --> Grafana
        end
    end

    WebUI --> ISVC1
    WebUI --> ISVC2
    Prom -->|"Scrape :9400 / :8080/metrics"| GPUOp
    Prom --> ISVC1
```

---

## Prerequisites & Infrastructure Setup

- **Cluster**: Self-managed K8s cluster via [Multi-Cloud Kubernetes](kubernetes-multicloud-cluster.md) (built-in template: `infra-usecase-k8s-ai`).
- **GPU Workers**: NVIDIA driver pre-installed (GPU-ready image such as Azure `ubuntu-hpc`, or `installGpuDriver.sh` + reboot); ≥ 24 GB VRAM (L4/A10G) for 7B–8B models, ≥ 100 GB root disk.
- **Required Inbound Security Group Ports**:

| Port | Protocol | Service | Notes |
|---|---|---|---|
| `30800` *(+30801...)* | TCP | KServe vLLM OpenAI API (`<VLLM_NODEPORT>`) | Unique port per served LLM |
| `30080` | TCP | Open WebUI (KServe) | Chat UI |
| `30300` | TCP | Grafana Monitoring *(optional)* | Login `admin` / `admin` |
| `9120` | TCP | Hermes Agent Dashboard *(optional)* | Restrict CIDR to My IP (`/32`) |
| `30500` | *(keep CLOSED)* | In-Cluster Private Registry | vNet-internal pulls only — **do not open externally** |

---

## How to Run

### Method 1: Automated Workflow via CB-MapUI (Recommended)

In CB-MapUI **Remote Command**, select category **`🚀 KServe (LLM Serving)`**:

| Step | CB-MapUI Preset | Target Label | Purpose |
|---|---|---|---|
| **1–4** | `Deploy Control Plane` → `Get Join Command` → *(opt GPU Driver)* → `Deploy Worker` → `Check Cluster Status` | `role=control` / `role=node` | Builds the base K8s cluster. |
| **5** | `5. Deploy KServe Stack` | `role=control` | Runs `deploy-kserve-stack.sh` (local-path StorageClass, Helm, GPU Operator, cert-manager, KServe RawDeployment). |
| **5-opt** | `Enable GPU Time-Slicing` or `Enable MIG Partitioning` | `role=control` | Optional: share one L40S/L4 across `<GPU_TIMESLICE_REPLICAS>` pods, or hardware-partition A100/H100 via `<MIG_PROFILE>` (`all-3g.40gb`, `all-2g.20gb`, `all-1g.10gb`). |
| **6** | `6. Serve LLM Model` | `role=control` | Runs `serve-vllm-model.sh` (`<VLLM_MODEL>`, `<VLLM_ISVC_NAME>`, `<VLLM_NODEPORT>`, `<VLLM_CTX_LEN>`, `<VLLM_GPU_UTIL>`, `<VLLM_TARGET_NODE>`). Repeat with `llm2`/`30801` to add more models! |
| **7** | `7. Check Serving Status` | `role=control` | Prints `InferenceServices`, predictor pods, GPU allocations, external `/openai/v1` URLs, and log tail. |
| **8** | `8. Install Open WebUI (KServe)` | `role=control` | Deploys Open WebUI on `:30080` auto-wired to every deployed LLM (re-run after adding `llm2`). |
| **9** *(opt)* | `9. Deploy Hermes Agent (uses KServe endpoint)` | `role=control` | Runs `deployHermesAgent.sh --mode hermes-only --vllm-base-url http://localhost:30800/openai/v1`. |
| **10–14** *(opt)* | `Example A (sklearn)` / `Example C (plain)` / `Private Registry` / `Registry Access (ALL nodes)` / `Example B (custom build)` | `role=control` *(13: all nodes)* | Hands-on A/B/C serving-method comparison (CPU-only). |
| **15** *(opt)* | `15. Deploy Monitoring` | `role=control` | Deploys `kube-prometheus-stack` with DCGM & vLLM Grafana dashboards on `:30300`. |

### Method 2: CB-Tumblebug REST API & Direct Control-Plane Execution

```bash
# Run on K8s Control Plane (via SSH or POST /ns/{nsId}/cmd/infra/{infraId}?labelSelector=role=control)

# 1. Deploy KServe stack
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/kserve/deploy-kserve-stack.sh | bash

# 2. (Optional) Enable GPU time-slicing (2 models per GPU)
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/kserve/config-gpu-timeslicing.sh | bash -s -- --replicas 2

# 3. Serve two LLMs on one time-sliced 48 GB GPU
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/kserve/serve-vllm-model.sh -o /tmp/serve.sh
bash /tmp/serve.sh --model Qwen/Qwen2.5-14B-Instruct --name llm  --nodeport 30800 --gpu-mem-util 0.45
bash /tmp/serve.sh --model Qwen/Qwen2.5-7B-Instruct  --name llm2 --nodeport 30801 --gpu-mem-util 0.45

# 4. Deploy auto-discovering Open WebUI & Grafana Monitoring
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/kserve/deploy-open-webui-kserve.sh | bash -s -- --nodeport 30080
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/kserve/deploy-monitoring.sh | bash
```

---

## Script Reference

| Script | Role | Key Options |
|---|---|---|
| [`deploy-kserve-stack.sh`](../../../scripts/usecases/kserve/deploy-kserve-stack.sh) | Installs `local-path` StorageClass, Helm, NVIDIA GPU Operator (`driver.enabled=false`, `mig.strategy=single`), cert-manager `v1.16.2`, and KServe `v0.19.0` (`RawDeployment`). | *(none)* |
| [`serve-vllm-model.sh`](../../../scripts/usecases/kserve/serve-vllm-model.sh) | Creates/updates a KServe `InferenceService` (vLLM backend) and optional external NodePort Service (`<name>-api`). | `-m/--model`, `-n/--name`, `--served-name`, `--hf-token`, `--ctx-len`, `--tool-parser`, `--nodeport`, `--gpu`, `--gpu-mem-util`, `--node`, `--memory` |
| [`config-gpu-timeslicing.sh`](../../../scripts/usecases/kserve/config-gpu-timeslicing.sh) | Configures NVIDIA GPU Operator device-plugin time-slicing cluster-wide or per node. | `--replicas N`, `--node NAME`, `--disable` |
| [`config-gpu-mig.sh`](../../../scripts/usecases/kserve/config-gpu-mig.sh) | Applies hardware-isolated MIG profiles on A100/H100 nodes via `nvidia-mig-manager`. | `--profile P` (`all-3g.40gb`, `all-2g.20gb`, `all-1g.10gb`, `all-disabled`), `--node NAME`, `--disable` |
| [`deploy-open-webui-kserve.sh`](../../../scripts/usecases/kserve/deploy-open-webui-kserve.sh) | Deploys Open WebUI with PVC auto-connected to all Hugging Face KServe `InferenceServices`. | `-n/--name`, `--backend-url`, `--nodeport` (`30080`) |
| [`deploy-monitoring.sh`](../../../scripts/usecases/kserve/deploy-monitoring.sh) | Installs `kube-prometheus-stack`, DCGM & KServe `ServiceMonitors`, and official DCGM + vLLM Grafana dashboards. | `--nodeport` (`30300`), `--password` (`admin`) |
| [`deploy-private-registry.sh`](../../../scripts/usecases/kserve/deploy-private-registry.sh) & [`config-registry-access.sh`](../../../scripts/usecases/kserve/config-registry-access.sh) | Deploys in-cluster HTTP registry (`:30500`) and configures `containerd` on all cluster nodes to pull from it. | *(none)* |
| [`examples/`](../../../scripts/usecases/kserve/examples/) (`a-sklearn-isvc.sh`, `build-serve-custom-model.sh`, `c-plain-deployment.sh`) | Three side-by-side serving method demos (A: zero-code KServe runtime, B: custom KServe container, C: plain FastAPI Deployment). | *(none)* |

---

## Verification & Troubleshooting

```bash
kubectl get isvc
kubectl get pods -l serving.kserve.io/inferenceservice -o wide
curl -s http://<CONTROL_PLANE_IP>:30800/openai/v1/models | jq .
```

- **"Does not recognize this architecture" in predictor logs**: KServe `v0.19` bundles a fixed vLLM runtime version — stick to established model families (`Qwen2.5`, `Llama-3.x`, `Mistral`, `Phi-4`) compatible with the bundled runtime.
- **Time-sliced models OOM**: Time-slicing does **not** partition VRAM. Always pass `--gpu-mem-util` (e.g., `0.45` for 2 models on 1 GPU) to `serve-vllm-model.sh`. On A100/H100, prefer MIG (`config-gpu-mig.sh`) for hardware VRAM isolation.
- **MIG profile resets running pods**: Applying a MIG profile resets the GPU — wait 1–3 minutes for `nvidia.com/mig.config.state=success`.
