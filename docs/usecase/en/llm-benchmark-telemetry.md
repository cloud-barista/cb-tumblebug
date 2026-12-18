# Multi-Cloud Heterogeneous GPU LLM Benchmarking & Telemetry

> 🌐 **Language**: **English** | [한국어](../ko/llm-benchmark-telemetry.md) · [📚 All Use Cases](README.md)

**End-to-end automated benchmarking, GPU/LLM telemetry collection, CSV metric export, and publication-grade plotting across heterogeneous NVIDIA and AMD GPUs spanning multiple cloud providers.**

- **Scripts Directory**: [`scripts/usecases/llm/telemetry/`](../../../scripts/usecases/llm/telemetry/) & [`scripts/usecases/llm/benchmark_results/`](../../../scripts/usecases/llm/benchmark_results/)
- **Key Scripts**: `setupBenchmarkTarget.sh`, `setupBenchmarkManager.sh`, `setup_gpu_sensor.sh`, `setup_monitoring.sh`, `run_guidellm.sh`, `export_metrics.sh`
- **CB-MapUI Category**: `📊 LLM Benchmark` (and telemetry steps 8–10 in `🤖 LLM (vLLM)`)
- **Built-in Infra Template**: `infra-usecase-llm-bench`

---

## Overview

Choosing the best GPU instance for LLM inference across cloud providers cannot rely on spec sheets alone: actual **TTFT (Time to First Token)**, **TPOT (Time Per Output Token)**, **ITL (Inter-Token Latency)**, **Throughput (output tokens/sec)**, and **performance-per-dollar** depend heavily on GPU architecture (L4, L20, L40S, A10, H100, AMD V710), tensor parallelism, context length, and concurrency saturation.

This use case automates a complete **multi-cloud LLM benchmarking laboratory**:
1. **Target GPU Nodes (`accelerator=gpu`)**: Run vLLM (`:8000`) plus an all-in-Docker **Telegraf Telemetry Gateway** (`:9101`) that aggregates **Node Exporter** (`:9100`), **NVIDIA DCGM Exporter** or **AMD ROCm Device Metrics Exporter** (`:9400`, with AMD `gpu_id` labels normalized to `gpu`), **vLLM `/metrics`** (`:8000`), and optional **Ollama `/api/ps`** into a single scrape port.
2. **Benchmark Manager Node (`role=observability` or `role=benchmark`)**: Hosts **Prometheus** (`:9090`), pre-provisioned **Grafana** dashboards (`:3000`, `LLM Monitoring Overview` supporting both NVIDIA and AMD metrics), **GuideLLM >= 0.7** workload generator (`run_guidellm.sh`), and a **Prometheus-to-CSV exporter** (`export_metrics.sh`).
3. **Analysis & Visualization Suite (`benchmark_results/`)**: Includes real multi-cloud experimental datasets (AWS, Azure, GCP, Alibaba, IBM across 5 models and multiple context lengths) plus Python scripts (`plot_results.py`, `compare_runs.py`, `aggregate_all_models.py`, `compare_context_lengths.py`, `generate_cost_normalized_figure.py`) for generating reproducible comparison charts.

### Why This Use Case Matters

- **Apples-to-Apples Cross-Cloud GPU Evaluation**: Simultaneously benchmarks heterogeneous GPUs (e.g., AWS L4/L40S, Alibaba A10/L20, Azure AMD V710, GCP/IBM 2×L4 TP=2) under identical GuideLLM concurrency sweeps (`10:150:10`) and datasets (`HuggingFaceH4/ultrachat_200k`).
- **Single-Port Aggregated Telemetry**: Telegraf collapses 4 separate exporters per GPU VM into one `:9101` endpoint, simplifying cross-cloud Security Group rules and Prometheus scrape configuration.
- **Unified NVIDIA + AMD Observability**: Normalizes AMD ROCm (`gpu_gfx_activity`, `gpu_used_vram`, `gpu_id`) and NVIDIA DCGM (`DCGM_FI_DEV_GPU_UTIL`, `DCGM_FI_DEV_FB_USED`, `gpu`) inside the same Grafana dashboard.
- **Cost-Performance Decision Support**: Combines CB-Tumblebug hourly pricing metadata with measured TTFT/TPOT/throughput CSVs to answer *"Which cloud GPU delivers the lowest cost per token within our latency SLA?"*

---

## Architecture

```mermaid
flowchart LR
    subgraph Manager["Benchmark Manager Node (role=observability / role=benchmark)"]
        GuideLLM["GuideLLM 0.7+<br/>run_guidellm.sh<br/>(Concurrency Sweeps → CSV/JSON)"]
        Prom["Prometheus :9090<br/>(5s scrape)"]
        Grafana["Grafana :3000<br/>(Pre-built NVIDIA/AMD LLM Dashboard)"]
        Exporter["export_metrics.sh<br/>(Prometheus → CSV)"]
    end

    subgraph Target1["GPU Target Node 1 (e.g., AWS L40S, label: accelerator=gpu)"]
        VLLM1["vLLM :8000 (/v1 + /metrics)"]
        TG1["Telegraf Gateway :9101"]
        NE1["Node Exporter :9100"]
        GPU1["NVIDIA DCGM Exporter :9400"]
        NE1 --> TG1
        GPU1 --> TG1
        VLLM1 --> TG1
    end

    subgraph Target2["GPU Target Node 2 (e.g., Azure AMD V710, label: accelerator=gpu)"]
        VLLM2["vLLM (ROCm) :8000 (/v1 + /metrics)"]
        TG2["Telegraf Gateway :9101<br/>(renames gpu_id → gpu)"]
        NE2["Node Exporter :9100"]
        GPU2["ROCm Metrics Exporter :9400"]
        NE2 --> TG2
        GPU2 --> TG2
        VLLM2 --> TG2
    end

    GuideLLM -->|"OpenAI Load :8000/v1"| VLLM1
    GuideLLM -->|"OpenAI Load :8000/v1"| VLLM2
    Prom -->|"Scrape :9101/metrics"| TG1
    Prom -->|"Scrape :9101/metrics"| TG2
    Prom --> Grafana
    Prom --> Exporter
```

---

## Prerequisites & Infrastructure Setup

- **Built-in Multi-Cloud Template**: Provision `infra-usecase-llm-bench` (`init/templates/infra-usecase-llm-bench.json`), which creates:
  - 1 CPU benchmark manager (`gcp+europe-west1+e2-standard-8`, label `role=observability`, 200 GB disk)
  - Multiple heterogeneous GPU nodes across Alibaba (A10, L20), AWS (L4, L40S), Azure (AMD Radeon PRO V710), GCP/IBM (L4), all labeled `accelerator=gpu` with 200 GB root disks.
- **Required Inbound Security Group Ports**:

| Node Role | Port | Protocol | Service |
|---|---|---|---|
| **GPU Targets (`accelerator=gpu`)** | `8000` | TCP | vLLM OpenAI API (reached by Benchmark Manager) |
| **GPU Targets (`accelerator=gpu`)** | `9101` | TCP | Telegraf Aggregated Metrics (restrict CIDR to Manager IP / your IP) |
| **Benchmark Manager (`role=observability` / `role=benchmark`)** | `3000` | TCP | Grafana Web UI (`admin` / `admin`) |
| **Benchmark Manager** | `9090` | TCP | Prometheus UI & API |

---

## How to Run

### Method 1: Automated 8-Step Workflow via CB-MapUI (Recommended)

Select your benchmark Infra in CB-MapUI, open **Remote Command**, and choose category **`📊 LLM Benchmark`**:

| Step | CB-MapUI Preset | Auto Target Label | What It Executes |
|---|---|---|---|
| **1–3** | `Install GPU Driver` → `Reboot Node` *(if needed)* → `Check GPU Driver` | `accelerator=gpu` | Prepares NVIDIA or AMD ROCm drivers on every GPU node in parallel. |
| **4** | `4. Setup Benchmark Target (vLLM+Model+Telemetry)` | `accelerator=gpu` | Runs `setupBenchmarkTarget.sh` — verifies HF access fast, installs vLLM, serves `<VLLM_MODEL>`, and starts Node Exporter + DCGM/ROCm Exporter + Telegraf (`:9101`). |
| **5** | `5. Setup Benchmark Manager (Monitoring+Tools)` | `role=benchmark` / `role=observability` | Runs `setupBenchmarkManager.sh` passing `$$Func(GetPublicIPs(separator=' ', label='accelerator=gpu'))` automatically — deploys Prometheus + Grafana and downloads `run_guidellm.sh` & `export_metrics.sh`. |
| **6** | `6. Serve LLM Model` *(optional model swap)* | `accelerator=gpu` | Quickly swaps the model on all GPU targets between benchmark runs without reinstalling vLLM or telemetry. |
| **7** | `7. Run Benchmark` | `role=benchmark` / `role=observability` | Runs `run_guidellm.sh` against all `accelerator=gpu` IPs with configurable `<GUIDELLM_PROFILE>`, `<GUIDELLM_MAX_SECONDS>`, `<GUIDELLM_RATE>`, `<GUIDELLM_DATA>` (default `HuggingFaceH4/ultrachat_200k`), and `<GUIDELLM_DATA_COLUMN_MAPPER>`. |
| **8** | `8. Export Metrics to CSV` *(optional)* | `role=benchmark` / `role=observability` | Runs `export_metrics.sh --minutes <EXPORT_MINUTES> --ips "$$Func(GetPublicIPs(...))"` to export all Prometheus time-series into `./metrics_export/export_<timestamp>/*.csv`. |

---

### Method 2: CB-Tumblebug REST API

```bash
export TB_ENDPOINT="http://localhost:1323/tumblebug"
export TB_AUTH="default:default"
export NS_ID="default"
export INFRA_ID="llm-bench"

# 1. Setup all GPU targets (vLLM + Model + Telemetry Sensor)
curl -sS -u "$TB_AUTH" -X POST \
  "${TB_ENDPOINT}/ns/${NS_ID}/cmd/infra/${INFRA_ID}?labelSelector=accelerator=gpu&async=true" \
  -H "Content-Type: application/json" \
  -d '{"command":["curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/llm/telemetry/setupBenchmarkTarget.sh -o /tmp/setupBenchmarkTarget.sh && bash /tmp/setupBenchmarkTarget.sh --model Qwen/Qwen2.5-7B-Instruct"]}'

# 2. Setup Benchmark Manager (auto-resolves all GPU target IPs via $$Func)
curl -sS -u "$TB_AUTH" -X POST \
  "${TB_ENDPOINT}/ns/${NS_ID}/cmd/infra/${INFRA_ID}?labelSelector=role=observability" \
  -H "Content-Type: application/json" \
  -d '{"command":["curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/llm/telemetry/setupBenchmarkManager.sh | bash -s -- $$Func(GetPublicIPs(separator='\'' '\'', label='\''accelerator=gpu'\''))"]}'

# 3. Run concurrency sweep (10..150 step 10) labeled by CB-Tumblebug Node IDs
curl -sS -u "$TB_AUTH" -X POST \
  "${TB_ENDPOINT}/ns/${NS_ID}/cmd/infra/${INFRA_ID}?labelSelector=role=observability&async=true" \
  -H "Content-Type: application/json" \
  -d '{"command":["bash ~/run_guidellm.sh --ip $$Func(GetPublicIPs(separator='\'' '\'', label='\''accelerator=gpu'\'')) --ids $$Func(GetNodeIds(separator='\'' '\'', label='\''accelerator=gpu'\'')) --concurrency-sweep 10:150:10 --max-seconds 30 --data HuggingFaceH4/ultrachat_200k --data-column-mapper '\''{\"text_column\":\"prompt\"}'\''"]}'
```

---

### Method 3: Direct Execution & Plotting

```bash
# On each GPU target VM:
bash setupBenchmarkTarget.sh --model Qwen/Qwen2.5-7B-Instruct --ctx-len 8192

# On Benchmark Manager VM:
bash setupBenchmarkManager.sh <GPU_IP_1> <GPU_IP_2>
bash ~/run_guidellm.sh \
  --ip <GPU_IP_1> <GPU_IP_2> \
  --ids aws-nvidia-l40s-1 azure-amd-v710-1 \
  --concurrency-sweep 10:150:10 \
  --max-seconds 30 \
  --data "HuggingFaceH4/ultrachat_200k" \
  --data-column-mapper '{"text_column":"prompt"}'

# Export Prometheus time-series metrics from the last 60 minutes:
bash ~/export_metrics.sh --minutes 60 --ips "<GPU_IP_1>,<GPU_IP_2>"

# Generate high-resolution TTFT / TPOT / ITL comparison charts (locally or on Manager):
cd scripts/usecases/llm/benchmark_results
uv run --with matplotlib --with pandas --with seaborn python3 plot_results.py \
  qwen25_7b/qwen25_7b_summary.csv qwen25_7b/qwen25_7b "Qwen2.5-7B-Instruct"
```

---

## Script Reference

| Script | Role | Key Options |
|---|---|---|
| [`setup_gpu_sensor.sh`](../../../scripts/usecases/llm/telemetry/setup_gpu_sensor.sh) | Starts Dockerized Node Exporter (`:9100`), NVIDIA DCGM or AMD ROCm Exporter (`:9400`), and Telegraf gateway (`:9101`) scraping vLLM + Ollama. | *(none — auto-detects NVIDIA/AMD & Ollama)* |
| [`setup_monitoring.sh`](../../../scripts/usecases/llm/telemetry/setup_monitoring.sh) | Deploys Prometheus (`:9090`) + Grafana (`:3000`) via Docker Compose with provisioned multi-GPU overview dashboard. | `<GPU_VM_IP1> [GPU_VM_IP2 ...]` |
| [`setupBenchmarkTarget.sh`](../../../scripts/usecases/llm/telemetry/setupBenchmarkTarget.sh) | All-in-one GPU target setup: HF access check → `deployvLLM.sh` → `servevLLM.sh` → `setup_gpu_sensor.sh`. | `--model`, `--hf-token`, `--port`, `--tp`, `--gpu-util`, `--ctx-len`, `--tool-parser`, `--no-tools`, `--version` |
| [`setupBenchmarkManager.sh`](../../../scripts/usecases/llm/telemetry/setupBenchmarkManager.sh) | All-in-one manager setup: `setup_monitoring.sh` + downloads `export_metrics.sh` and `run_guidellm.sh`. | `<GPU_VM_IP1> [GPU_VM_IP2 ...]` |
| [`run_guidellm.sh`](../../../scripts/usecases/llm/telemetry/run_guidellm.sh) | Installs GuideLLM `>= 0.7`, benchmarks one or many targets, and flattens JSON outputs into a summary CSV (mean/median/p90/p95/p99 TTFT, TPOT, ITL, latency, tok/s, req/s). | `--ip`, `--ids`, `--label`, `--concurrency-sweep S:E:STEP`, `--profile`, `--rate`, `--max-seconds`, `--max-requests`, `--model`, `--data`, `--data-args`, `--data-column-mapper`, `--in-len`, `--out-len`, `--outputs` |
| [`export_metrics.sh`](../../../scripts/usecases/llm/telemetry/export_metrics.sh) | Queries Prometheus `query_range` API and exports per-metric, per-IP CSV files into `./metrics_export/`. | `--minutes` (`60`), `--ips`, `--metrics`, `--step` (`15s`) |

---

## Verification & Troubleshooting

- **Check scrape targets**: Open `http://<MANAGER_IP>:9090/targets` — every `<GPU_IP>:9101` target should show state `UP`.
- **Open Grafana**: Visit `http://<MANAGER_IP>:3000` (login: `admin` / `admin`) → Dashboards → **LLM Monitoring → LLM Monitoring Overview**.
- **GuideLLM results path**: Stored under `~/guidellm_bench/bench_<timestamp>_<target>/` with `benchmarks.json`, `summary.csv`, and optional HTML reports.
- **Scrape target shows `DOWN`**: Confirm port `9101/TCP` is open on the GPU node Security Group and verify containers via `sudo docker ps` (`node-exporter`, `dcgm-exporter` or `rocm-exporter`, `telegraf`).
