# Multi-Cloud LLM Serving (vLLM, Ollama & Open WebUI)

> 🌐 **Language**: **English** | [한국어](../ko/llm-serving.md) · [📚 All Use Cases](README.md)

**Deploy GPU drivers, high-throughput vLLM or lightweight Ollama inference clusters, unified Open WebUI chat portals, and Netdata live monitoring across heterogeneous multi-cloud GPUs.**

- **Scripts Directory**: [`scripts/usecases/llm/`](../../../scripts/usecases/llm/)
- **Key Scripts**: `installGpuDriver.sh`, `installCudaDriver.sh`, `deployvLLM.sh`, `servevLLM.sh`, `deployOllama.sh`, `deployOpenWebUI.sh`, `deployNetdataMonitor.sh`, `llmServer.py` (`startServer.sh` / `statusServer.sh` / `stopServer.sh`)
- **CB-MapUI Categories**: `🤖 LLM (vLLM)` and `🤖 LLM (Ollama)`

---

## Overview

This use case turns a fleet of heterogeneous multi-cloud GPU VMs into a unified, self-hosted **Large Language Model (LLM) serving platform** orchestrated by CB-Tumblebug. It supports two primary inference engines — **vLLM** (production high-throughput OpenAI-compatible serving with PagedAttention, continuous batching, tensor parallelism, and automatic tool-call parsing) and **Ollama** (fast Q4-quantized multi-model serving) — fronted by a single **Open WebUI** portal that aggregates every GPU node across clouds automatically.

### Why This Use Case Matters

1. **Heterogeneous GPU Abstraction (NVIDIA & AMD ROCm)**
   `installGpuDriver.sh` and `deployvLLM.sh` auto-detect **NVIDIA CUDA** (including fractional/vGPU instances via `--vgpu` and NVSwitch/Fabric Manager for multi-GPU HGX systems) as well as **AMD ROCm** (matching pre-built ROCm vLLM wheels to the host `glibc` version).
2. **Parallel Multi-Cloud Model Distribution (`$$Func(AssignTask)` & `$$Func(GetPublicIPs)`)**
   With a single CB-Tumblebug remote command, you can assign a *different* LLM to each GPU node across AWS, Azure, GCP, Alibaba, and IBM (`AssignTask`), then automatically wire every GPU endpoint into one Open WebUI instance (`GetPublicIPs(label='accelerator=gpu')`) so users can chat with or compare models side-by-side in one browser tab.
3. **Resilient Across Cloud Regions & Images**
   - Automatically skips driver purge/reinstall on GPU-ready images (AWS DLAMI, GCP Deep Learning VM, Azure `ubuntu-hpc`).
   - Detects restricted regions where `huggingface.co` is unreachable (e.g., China regions) and transparently falls back to `hf-mirror.com` with `HF_HUB_DISABLE_XET=1`.
   - Fails fast on gated models missing `--hf-token`, auto-configures CUDA `nvcc` + `curand.h` for FlashInfer JIT compilation, and auto-detects the right `--tool-call-parser` (`hermes`, `llama3_json`, `mistral`, `phi4_mini_json`, etc.).

---

## Architecture

```mermaid
flowchart TB
    User["End Users (Web Browser / API Client)"]

    subgraph PortalNode["Portal / CPU Node (Optional or Shared)"]
        WebUI["Open WebUI Container<br/>:80/TCP"]
    end

    subgraph MultiCloudGPUs["Multi-Cloud GPU Nodes (label: accelerator=gpu)"]
        subgraph AWS["AWS (NVIDIA L4 / L40S)"]
            V1["vLLM :8000/v1<br/>or Ollama :3000"]
            N1["Netdata :19999"]
        end
        subgraph Azure["Azure (AMD V710 / NVIDIA H100)"]
            V2["vLLM (ROCm/CUDA) :8000/v1<br/>or Ollama :3000"]
            N2["Netdata :19999"]
        end
        subgraph GCP["GCP / Alibaba / IBM"]
            V3["vLLM :8000/v1<br/>or Ollama :3000"]
            N3["Netdata :19999"]
        end
    end

    User -->|"HTTP :80"| WebUI
    WebUI -->|"OPENAI_API_BASE_URLS or OLLAMA_BASE_URLS<br/>(auto-resolved via $$Func(GetPublicIPs))"| V1
    WebUI --> V2
    WebUI --> V3
    User -.->|"Direct OpenAI API :8000/v1"| V1
```

---

## Prerequisites & Infrastructure Setup

- **OS**: Ubuntu 22.04 LTS or 24.04 LTS
- **Node Labels**: Label GPU nodes with `accelerator=gpu` so CB-MapUI and `$$Func(GetPublicIPs(label='accelerator=gpu'))` discover them automatically.
- **Root Disk**: **≥ 100 GB** for vLLM (≥ 12 GB free before install, ~15–72 GB for model weights), **≥ 50 GB** for Ollama.
- **Built-in Infra Templates**: `infra-aws-gpu-simple` (AWS L4 + L40S) or `infra-usecase-llm-bench` (multi-CSP NVIDIA + AMD GPUs).
- **Required Inbound Security Group Ports**:

| Port | Protocol | Component | Notes |
|---|---|---|---|
| `8000` | TCP | **vLLM OpenAI API** | Required on GPU nodes for Open WebUI and API clients |
| `3000` | TCP | **Ollama REST API** | Required on GPU nodes when using Ollama (note: CB-Tumblebug binds Ollama to `:3000`) |
| `80` | TCP | **Open WebUI** | Required on the WebUI host node |
| `19999` | TCP | **Netdata Monitor** *(optional)* | Restrict CIDR to your IP (`/32`) |
| `5001` / `5000` | TCP | **Legacy `llmServer.py`** *(optional)* | Only for the legacy Flask/LangChain demo |

---

## How to Run

### Method 1: Automated Workflow via CB-MapUI (Recommended)

#### Path A: vLLM High-Performance Serving (`🤖 LLM (vLLM)`)

Open **Remote Command** for your GPU Infra and select category **`🤖 LLM (vLLM)`**:

| Step | CB-MapUI Script | Auto Target Label | Purpose & Key Parameters |
|---|---|---|---|
| **1** | `1. Install GPU Driver (auto-skips if active)` | `accelerator=gpu` | Runs `installGpuDriver.sh` (auto-detects NVIDIA/AMD; use `NvidiaVgpu` for fractional vGPU like AWS `g6f`). |
| **2** | `2. Reboot Node` *(optional)* | `accelerator=gpu` | Run only if a new kernel driver was installed. |
| **3** | `3. Check GPU Driver (NVIDIA/AMD)` | `accelerator=gpu` | Verifies `nvidia-smi` / `rocm-smi` and Fabric Manager on ≥4-GPU systems. |
| **4** | `4. Install vLLM` | `accelerator=gpu` | Runs `deployvLLM.sh` (Python 3.12 venv at `~/venv_vllm`, `uv`, CUDA/ROCm wheels, FlashInfer JIT headers). |
| **5** | `5. Serve LLM Model` | `accelerator=gpu` | Runs `servevLLM.sh` with VRAM-grouped `<VLLM_MODEL>` presets (24/48/80 GB), `<VLLM_HF_TOKEN>`, `<VLLM_GPU_UTIL>`, `<VLLM_CTX_LEN>`, and `<VLLM_TOOL_PARSER>`. |
| **6** | `6. Install Monitoring` *(optional)* | *(all/selected)* | Deploys Netdata live system monitor on `:19999`. |
| **7** | `7. Install Open WebUI (vLLM)` | *(single portal node)* | Runs `deployOpenWebUI.sh vllm` with all `accelerator=gpu` endpoints auto-injected via `$$Func(GetPublicIPs(...))`. |

#### Path B: Ollama Multi-Model Serving (`🤖 LLM (Ollama)`)

Select category **`🤖 LLM (Ollama)`** in **Remote Command**:

1. Steps **1–3**: GPU driver install/verify (same as vLLM).
2. Step **4**: `4. Install Ollama` — runs `deployOllama.sh` (installs Ollama and configures `OLLAMA_HOST=0.0.0.0:3000`).
3. Step **5**: `5. Pull LLM Model` — executes `OLLAMA_HOST=0.0.0.0:3000 ollama pull $$Func(AssignTask(task='<OLLAMA_MODELS>'))` with 4 VRAM-tiered presets (`3-4B`, `7-14B`, `22-32B`, `70B+`). Each GPU VM automatically pulls a distinct model from the comma-separated list!
4. Step **6** *(optional)*: `6. Install Monitoring` (Netdata).
5. Step **7**: `7. Install Open WebUI` — aggregates every GPU node's `:3000` endpoint into Open WebUI on port `80`.

> CB-MapUI's **App Readiness** bar automatically verifies Security Group ports (`8000`, `3000`, `80`, `19999`) and disk capacity before execution.

---

### Method 2: CB-Tumblebug REST API

```bash
export TB_ENDPOINT="http://localhost:1323/tumblebug"
export TB_AUTH="default:default"
export NS_ID="default"
export INFRA_ID="my-gpu-infra"

# 1. Install vLLM on all GPU nodes in parallel
curl -sS -u "$TB_AUTH" -X POST \
  "${TB_ENDPOINT}/ns/${NS_ID}/cmd/infra/${INFRA_ID}?labelSelector=accelerator=gpu&async=true" \
  -H "Content-Type: application/json" \
  -d '{"command":["curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/llm/deployvLLM.sh -o /tmp/deployvLLM.sh && bash /tmp/deployvLLM.sh"]}'

# 2. Serve a model with auto-detected tool parser
curl -sS -u "$TB_AUTH" -X POST \
  "${TB_ENDPOINT}/ns/${NS_ID}/cmd/infra/${INFRA_ID}?labelSelector=accelerator=gpu&async=true" \
  -H "Content-Type: application/json" \
  -d '{"command":["curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/llm/servevLLM.sh -o /tmp/servevLLM.sh && bash /tmp/servevLLM.sh --model Qwen/Qwen2.5-7B-Instruct"]}'

# 3. Deploy Open WebUI on a designated node connecting all GPU nodes automatically
curl -sS -u "$TB_AUTH" -X POST \
  "${TB_ENDPOINT}/ns/${NS_ID}/cmd/infra/${INFRA_ID}?nodeId=portal-1" \
  -H "Content-Type: application/json" \
  -d '{"command":["curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/llm/deployOpenWebUI.sh | bash -s -- vllm \"$$Func(GetPublicIPs(target=this, label='\''accelerator=gpu'\'', separator=;, prefix=http://, postfix=:8000/v1))\""]}'
```

---

### Method 3: Direct Execution on Target VM (SSH)

```bash
# GPU Driver (NVIDIA or AMD auto-detected; add --vgpu for fractional GPUs)
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/llm/installGpuDriver.sh -o /tmp/installGpuDriver.sh
bash /tmp/installGpuDriver.sh

# vLLM Install & Serve
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/llm/deployvLLM.sh -o /tmp/deployvLLM.sh
bash /tmp/deployvLLM.sh
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/llm/servevLLM.sh -o /tmp/servevLLM.sh
bash /tmp/servevLLM.sh --model Qwen/Qwen2.5-7B-Instruct --ctx-len 32768

# Or Ollama
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/llm/deployOllama.sh | sh
OLLAMA_HOST=0.0.0.0:3000 ollama pull qwen2.5:7b

# Open WebUI (vLLM or Ollama backend; multiple URLs separated by ';')
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/llm/deployOpenWebUI.sh | bash -s -- vllm "http://<GPU1_IP>:8000/v1;http://<GPU2_IP>:8000/v1"
```

---

## Script Inventory & Key Options

| Script | Purpose | Key Options |
|---|---|---|
| [`installGpuDriver.sh`](../../../scripts/usecases/llm/installGpuDriver.sh) | Unified NVIDIA CUDA & AMD ROCm driver + Container Toolkit installer (idempotent; auto-skips if active). | `--gpu nvidia\|amd`, `--vgpu`, `--force`, `--no-reboot`, `--with-toolkit`, `--driver-only`, `--cuda-version VER`, `--rocm-version VER` |
| [`installCudaDriver.sh`](../../../scripts/usecases/llm/installCudaDriver.sh) | NVIDIA-only driver + Container Toolkit installer (legacy subset of `installGpuDriver.sh`). | `--with-toolkit`, `--no-reboot`, `--driver-only` |
| [`deployvLLM.sh`](../../../scripts/usecases/llm/deployvLLM.sh) | Installs Python 3.12 venv (`~/venv_vllm`), `uv`, CUDA or glibc-matched ROCm vLLM wheels, `nvcc` + `curand.h` for FlashInfer, and Starlette routing patch. | `--hf-token TOKEN`, `--version VER` |
| [`servevLLM.sh`](../../../scripts/usecases/llm/servevLLM.sh) | Launches/replaces a background vLLM OpenAI server with fail-fast HF access check, auto-mirror fallback, multi-GPU TP, and auto tool-call parser. | `--model MODEL`, `--host`, `--port` (`8000`), `--hf-token`, `--gpu-util`, `--ctx-len`, `--tp`, `--tool-parser`, `--no-tools`, `--enforce-eager`, `--restart`, `--check-access` |
| [`deployOllama.sh`](../../../scripts/usecases/llm/deployOllama.sh) | Installs Ollama systemd service listening on `0.0.0.0:3000`. | *(none)* |
| [`deployOpenWebUI.sh`](../../../scripts/usecases/llm/deployOpenWebUI.sh) | Installs Docker and runs `ghcr.io/open-webui/open-webui:main` on port `80`. | `<ollama\|vllm\|openai> <url[;url2...]> [api_key]` |
| [`deployNetdataMonitor.sh`](../../../scripts/usecases/llm/deployNetdataMonitor.sh) | Installs Netdata real-time monitoring agent (`:19999`). | *(none)* |
| [`llmServer.py`](../../../scripts/usecases/llm/llmServer.py) + `startServer.sh` / `statusServer.sh` / `stopServer.sh` | Legacy Flask + Flasgger + LangChain vLLM REST demo (`:5000`/`:5001`, `/status`, `/query`). | `--ip`, `--port`, `--model`, `--token` |

---

## Verification & Troubleshooting

```bash
# Test vLLM OpenAI endpoint
curl -s http://<GPU_IP>:8000/v1/models | jq .
curl -s http://<GPU_IP>:8000/v1/chat/completions \
  -H "Content-Type: application/json" \
  -d '{"model":"Qwen/Qwen2.5-7B-Instruct","messages":[{"role":"user","content":"Hello from Cloud-Barista!"}]}' | jq .

# Check logs & services
tail -n 100 ~/vllm-serve.log
sudo systemctl status ollama netdata --no-pager
sudo docker logs --tail 50 open-webui
```

- **Open WebUI returns HTTP 400 about `tool_choice="auto"`**: `servevLLM.sh` enables `--enable-auto-tool-choice` with an auto-detected `--tool-call-parser` by default. If you passed `--no-tools`, remove it or specify `--tool-parser hermes` (Qwen) / `llama3_json` (Llama 3) / `mistral` (Mistral).
- **Fractional GPU instance (e.g., AWS `g6f`) fails with open kernel modules**: Re-run with `installGpuDriver.sh --vgpu` (CB-MapUI preset `NvidiaVgpu`) to force the proprietary kernel module.
- **Swapping models on a running GPU**: Simply re-run `servevLLM.sh --model <new-model>` — the script automatically cleans up previous `vllm` and orphaned `VLLM::EngineCore` processes to release VRAM cleanly.
