# Distributed LLM Inference on Kubernetes with llm-d

> 🌐 **Language**: **English** | [한국어](../ko/llm-distributed-inference-llmd.md) · [📚 All Use Cases](README.md)

**Deploy [llm-d](https://llm-d.ai/) — Kubernetes-native distributed LLM inference with prefix-cache-aware Endpoint Picker routing (Gateway API Inference Extension), Istio/kgateway, LeaderWorkerSet, and multi-replica vLLM — on CB-Tumblebug GPU clusters.**

- **Primary Scripts**: [`scripts/usecases/llm/deploy-llm-d.sh`](../../../scripts/usecases/llm/deploy-llm-d.sh) + [`scripts/usecases/k8s/k8s-control-plane-setup.sh`](../../../scripts/usecases/k8s/k8s-control-plane-setup.sh) (`--llm-d` mode)
- **CB-MapUI Category**: `☸️ Kubernetes` (steps `1-alt`, `4–7`, `9–13`)
- **Built-in Infra Template**: `infra-usecase-llm-d-high`

---

## Overview

**[llm-d](https://llm-d.ai/)** is a Kubernetes-native distributed LLM inference architecture built on top of **vLLM**, the **Kubernetes Gateway API Inference Extension** (`InferencePool` + Endpoint Picker / EPP), and **LeaderWorkerSet (LWS)**. Instead of naive round-robin load balancing across LLM pods, `llm-d` introduces inference-aware routing (KV-cache prefix awareness, queue depth, and disaggregated prefill/decode topologies) managed declaratively via Helmfile.

`deploy-llm-d.sh` automates the official `llm-d` `inference-scheduling` deployment (3 coordinated Helm charts: `llm-d-infra`, `inferencepool`, and `llm-d-modelservice`) with automatic prerequisite checks, Prometheus Operator CRD installation, model/replica/TP overrides, multi-vendor hardware selection (`cuda`, `amd`, `xpu`, `cpu`), and optional external NodePort gateway exposure (`:30080`).

### Why This Use Case Matters

1. **Inference-Aware Routing Beyond Basic Load Balancers**: Traditional HTTP load balancers cannot see KV-cache locality or pending token queues inside vLLM pods. `llm-d`'s EPP scheduler routes requests to the optimal replica, dramatically improving TTFT and GPU utilization at scale.
2. **Cloud-Portable High-Scale AI Serving**: Cloud-vendor managed inference stacks lock you into proprietary gateways and billing models. Running `llm-d` on a CB-Tumblebug-provisioned Kubernetes cluster gives you identical distributed serving semantics on AWS, Azure, GCP, or bare-metal OpenStack.
3. **One-Command Control Plane Prerequisites**: `k8s-control-plane-setup.sh --llm-d` pre-installs Gateway API CRDs (`v1.4.0`), Gateway API Inference Extension CRDs (`v1.3.0`), LeaderWorkerSet (`v0.7.0`), Istio Gateway, NVIDIA GPU Operator, `helm`, `helmfile`, and `yq` in a single non-interactive pass.

---

## Architecture

```mermaid
flowchart TB
    Client["External OpenAI API Client"] -->|"HTTP :30080 (NodePort)"| GW

    subgraph K8s["CB-Tumblebug Kubernetes Cluster (namespace: llm-d)"]
        GW["1. llm-d-infra<br/>Istio / kgateway Gateway"]
        EPP["2. inferencepool<br/>Gateway API Inference Extension<br/>Endpoint Picker (EPP)"]
        subgraph ModelSvc["3. llm-d-modelservice (vLLM Pods on GPU Workers)"]
            P1["Decode / Prefill Pod 1<br/>(vLLM + GPU)"]
            P2["Decode / Prefill Pod 2<br/>(vLLM + GPU)"]
        end
        GW <-->|"Route Decision (KV-Cache / Queue)"| EPP
        GW --> P1
        GW --> P2
    end
```

---

## Prerequisites & Infrastructure Setup

- **Built-in Infra Template**: `infra-usecase-llm-d-high` (`init/templates/infra-usecase-llm-d-high.json`) provisions a control-plane node (`role=control`) and an H100/high-VRAM GPU worker node (`accelerator=gpu,role=node`, 500 GB root disk).
- **Minimum Cluster Requirements**:
  - Kubernetes `1.29+` deployed with `k8s-control-plane-setup.sh --llm-d`
  - At least 1 GPU worker node (NVIDIA CUDA or AMD ROCm device plugin); use `--replicas 1 --tp 1` for single-GPU testing (upstream guide defaults to `Qwen/Qwen3-32B`, 8 replicas, TP=2).
  - Root disk `≥ 100 GB` on GPU workers.
- **Required Inbound Security Group Ports**:

| Port | Protocol | Service |
|---|---|---|
| `6443` | TCP | Kubernetes API Server (worker join & external `kubectl`) |
| `30080` | TCP | `llm-d` Gateway NodePort (`--nodeport 30080`) |

---

## How to Run

### Method 1: Automated Workflow via CB-MapUI (Recommended)

In CB-MapUI **Remote Command**, select category **`☸️ Kubernetes`** and run:

1. **`1-alt. Deploy Control Plane (llm-d)`** *(target: `role=control`)* — runs `k8s-control-plane-setup.sh --llm-d`.
2. **`2. Get Join Command`** *(target: `role=control`)* — copies the `kubeadm join ...` string.
3. **`4–6. GPU Driver Steps`** *(target: `accelerator=gpu`, skip if using GPU-ready image such as Azure `ubuntu-hpc`)*.
4. **`7. Deploy Worker & Join Cluster`** *(target: `role=node`)* — paste the join command into `<PASTE_JOIN_COMMAND_HERE>`.
5. **`9. Check GPU Operator Status`** *(target: `role=control`)* — wait until `nvidia.com/gpu` is allocatable on workers.
6. **`10. Check llm-d Prerequisites`** *(target: `role=control`)* — runs `deploy-llm-d.sh --check` to verify CRDs, Gateway, Helmfile, and GPUs.
7. **`11. Deploy llm-d with Model`** *(target: `role=control`)* — enter `<HF_TOKEN>` (if needed); executes `deploy-llm-d.sh --hf-token <HF_TOKEN> --replicas 1 --tp 1 --nodeport 30080 --model ...`.
8. **`12. Check llm-d Status`** *(target: `role=control`)* — inspects Helm releases, Pods, `InferencePool`, `Gateway`, Services, GPU allocations, and external endpoint URL.
9. *(Cleanup)* **`13. Uninstall llm-d`** — runs `deploy-llm-d.sh --uninstall`.

### Method 2: CB-Tumblebug REST API

```bash
export TB_ENDPOINT="http://localhost:1323/tumblebug"
export TB_AUTH="default:default"
export NS_ID="default"
export INFRA_ID="my-llmd-infra"

# 1. Deploy llm-d-ready K8s Control Plane
curl -sS -u "$TB_AUTH" -X POST \
  "${TB_ENDPOINT}/ns/${NS_ID}/cmd/infra/${INFRA_ID}?labelSelector=role=control&async=true" \
  -H "Content-Type: application/json" \
  -d '{"command":["curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/k8s/k8s-control-plane-setup.sh | bash -s -- --llm-d"]}'

# 2. After joining GPU worker(s), deploy llm-d (minimal 1-GPU profile)
curl -sS -u "$TB_AUTH" -X POST \
  "${TB_ENDPOINT}/ns/${NS_ID}/cmd/infra/${INFRA_ID}?labelSelector=role=control&async=true" \
  -H "Content-Type: application/json" \
  -d '{"command":["curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/llm/deploy-llm-d.sh | bash -s -- --model Qwen/Qwen3-8B --replicas 1 --tp 1 --nodeport 30080"]}'
```

### Method 3: Direct Execution on Control Plane (SSH)

```bash
# Verify prerequisites first
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/llm/deploy-llm-d.sh | bash -s -- --check

# Deploy 1-GPU instance exposed on NodePort 30080
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/llm/deploy-llm-d.sh | bash -s -- \
  --model Qwen/Qwen3-8B \
  --replicas 1 \
  --tp 1 \
  --cpu 8 \
  --memory 32Gi \
  --nodeport 30080

# Uninstall when finished
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/llm/deploy-llm-d.sh | bash -s -- --uninstall
```

---

## Script Options Reference (`deploy-llm-d.sh`)

| Flag | Default | Description |
|---|---|---|
| `-m, --model MODEL` | `Qwen/Qwen3-32B` (from guide) | Override the Hugging Face model served by `llm-d-modelservice`. |
| `-r, --replicas N` | `8` (from guide) | Override decode replica count (use `1` on single-GPU setups). |
| `--tp, --tensor-parallel N` | `2` (from guide) | Override tensor parallelism per replica (use `1` for 1 GPU). |
| `-n, --namespace NS` | `llm-d` | Target Kubernetes namespace. |
| `-v, --version VER` | `main` | Git branch or release tag of the upstream `llm-d` repository. |
| `--hf-token TOKEN` | *(empty)* | Creates secret `llm-d-hf-token` for gated model downloads. |
| `--gateway PROVIDER` | `istio` | Gateway implementation: `istio`, `kgateway`, `gke`, `digitalocean`. |
| `--hardware HW` | `cuda` | Accelerator backend: `cuda`, `amd`, `xpu`, `cpu`, `hpu`, `tpu`. |
| `--guide GUIDE` | `inference-scheduling` | Upstream `llm-d` deployment guide folder. |
| `--cpu N` / `--memory SIZE` | `32` / `100Gi` (chart) | Override decode pod CPU/memory limits (essential for smaller cloud VMs!). |
| `--nodeport [PORT]` | *(ClusterIP)* | Expose the `llm-d` gateway service externally via NodePort (default `30080`). |
| `--check` / `--uninstall` | `false` | Run pre-flight validation only, or destroy all `llm-d` Helmfile releases. |

---

## Verification & Troubleshooting

```bash
# Inspect InferencePool, Gateway, and Pods
kubectl get pods,svc,inferencepool,gateway -n llm-d -o wide

# Test OpenAI-compatible inference through the llm-d Gateway
curl -s "http://<NODE_PUBLIC_IP>:30080/v1/models" | jq .
```

- **Decode pod stays `Pending` due to CPU or RAM**: Upstream chart defaults request `32` CPUs and `100Gi` RAM. Pass `--cpu 8 --memory 32Gi` (or match your worker VM's allocatable resources).
- **Missing `PodMonitor`/`ServiceMonitor` CRDs**: `deploy-llm-d.sh` detects and auto-installs lightweight Prometheus Operator CRDs (`v0.82.2`) if absent.
- **No GPU detected (`nvidia.com/gpu` is empty)**: Wait 3–5 minutes after joining the worker for NVIDIA GPU Operator pods in namespace `gpu-operator` to finish validating, and check `kubectl get pods -n gpu-operator`.
