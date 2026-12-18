# Hermes Agent Multi-Cloud PoC

> 🌐 **Language**: **English** | [한국어](../ko/hermes-agent.md) · [📚 All Use Cases](README.md)

**Reproducible, self-hosted deployment of autonomous agentic AI workloads across multiple cloud providers using Cloud-Barista (CB-Tumblebug & CB-MapUI).**

- **Primary Script**: [`scripts/usecases/llm/deployHermesAgent.sh`](../../../scripts/usecases/llm/deployHermesAgent.sh)
- **Dependency Script**: [`scripts/usecases/llm/deployvLLM.sh`](../../../scripts/usecases/llm/deployvLLM.sh) (invoked automatically in `all` / `vllm-only` modes)
- **CB-MapUI Categories**: `🤖 LLM (vLLM) → Deploy Hermes Agent` (All-in-One GPU) and `🚀 KServe (LLM Serving) → 9. Deploy Hermes Agent` (Decoupled KServe mode)

---

## 📑 Table of Contents

1. [What Is Hermes Agent?](#what-is-hermes-agent)
2. [Why This Use Case Matters (Multi-Cloud PoC Significance)](#why-this-use-case-matters-multi-cloud-poc-significance)
3. [Deployment Topologies & Architecture](#deployment-topologies--architecture)
4. [What `deployHermesAgent.sh` Actually Does](#what-deployhermesagentsh-actually-does)
5. [Prerequisites & Resource Sizing](#prerequisites--resource-sizing)
6. [How to Run](#how-to-run)
   - [Method 1: Automated Deployment via CB-MapUI (Recommended)](#method-1-automated-deployment-via-cb-mapui-recommended)
   - [Method 2: CB-Tumblebug REST API](#method-2-cb-tumblebug-rest-api)
   - [Method 3: Direct Execution on a Target VM (SSH)](#method-3-direct-execution-on-a-target-vm-ssh)
7. [Script Options Reference](#script-options-reference)
8. [Pre-Seeded Skills, Memory, and External Integrations](#pre-seeded-skills-memory-and-external-integrations)
9. [Verification, Operations & Troubleshooting](#verification-operations--troubleshooting)

---

## What Is Hermes Agent?

**[Hermes Agent](https://github.com/NousResearch/hermes-agent)** is an open-source (MIT-licensed), self-improving autonomous AI agent runtime developed by **Nous Research**. Unlike stateless chat wrappers or single-IDE coding assistants, Hermes Agent is designed to run continuously as a persistent agent server that retains cross-session context, learns reusable operational procedures, and interacts with users across multiple channels.

### Core Capabilities of Hermes Agent

| Capability | Description |
|---|---|
| **Self-Improving Procedural Skills** | Abstracts multi-step tasks and lessons learned into Markdown-based reusable **Skills** (`~/.hermes/skills/**/SKILL.md`) that guide future agent runs. |
| **Persistent Cross-Session Memory** | Maintains long-term preferences, operational conventions, and experience in `~/.hermes/memories/MEMORY.md` and semantic memory stores across sessions and reboots. |
| **Multi-Platform Gateway (`hermes gateway`)** | Runs as a background daemon connecting the agent simultaneously to messaging platforms (Discord, Telegram, WhatsApp, native ntfy, etc.), scheduled cron jobs, and an OpenAI-compatible HTTP API server. |
| **Web Dashboard & TUI (`hermes dashboard`)** | Provides an interactive browser-based chat interface, session inspection, and runtime status views backed by WebSockets. |
| **Model-Agnostic OpenAI Backend** | Connects cleanly to self-hosted open-weights inference engines (**vLLM**, **KServe**, **Ollama**) as well as external providers, using native tool-calling parsers (`hermes`, `llama3_json`, `mistral`, etc.). |
| **Extensible Tool Ecosystem** | Supports shell execution, file operations, web search (e.g., Tavily), notifications (ntfy), cron scheduling, and MCP integrations without vendor lock-in. |

---

## Why This Use Case Matters (Multi-Cloud PoC Significance)

Deploying a production-like autonomous AI agent on self-hosted open-weights LLMs involves coordinating GPU drivers, Python/CUDA environments, high-throughput inference servers with tool-calling parsers, Node.js web builds, background daemons, reverse proxies with WebSocket support, secrets hygiene, and external messaging channels. Doing this manually across different cloud providers is slow, fragile, and difficult to reproduce.

This **Hermes Agent Multi-Cloud PoC** demonstrates how **Cloud-Barista (CB-Tumblebug + CB-MapUI)** solves real-world challenges of **sovereign, portable agentic AI**:

1. **Reproducible Agentic AI Across Any CSP**
   The same provisioning workflow and a single idempotent deployment script (`deployHermesAgent.sh`) stand up an identical, reboot-resilient Hermes Agent + vLLM stack on AWS, Azure, GCP, Alibaba Cloud, IBM Cloud, or on-premises OpenStack — turning a 15-step manual setup into a repeatable one-click operation.
2. **Overcoming GPU Scarcity & Vendor Lock-In**
   High-VRAM GPU instances (L4, L40S, A100, H100) frequently experience regional capacity shortages or steep price differences across clouds. With CB-Tumblebug's unified Infra model and spec recommendations, teams can provision GPU capacity wherever it is available or most cost-effective and deploy the exact same agent runtime immediately.
3. **Sovereign & Private Agent Execution**
   By pairing Hermes Agent with self-hosted **vLLM** (or **KServe**), prompts, tool outputs, memory, and internal skills never leave infrastructure you control — critical for enterprise R&D, regulated industries, and air-gapped or private-cloud environments.
4. **Flexible Colocated vs. Decoupled Architectures**
   Through `--mode all`, `--mode hermes-only`, and `--mode vllm-only`, the PoC validates both:
   - **All-in-One GPU Nodes** for rapid single-VM prototyping or edge deployments, and
   - **Decoupled Control/Inference Planes**, where lightweight CPU nodes host Hermes Agent while pointing to centralized GPU inference clusters (standalone vLLM or Kubernetes KServe) — even across cloud boundaries.
5. **Agent-Ready Day-2 Operations Out of the Box**
   Rather than stopping at "the binary runs," `deployHermesAgent.sh` ships reboot-safe `systemd` services, a WebSocket-safe `nginx` proxy, temporary non-persisted Hugging Face token handling, and **pre-seeded DevOps skills** (`notify-ntfy` and `checkllm`) so the agent can immediately notify operators and self-diagnose its own LLM backend.

---

## Deployment Topologies & Architecture

### Topology A: All-in-One GPU Node (`--mode all`, default)

Both the vLLM inference engine and the Hermes Agent runtime run on the same GPU VM (e.g., AWS `g6e.2xlarge`, Azure NC-series, GCP G2/A2, Alibaba GN8).

```mermaid
flowchart LR
    subgraph Client["Users & External Channels"]
        Browser["Web Browser"]
        Discord["Discord Channel"]
        APIUser["OpenAI API Client"]
        NtfySub["ntfy Subscriber"]
        Tavily["Tavily Web Search API"]
    end

    subgraph CloudVM["Multi-Cloud GPU Node (CB-Tumblebug Infra)"]
        Nginx["nginx Reverse Proxy<br/>:9120/TCP (WebSocket)"]
        Dash["hermes-dashboard.service<br/>127.0.0.1:9119 (Vite UI + TUI)"]
        GW["hermes-gateway.service<br/>:8642/TCP (API + Channels + Cron)"]
        Skills["~/.hermes/<br/>config.yaml, .env, MEMORY.md<br/>skills: notify-ntfy, checkllm"]
        VLLM["vllm.service<br/>:8000/TCP (/v1 + tool-call-parser)"]
        GPU["NVIDIA / AMD GPU"]
    end

    Browser -->|"HTTP / WS :9120"| Nginx
    Nginx -->|"proxy_pass :9119"| Dash
    Dash <--> GW
    Discord <-->|"Bot Gateway"| GW
    APIUser -->|"Bearer API_SERVER_KEY :8642/v1"| GW
    GW -->|"Push Alerts"| NtfySub
    GW <-->|"Web Search"| Tavily
    GW --- Skills
    GW -->|"http://127.0.0.1:8000/v1"| VLLM
    VLLM --> GPU
```

### Topology B: Decoupled Agent + External vLLM / KServe (`--mode hermes-only --skip-vllm`)

Hermes Agent runs on a lightweight CPU VM or Kubernetes control-plane node and sends inference requests to an existing remote vLLM node or an in-cluster KServe `InferenceService` (NodePort `30800`).

```mermaid
flowchart LR
    User["User (Browser / Discord / API)"] -->|"Port 9120 / 8642"| HermesNode

    subgraph HermesNode["CPU Node or K8s Control Plane (--mode hermes-only)"]
        Nginx2["nginx :9120"] --> Dash2["Hermes Dashboard :9119"]
        GW2["Hermes Gateway :8642"]
    end

    subgraph InferencePlane["Inference Plane (Same or Another Cloud)"]
        KServe["KServe InferenceService<br/>http://localhost:30800/openai/v1"]
        RemoteVLLM["Remote GPU VM vLLM<br/>http://&lt;GPU_IP&gt;:8000/v1"]
        Ollama["Optional Ollama Comparison<br/>http://&lt;OLLAMA_IP&gt;:3000/v1"]
    end

    GW2 -->|"--vllm-base-url"| KServe
    GW2 -.->|"or remote vLLM"| RemoteVLLM
    GW2 -.->|"--ollama-base-url"| Ollama
```

---

## What `deployHermesAgent.sh` Actually Does

The script executes a structured, timed pipeline with full logging to `/tmp/hermes-agent-deploy-<timestamp>.log` and `set -Eeuo pipefail` error trapping.

| Phase | Step | Key Actions & Engineering Details |
|---|---|---|
| **0. Setup** | Argument validation & secret hygiene | Resolves `--run-as-user` (default: `cb-user` in MapUI / `$SUDO_USER`). Synchronizes `HERMES_CONTEXT_LENGTH` with `--ctx-len` to avoid KV-cache/context mismatches. Auto-generates a strong `hermes-<uuid>` API key if omitted or shorter than 16 chars (meeting Hermes security hardening requirements). |
| **1. OS Base** | Install system dependencies | Installs `curl`, `jq`, `nginx`, `openssl`, `gnupg`, `python3-venv`, `python3-yaml`, `build-essential`, `cmake`, `ninja-build` (required for JIT kernels), `lsof`, `net-tools` via non-interactive `apt-get`. |
| **2. vLLM** *(unless `--skip-vllm`)* | Install vLLM | Downloads and runs [`deployvLLM.sh`](../../../scripts/usecases/llm/deployvLLM.sh) into `~<user>/venv_vllm` (supports optional `--vllm-version` pinning) and restores ownership to `--run-as-user`. |
| **3. Model Cache** *(optional)* | Pre-download gated Hugging Face model | If `--hf-token` or `--hf-token-file` is provided, checks disk space (warns if `< 80 GB` free for 30B FP8 + Xet temp files), runs up to 3 retries of `huggingface_hub.snapshot_download` with `HF_XET_HIGH_PERFORMANCE=1`, and **immediately clears the HF token from memory** so it is never persisted to systemd unit files or shell profiles. |
| **4. vLLM Service** | Configure & wait for `vllm.service` | Creates `/etc/systemd/system/vllm.service` with `--trust-remote-code`, `--max-model-len`, `--gpu-memory-utilization` (default `0.88`), `--max-num-batched-tokens` (`4096`), `--enable-auto-tool-choice`, and `--tool-call-parser hermes`. Polls `http://127.0.0.1:8000/v1/models` with **fail-fast log scanning** (detects CUDA OOM, disk full, missing `ninja`, or import errors immediately instead of waiting out the 1800 s timeout). |
| **5. Hermes Install** | Install Hermes Agent CLI | Runs the official `NousResearch/hermes-agent` installer as `--run-as-user` (`~/.local/bin/hermes`), creates `/usr/local/bin/hermes` symlink. |
| **6. Web Frontend** | Build Hermes Dashboard UI | Ensures Node.js 20+ (installs Node.js 22 LTS via NodeSource if older) and builds the Vite web frontend inside `~/.hermes/hermes-agent/web` → `hermes_cli/web_dist/index.html`. |
| **7. Environment** | Configure `~/.hermes/.env` (`0600`) | Writes API server credentials (`API_SERVER_ENABLED/HOST/PORT/KEY`), `GATEWAY_ALLOW_ALL_USERS`, native `ntfy` settings (`NTFY_TOPIC`, `NTFY_PUBLISH_TOPIC`, `NTFY_HOME_CHANNEL`, optional server URL/token/inbound), Discord bot settings (`DISCORD_BOT_TOKEN`, `DISCORD_HOME_CHANNEL`, `DISCORD_ALLOWED_USERS`), and `TAVILY_API_KEY`. |
| **8. Config YAML** | Configure `~/.hermes/config.yaml` (`0600`) | Merges/writes `model` (`provider: custom`, `default`, `base_url`, `context_length`, `max_tokens`), `max_turns` (`90`), `platforms.api_server` (plus legacy top-level keys for backwards compatibility), `providers.custom` request/stale timeouts (`300s`/`60s`), optional `ollama_fallback`, and `platforms.ntfy` markdown mode. |
| **9. Built-in Skills** | Seed `notify-ntfy` & `checkllm` | Creates `~/.hermes/scripts/notify_ntfy.sh`, `~/.hermes/skills/devops/notify-ntfy/SKILL.md`, appends a notification policy hint to `~/.hermes/memories/MEMORY.md`, and creates `~/.hermes/skills/devops/checkllm/SKILL.md` for API-only LLM diagnostics. |
| **10. Daemons** | Configure Hermes systemd units | Installs and enables `hermes-gateway.service` (`hermes gateway run`) and `hermes-dashboard.service` (`hermes dashboard --host 127.0.0.1 --port 9119 --tui --no-open`) for automatic restart and reboot recovery. |
| **11. Reverse Proxy** | Configure `nginx` (`:9120 → :9119`) | Configures `/etc/nginx/sites-available/hermes-dashboard` with HTTP/1.1 WebSocket upgrade headers (`Upgrade`, `Connection "upgrade"`), `proxy_buffering off`, and `3600s` read/send timeouts. Deliberately omits HTTP Basic Auth by default because Basic Auth can break Hermes Dashboard WebSocket upgrades; rely on cloud Security Group CIDR filtering instead. |
| **12. Health & Summary** | Verify endpoints & emit CB-MapUI markers | Verifies HTTP 200 on `:8642/health`, `:9119/api/status`, and `:9120/api/status`, optionally sends an `ntfy` completion notification, prints a per-step timing table, and emits `$$ENDPOINT[...]` and `$$FILEPATH[...]` markers for CB-MapUI click-to-open links. |

---

## Prerequisites & Resource Sizing

### 1. Compute, GPU & Storage

- **OS**: Ubuntu 22.04 LTS or 24.04 LTS with `systemd`
- **GPU Driver (for All-in-One mode)**: Pre-installed NVIDIA or AMD ROCm driver. If using a clean OS image, run `installGpuDriver.sh` first (CB-MapUI: `🤖 LLM (vLLM) → 1. Install GPU Driver` → `2. Reboot Node` → `3. Check GPU Driver`).
- **Root Disk**: **≥ 100 GB** recommended (at least ~64 GB free when downloading 30B FP8 models due to model weights + Hugging Face Xet temporary reconstruction files).
- **Built-in CB-Tumblebug Infra Templates** (loaded via `make init` in namespace `system`):
  - Single-CSP GPU testing: `infra-aws-gpu-simple` (AWS L4 + L40S, labeled `accelerator=gpu`, 100 GB disk)
  - Multi-cloud heterogeneous GPU testing: `infra-usecase-llm-bench` (Alibaba A10/L20, AWS L4/L40S, Azure AMD V710, GCP L4, etc., labeled `accelerator=gpu`, 200 GB disk)
  - K8s + KServe decoupled testing: `infra-usecase-k8s-ai` (`role=control` + `accelerator=gpu,role=node` + `role=node`)

### 2. Model & Context Length Sizing Guide (VRAM)

> **Important Note on Defaults**: When running `deployHermesAgent.sh` directly from the CLI, `--model` defaults to `Qwen/Qwen3-30B-A3B-Instruct-2507-FP8` with `--ctx-len 65536` (designed for 48–80 GB GPUs). **CB-MapUI** defaults to `Qwen/Qwen2.5-7B-Instruct` with `--ctx-len 32768` so it fits comfortably on 24 GB GPUs. Pick a model/context pair matching your GPU VRAM:

| GPU Class | VRAM | Recommended Models for Agent Tool-Calling | Recommended `--ctx-len` |
|---|---|---|---|
| **NVIDIA L4 / A10G** | 24 GB | `microsoft/Phi-4-mini-instruct` (~8 GB BF16)<br/>`Qwen/Qwen2.5-7B-Instruct` (~14 GB BF16)<br/>`Qwen/Qwen3-8B` (~16 GB BF16) | `16384` – `32768` |
| **NVIDIA L40S / L20** | 48 GB | `Qwen/Qwen2.5-14B-Instruct` (~14 GB FP8)<br/>`Qwen/Qwen3-14B` (~14 GB FP8)<br/>`Qwen/Qwen3-30B-A3B-Instruct-2507-FP8` (~30 GB FP8) | `32768` – `65536` |
| **NVIDIA A100 / H100** | 80 GB | `Qwen/Qwen3-30B-A3B-Instruct-2507-FP8` (~30 GB)<br/>`Qwen/Qwen2.5-32B-Instruct` (~32 GB FP8)<br/>`meta-llama/Llama-3.3-70B-Instruct` 🔒 (~70 GB FP8, H100)<br/>`Qwen/Qwen2.5-72B-Instruct` (~72 GB FP8, H100) | `65536` – `131072` |

*(🔒 indicates a gated Hugging Face model requiring `--hf-token`.)*

### 3. Required Inbound Security Group Ports

| Port | Protocol | Service | Recommendation |
|---|---|---|---|
| `9120` | TCP | **Hermes Dashboard** (nginx reverse proxy) | Required for browser UI. **Restrict CIDR to your IP (`/32`)** because Dashboard Basic Auth is disabled by default for WebSocket compatibility. |
| `8000` | TCP | **vLLM OpenAI API** | Open if external clients or Open WebUI will query vLLM directly (not required if only local Hermes calls `127.0.0.1:8000`). |
| `8642` | TCP | **Hermes OpenAI-compatible API** | Open only if external clients will invoke the Hermes Agent API directly (protected by `API_SERVER_KEY`). |

> In **CB-MapUI**, selecting `HermesAgent` automatically triggers the **App Readiness Check** panel, which verifies your Security Group ports (`9120`, `8000`) and root disk size (`≥ 100 GB`) and lets you open missing ports with one click (including a **My IP `/32`** option).

---

## How to Run

### Method 1: Automated Deployment via CB-MapUI (Recommended)

CB-MapUI provides full workflow automation for both **All-in-One GPU** and **KServe-backed** Hermes Agent deployments.

#### Scenario 1A: All-in-One GPU Deployment

1. **Provision GPU Infra**: Create an Infra with one or more GPU nodes labeled `accelerator=gpu` and root disk `≥ 100 GB` (e.g., from template `infra-aws-gpu-simple` or via **Autopilot Provision**).
2. **Open Remote Command Composer**: Select the Infra on the map and open **Remote Command**.
3. **Prepare GPU Driver** (skip if using a GPU-ready image such as AWS DLAMI or Azure `ubuntu-hpc`):
   - Select category **`🤖 LLM (vLLM)`**.
   - Run **`1. Install GPU Driver (auto-skips if active)`** → *(if newly installed)* **`2. Reboot Node`** → **`3. Check GPU Driver (NVIDIA/AMD)`**.
4. **Select Hermes Agent Preset**:
   - In **`🤖 LLM (vLLM)`**, select **`Deploy Hermes Agent`**.
   - CB-MapUI automatically targets label `accelerator=gpu` and displays the consolidated **Parameters** form:
     - `HERMES_MODEL`: Choose from VRAM-grouped presets (default: `Qwen/Qwen2.5-7B-Instruct`) or type any Hugging Face repo ID.
     - `CTX_LEN`: Choose context length preset (default: `32768`).
     - `VLLM_VERSION`: Optional (leave blank for latest).
     - `HERMES_API_KEY`: Optional masked secret (leave blank to auto-generate a secure key).
     - `HF_TOKEN`: Masked secret; required only for gated models (e.g., Llama).
     - `DISCORD_TOKEN`, `DISCORD_HOME_CHANNEL`, `DISCORD_HOME_CHANNEL_NAME`: Optional Discord bot integration.
     - `NTFY_TOPIC`: Change to your own unique ntfy topic name.
     - `TAVILY_API_KEY`: Optional masked secret for web search.
5. **Check Security Group & Disk Readiness**: Click the auto-detected **Open Required Ports** button if `9120/TCP` (and optionally `8000/TCP`) is not yet open in your Security Group.
6. **Execute with Async SSE Streaming**: Click **Execute** (with async streaming enabled) to watch live step-by-step progress. When complete, click the rendered **`Hermes Dashboard`** link (`http://<PUBLIC_IP>:9120/chat`) directly in the command output panel!

#### Scenario 1B: Decoupled Deployment on Top of KServe

If you already deployed a Kubernetes cluster + KServe vLLM model (see [KServe Model Serving](kserve-model-serving.md)):
1. Ensure step **`6. Serve LLM Model`** exposed the model on NodePort `30800`.
2. In Remote Command Composer, switch to category **`🚀 KServe (LLM Serving)`** and select **`9. Deploy Hermes Agent (uses KServe endpoint)`**.
3. CB-MapUI targets `role=control` and executes `deployHermesAgent.sh` with `--mode hermes-only --skip-vllm --vllm-base-url http://localhost:30800/openai/v1 --model "${MODEL##*/}"`.
4. Open port `9120/TCP` in the control-plane Security Group and access `http://<CONTROL_PLANE_IP>:9120/chat`.

---

### Method 2: CB-Tumblebug REST API

You can trigger the exact same multi-cloud deployment programmatically through CB-Tumblebug's Remote Command API (with `?async=true` recommended for long-running model downloads and builds):

```bash
export TB_ENDPOINT="http://localhost:1323/tumblebug"
export TB_AUTH="default:default"
export NS_ID="default"
export INFRA_ID="my-gpu-infra"

curl -sS -u "$TB_AUTH" -X POST \
  "${TB_ENDPOINT}/ns/${NS_ID}/cmd/infra/${INFRA_ID}?labelSelector=accelerator=gpu&async=true" \
  -H "Content-Type: application/json" \
  -d '{
    "command": [
      "curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/llm/deployHermesAgent.sh -o /tmp/deployHermesAgent.sh && bash /tmp/deployHermesAgent.sh --run-as-user cb-user --model Qwen/Qwen2.5-7B-Instruct --ctx-len 32768 --ntfy-topic my-hermes-topic",
      "echo \"Hermes Dashboard: $$Func(GetPublicIP(target=this, prefix=http://, postfix=:9120/chat))\""
    ]
  }' | jq .
```

The response returns an `xRequestId`. Stream real-time progress via Server-Sent Events:

```bash
curl -N -u "$TB_AUTH" \
  "${TB_ENDPOINT}/ns/${NS_ID}/cmd/infra/${INFRA_ID}/stream/<xRequestId>"
```

---

### Method 3: Direct Execution on a Target VM (SSH)

#### All-in-One on a GPU VM (with Discord, ntfy, and Tavily)

```bash
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/llm/deployHermesAgent.sh -o /tmp/deployHermesAgent.sh
bash /tmp/deployHermesAgent.sh \
  --run-as-user cb-user \
  --model Qwen/Qwen3-30B-A3B-Instruct-2507-FP8 \
  --ctx-len 65536 \
  --discord-token "YOUR_DISCORD_BOT_TOKEN" \
  --discord-home-channel "YOUR_CHANNEL_ID" \
  --discord-home-channel-name "hermes-bot" \
  --ntfy-topic "my-unique-hermes-topic" \
  --tavily-api-key "tvly-xxxxxxxxxxxxxxxx"
```

#### Hermes-Only Pointing to a Remote vLLM Server (Cross-Cloud Decoupled)

```bash
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/llm/deployHermesAgent.sh -o /tmp/deployHermesAgent.sh
bash /tmp/deployHermesAgent.sh \
  --mode hermes-only \
  --skip-vllm \
  --run-as-user cb-user \
  --vllm-base-url "http://<GPU_VM_PUBLIC_IP>:8000/v1" \
  --model "Qwen/Qwen2.5-7B-Instruct" \
  --ctx-len 32768 \
  --ntfy-topic "my-unique-hermes-topic"
```

---

## Script Options Reference

### Core & Mode Options

| Flag | Default | Description |
|---|---|---|
| `--mode all\|hermes-only\|vllm-only` | `all` | Selects whether to deploy both vLLM + Hermes, Hermes only, or vLLM only. |
| `--run-as-user USER` | `$SUDO_USER` / `$USER` | Linux account owning `venv_vllm`, `~/.hermes`, and running systemd services (use `cb-user` on CB-Tumblebug nodes). |
| `--skip-vllm` / `--skip-hermes` | `false` | Granular flags to skip vLLM or Hermes installation phases. |
| `--public-ip IP` | auto-detected | Override the public IP printed in the deployment summary. |
| `--no-services` | `false` | Configure files and systemd units without enabling/starting services or waiting for health checks. |

### vLLM & Model Options

| Flag | Default | Description |
|---|---|---|
| `--model MODEL` | `Qwen/Qwen3-30B-A3B-Instruct-2507-FP8` | Hugging Face model ID (or served model name in KServe `hermes-only` mode). |
| `--vllm-version VERSION` | *(latest)* | Pin a specific vLLM version (e.g., `0.8.5`). |
| `--hf-token TOKEN` / `--hf-token-file PATH` | *(empty)* | Hugging Face token for pre-downloading gated models; cleared from memory after pre-download. |
| `--vllm-host HOST` / `--vllm-port PORT` | `0.0.0.0` / `8000` | vLLM server bind host and port. |
| `--vllm-base-url URL` | `http://127.0.0.1:<port>/v1` | OpenAI-compatible base URL consumed by Hermes (set explicitly for external vLLM or KServe). |
| `--vllm-api-key VALUE` | `EMPTY` | API key sent by Hermes to the vLLM backend. |
| `--ctx-len TOKENS` | `65536` | vLLM `--max-model-len`; also sets Hermes `context_length` unless overridden. |
| `--gpu-util FLOAT` | `0.88` | vLLM `--gpu-memory-utilization`. |
| `--max-batched-tokens TOKENS` | `4096` | vLLM `--max-num-batched-tokens`. |
| `--tool-call-parser NAME` / `--no-tool-call-parser` | `hermes` | Tool-call parser passed to vLLM (`--enable-auto-tool-choice --tool-call-parser <name>`). |
| `--vllm-health-timeout SECONDS` | `1800` | Maximum wait for vLLM initial model load & startup. |
| `--ollama-base-url URL` / `--ollama-model MODEL` | *(empty)* / `qwen3:30b` | Optional Ollama comparison/fallback endpoint written into `config.yaml` and the `checkllm` skill. |

### Hermes, Gateway, Dashboard & Integration Options

| Flag | Default | Description |
|---|---|---|
| `--hermes-context-length TOKENS` | follows `--ctx-len` | Explicit override for Hermes `model.context_length`. |
| `--hermes-max-tokens TOKENS` | `4096` | Default max completion tokens per turn. |
| `--hermes-api-port PORT` | `8642` | Hermes OpenAI-compatible API server port (`0.0.0.0:8642`). |
| `--hermes-api-key KEY` | auto-generated | Bearer key for Hermes API (`≥ 16` chars enforced). |
| `--max-turns N` | `90` | Maximum agent tool-calling turns per session task. |
| `--provider-timeout-seconds N` / `--provider-stale-timeout-seconds N` | `300` / `60` | LLM backend request and streaming-stall timeouts. |
| `--dashboard-port PORT` / `--nginx-port PORT` | `9119` / `9120` | Local Dashboard loopback port and public nginx reverse-proxy port. |
| `--discord-token TOKEN` | *(empty)* | Discord bot token for `hermes gateway`. |
| `--discord-home-channel ID` / `--discord-home-channel-name NAME` | *(empty)* / `hermes-bot` | Default Discord channel ID and label. |
| `--discord-allowed-users CSV` / `--gateway-allow-all-users true\|false` | *(empty)* / `true` | Restrict gateway access to specific user IDs (set `--gateway-allow-all-users false` in shared environments). |
| `--ntfy-topic TOPIC` | `etri-son-hermes-agent` | **Override with your own topic name** (`[a-zA-Z0-9_-]+`). |
| `--ntfy-native true\|false` / `--ntfy-allow-inbound true\|false` | `true` / `false` | Enable Hermes native ntfy gateway and (optionally) inbound ntfy commands. |
| `--ntfy-server-url URL` / `--ntfy-token TOKEN` / `--ntfy-markdown true\|false` | `https://ntfy.sh` / *(empty)* / `true` | Custom or CB-Tumblebug-managed ntfy server URL, auth token, and markdown toggle. |
| `--tavily-api-key KEY` | *(empty)* | Tavily API key enabling live web search for Hermes Agent. |

---

## Pre-Seeded Skills, Memory, and External Integrations

A distinctive feature of this PoC script is that it immediately bootstraps **agentic DevOps capabilities** inside `~/.hermes/`:

1. **`notify-ntfy` Skill + Helper Script + Memory Hint**
   - Creates `~/.hermes/scripts/notify_ntfy.sh` and `~/.hermes/skills/devops/notify-ntfy/SKILL.md`.
   - Seeds `~/.hermes/memories/MEMORY.md` so whenever a user asks for alerts, alarms, completion notices, or scheduled cron summaries (in English or Korean, e.g., *"완료되면 알려줘"*), Hermes automatically sends structured notifications via native `ntfy` delivery (or falls back to `notify_ntfy.sh`) with severity-mapped priorities and tags.
   - You can also point `--ntfy-server-url` and `--ntfy-token` to a private ntfy server provisioned by CB-Tumblebug's built-in [Notifier (ntfy)](../../feature_guide/notifier-ntfy.md) feature!
2. **`checkllm` Self-Diagnostic Skill**
   - Creates `~/.hermes/skills/devops/checkllm/SKILL.md`, enabling Hermes to inspect its own LLM serving stack using HTTP API calls only (explicitly prohibiting SSH or secret disclosure):
     - Checks `/v1/models`, non-streaming latency, SSE streaming health, Prometheus `/metrics`, optional Ollama comparison endpoint, and `~/.hermes/config.yaml`, returning a 9-section diagnostic report.
3. **Discord Bot Integration**
   - Configure `--discord-token` and `--discord-home-channel` to talk to your self-hosted agent from Discord.
   - **Manual Discord Portal Prerequisite**: In the Discord Developer Portal → Bot settings, you must manually enable **Message Content Intent** (and Server Members Intent if restricting users); privileged intents cannot be enabled via script.
4. **Tavily Web Search**
   - Supplying `--tavily-api-key` lets the self-hosted open-weights agent perform live internet research and synthesis.

---

## Verification, Operations & Troubleshooting

### Health & Service Checks

```bash
# Check systemd services
sudo systemctl status vllm hermes-gateway hermes-dashboard nginx --no-pager

# Verify endpoints locally
curl -s http://127.0.0.1:8000/v1/models | jq .
curl -s http://127.0.0.1:8642/health | jq .
curl -s http://127.0.0.1:9120/api/status | jq .

# Retrieve auto-generated Hermes API key (for OpenAI-compatible client access on :8642/v1)
grep '^API_SERVER_KEY=' ~/.hermes/.env
```

### Log Locations

| Log | Path |
|---|---|
| Full deployment log | `/tmp/hermes-agent-deploy-<YYYYMMDD-HHMMSS>.log` |
| vLLM installation log | `~/vllm_install.log` |
| vLLM serving runtime log | `~/vllm-serve.log` |
| Hermes Gateway & API log | `~/hermes-gateway.log` |
| Hermes Dashboard log | `~/hermes-dashboard.log` |
| nginx error log | `/var/log/nginx/error.log` |

### Common Issues & Fixes

- **vLLM fails with `CUDA out of memory` during startup**: Lower `--ctx-len` (e.g., `16384` or `8192`), reduce `--gpu-util` (e.g., `0.85`), or pick a smaller model matching your GPU VRAM table above.
- **Gated model download fails (`401` / `403`)**: Verify your Hugging Face account accepted the model license and pass `--hf-token` (remember: the token is intentionally cleared after pre-download, so if pre-download failed due to low disk space, expand the disk first or temporarily add `Environment=HUGGING_FACE_HUB_TOKEN=...` to `/etc/systemd/system/vllm.service`).
- **Dashboard loads HTML but chat fails to connect**: Ensure your browser reaches port `9120` directly without an intermediate proxy stripping WebSocket `Upgrade` headers, and do not add nginx HTTP Basic Auth on top of `:9120` unless WebSocket auth forwarding is explicitly configured.
- **Discord bot appears online but does not respond**: Verify **Message Content Intent** is enabled in the Discord Developer Portal, check `~/hermes-gateway.log`, and confirm `--discord-allowed-users` / `--gateway-allow-all-users`.
- **Security Hardening Reminder**:
  - Change the default `--ntfy-topic` (`etri-son-hermes-agent`) to your own unique or token-protected topic.
  - Restrict Security Group inbound access on `:9120`, `:8642`, and `:8000` to trusted CIDRs (`/32`).
  - Set `--gateway-allow-all-users false` and specify `--discord-allowed-users` before using the bot in multi-user Discord servers.
