# 멀티클라우드 이기종 GPU LLM 벤치마킹 및 텔레메트리

> 🌐 **Language**: **한국어** | [English](../en/llm-benchmark-telemetry.md) · [📚 전체 유스케이스 목록](README.md)

**여러 클라우드 프로바이더의 이기종 NVIDIA·AMD GPU 인스턴스를 대상으로 vLLM 추론 성능 벤치마크(GuideLLM), 통합 GPU/LLM 텔레메트리 수집(Telegraf·Prometheus·Grafana), CSV 내보내기 및 비교 차트 생성을 완전 자동화하는 유스케이스.**

- **스크립트 디렉토리**: [`scripts/usecases/llm/telemetry/`](../../../scripts/usecases/llm/telemetry/) 및 [`scripts/usecases/llm/benchmark_results/`](../../../scripts/usecases/llm/benchmark_results/)
- **핵심 스크립트**: `setupBenchmarkTarget.sh`, `setupBenchmarkManager.sh`, `setup_gpu_sensor.sh`, `setup_monitoring.sh`, `run_guidellm.sh`, `export_metrics.sh`
- **CB-MapUI 카테고리**: `📊 LLM Benchmark` (및 `🤖 LLM (vLLM)` 8~10단계)
- **내장 인프라 템플릿**: `infra-usecase-llm-bench`

---

## 개요

멀티클라우드 환경에서 LLM 서빙에 가장 적합한 GPU 인스턴스를 선정하려면 하드웨어 스펙표만으로는 부족하다. 실제 **TTFT(첫 토큰 응답 시간)**, **TPOT(출력 토큰당 시간)**, **ITL(토큰 간 지연)**, **처리량(tokens/sec)** 및 **비용 대비 성능**은 GPU 아키텍처(L4, L20, L40S, A10, H100, AMD V710), Tensor Parallelism, 컨텍스트 길이, 동시 요청 수에 따라 크게 달라진다.

이 유스케이스는 멀티클라우드 기반의 완전한 **LLM 성능 평가 실험실**을 자동 구축한다:
1. **GPU 타겟 노드 (`accelerator=gpu`)**: vLLM(`:8000`)과 함께 Docker 기반 **Telegraf 텔레메트리 게이트웨이**(`:9101`)를 실행하여 **Node Exporter**(`:9100`), **NVIDIA DCGM Exporter** 또는 **AMD ROCm Exporter**(`:9400`, AMD `gpu_id` 레이블을 `gpu`로 정규화), **vLLM `/metrics`**(`:8000`), 선택적 **Ollama `/api/ps`**를 단일 포트로 통합 노출한다.
2. **벤치마크 매니저 노드 (`role=observability` 또는 `role=benchmark`)**: **Prometheus**(`:9090`), NVIDIA·AMD 통합 대시보드가 사전 프로비저닝된 **Grafana**(`:3000`), **GuideLLM >= 0.7** 부하 생성기(`run_guidellm.sh`), **Prometheus CSV 내보내기 도구**(`export_metrics.sh`)를 운영한다.
3. **결과 분석 및 시각화 스위트 (`benchmark_results/`)**: AWS·Azure·GCP·Alibaba·IBM 5개 CSP에서 5종 모델·다중 컨텍스트 길이로 실측한 벤치마크 결과와 논문/리포트용 플로팅 스크립트(`plot_results.py`, `compare_runs.py`, `aggregate_all_models.py`, `generate_cost_normalized_figure.py` 등)를 제공한다.

### 이 유스케이스의 의미와 가치

- **동일 조건 크로스 클라우드 GPU 실측 비교**: AWS L4/L40S, Alibaba A10/L20, Azure AMD V710, GCP/IBM 2×L4 등 이기종 클라우드 GPU를 동일한 동시성 스윕(`10:150:10`)과 실제 데이터셋(`HuggingFaceH4/ultrachat_200k`)으로 공정 비교할 수 있다.
- **단일 포트 통합 수집 아키텍처**: 노드당 4개의 메트릭 익스포터를 Telegraf `:9101` 하나로 통합하여 멀티클라우드 방화벽(Security Group) 규칙과 Prometheus 스크래핑 설정을 획기적으로 단순화한다.
- **NVIDIA·AMD 통합 관측성**: 단일 Grafana 대시보드에서 NVIDIA DCGM 지표와 AMD ROCm 지표를 동일한 필터(`instance`, `gpu`)로 함께 관찰한다.
- **비용 대비 성능 의사결정 지원**: 시간당 클라우드 GPU 단가와 실측 TTFT/TPOT/처리량 CSV를 결합해 목표 지연 SLA 내에서 가장 경제적인 클라우드 GPU 구성을 정량적으로 도출할 수 있다.

---

## 아키텍처

```mermaid
flowchart LR
    subgraph Manager["벤치마크 매니저 노드 (role=observability / role=benchmark)"]
        GuideLLM["GuideLLM 0.7+<br/>run_guidellm.sh<br/>(동시성 스윕 → CSV/JSON)"]
        Prom["Prometheus :9090<br/>(5초 간격 수집)"]
        Grafana["Grafana :3000<br/>(NVIDIA/AMD 통합 LLM 대시보드)"]
        Exporter["export_metrics.sh<br/>(Prometheus → CSV)"]
    end

    subgraph Target1["GPU 타겟 노드 1 (예: AWS L40S, accelerator=gpu)"]
        VLLM1["vLLM :8000 (/v1 + /metrics)"]
        TG1["Telegraf 게이트웨이 :9101"]
        NE1["Node Exporter :9100"]
        GPU1["NVIDIA DCGM Exporter :9400"]
        NE1 --> TG1
        GPU1 --> TG1
        VLLM1 --> TG1
    end

    subgraph Target2["GPU 타겟 노드 2 (예: Azure AMD V710, accelerator=gpu)"]
        VLLM2["vLLM (ROCm) :8000 (/v1 + /metrics)"]
        TG2["Telegraf 게이트웨이 :9101<br/>(gpu_id → gpu 정규화)"]
        NE2["Node Exporter :9100"]
        GPU2["ROCm Metrics Exporter :9400"]
        NE2 --> TG2
        GPU2 --> TG2
        VLLM2 --> TG2
    end

    GuideLLM -->|"OpenAI 부하 요청 :8000/v1"| VLLM1
    GuideLLM -->|"OpenAI 부하 요청 :8000/v1"| VLLM2
    Prom -->|"스크래핑 :9101/metrics"| TG1
    Prom -->|"스크래핑 :9101/metrics"| TG2
    Prom --> Grafana
    Prom --> Exporter
```

---

## 사전 요구사항 및 인프라 구성

- **내장 멀티클라우드 템플릿**: `infra-usecase-llm-bench` (`init/templates/infra-usecase-llm-bench.json`) 적용 시 아래 인프라가 한 번에 생성된다:
  - CPU 벤치마크 매니저 1대 (`gcp+europe-west1+e2-standard-8`, 레이블 `role=observability`, 디스크 200 GB)
  - Alibaba(A10, L20), AWS(L4, L40S), Azure(AMD V710), GCP/IBM(L4) 이기종 GPU 타겟 노드들 (`accelerator=gpu`, 디스크 200 GB)
- **필요한 인바운드 보안 그룹 포트**:

| 노드 역할 | 포트 | 프로토콜 | 서비스 |
|---|---|---|---|
| **GPU 타겟 (`accelerator=gpu`)** | `8000` | TCP | vLLM OpenAI API (매니저에서 부하 인가) |
| **GPU 타겟 (`accelerator=gpu`)** | `9101` | TCP | Telegraf 통합 메트릭 (매니저 IP 또는 내 IP로 CIDR 제한 권장) |
| **벤치마크 매니저 (`role=observability` / `role=benchmark`)** | `3000` | TCP | Grafana 웹 UI (`admin` / `admin`) |
| **벤치마크 매니저** | `9090` | TCP | Prometheus 웹 UI 및 API |

---

## 실행 방법

### 방법 1: CB-MapUI 8단계 자동화 워크플로우 (권장)

벤치마크 Infra를 선택하고 **Remote Command**에서 **`📊 LLM Benchmark`** 카테고리를 선택한다.

| 단계 | CB-MapUI 프리셋 | 자동 타겟 레이블 | 실행 내용 |
|---|---|---|---|
| **1~3** | `Install GPU Driver` → `Reboot Node` *(필요 시)* → `Check GPU Driver` | `accelerator=gpu` | 모든 GPU 노드에 NVIDIA/AMD 드라이버를 병렬 설치·확인. |
| **4** | `4. Setup Benchmark Target (vLLM+Model+Telemetry)` | `accelerator=gpu` | `setupBenchmarkTarget.sh` 실행 — HF 접근 사전 검증 → vLLM 설치 → `<VLLM_MODEL>` 서빙 → Node/GPU Exporter + Telegraf(`:9101`) 기동. |
| **5** | `5. Setup Benchmark Manager (Monitoring+Tools)` | `role=benchmark` / `role=observability` | `$$Func(GetPublicIPs(separator=' ', label='accelerator=gpu'))`로 GPU 노드 IP를 자동 전달해 Prometheus·Grafana 배포 및 벤치마크 스크립트 배치. |
| **6** | `6. Serve LLM Model` *(모델 교체 시)* | `accelerator=gpu` | vLLM/텔레메트리 재설치 없이 GPU 타겟 모델만 빠르게 교체. |
| **7** | `7. Run Benchmark` | `role=benchmark` / `role=observability` | 모든 `accelerator=gpu` 노드를 대상으로 `run_guidellm.sh` 실행 (`<GUIDELLM_PROFILE>`, `<GUIDELLM_MAX_SECONDS>`, `<GUIDELLM_RATE>`, `<GUIDELLM_DATA>` 기본 `HuggingFaceH4/ultrachat_200k` 설정). |
| **8** | `8. Export Metrics to CSV` *(선택)* | `role=benchmark` / `role=observability` | `export_metrics.sh`로 지정 시간(`<EXPORT_MINUTES>`) 동안의 모든 Prometheus 시계열을 `./metrics_export/`에 CSV로 저장. |

---

### 방법 2: CB-Tumblebug REST API

```bash
export TB_ENDPOINT="http://localhost:1323/tumblebug"
export TB_AUTH="default:default"
export NS_ID="default"
export INFRA_ID="llm-bench"

# 1. GPU 타겟 노드 일괄 구성 (vLLM + 모델 + 텔레메트리 센서)
curl -sS -u "$TB_AUTH" -X POST \
  "${TB_ENDPOINT}/ns/${NS_ID}/cmd/infra/${INFRA_ID}?labelSelector=accelerator=gpu&async=true" \
  -H "Content-Type: application/json" \
  -d '{"command":["curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/llm/telemetry/setupBenchmarkTarget.sh -o /tmp/setupBenchmarkTarget.sh && bash /tmp/setupBenchmarkTarget.sh --model Qwen/Qwen2.5-7B-Instruct"]}'

# 2. 벤치마크 매니저 구성 ($$Func로 모든 GPU IP 자동 전달)
curl -sS -u "$TB_AUTH" -X POST \
  "${TB_ENDPOINT}/ns/${NS_ID}/cmd/infra/${INFRA_ID}?labelSelector=role=observability" \
  -H "Content-Type: application/json" \
  -d '{"command":["curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/llm/telemetry/setupBenchmarkManager.sh | bash -s -- $$Func(GetPublicIPs(separator='\'' '\'', label='\''accelerator=gpu'\''))"]}'

# 3. 동시성 스윕 벤치마크 (10..150, 10 단위) — 노드 ID를 결과 레이블로 매핑
curl -sS -u "$TB_AUTH" -X POST \
  "${TB_ENDPOINT}/ns/${NS_ID}/cmd/infra/${INFRA_ID}?labelSelector=role=observability&async=true" \
  -H "Content-Type: application/json" \
  -d '{"command":["bash ~/run_guidellm.sh --ip $$Func(GetPublicIPs(separator='\'' '\'', label='\''accelerator=gpu'\'')) --ids $$Func(GetNodeIds(separator='\'' '\'', label='\''accelerator=gpu'\'')) --concurrency-sweep 10:150:10 --max-seconds 30 --data HuggingFaceH4/ultrachat_200k --data-column-mapper '\''{\"text_column\":\"prompt\"}'\''"]}'
```

---

### 방법 3: 직접 실행 및 결과 그래프 생성

```bash
# 각 GPU 타겟 VM에서 실행:
bash setupBenchmarkTarget.sh --model Qwen/Qwen2.5-7B-Instruct --ctx-len 8192

# 벤치마크 매니저 VM에서 실행:
bash setupBenchmarkManager.sh <GPU_IP_1> <GPU_IP_2>
bash ~/run_guidellm.sh \
  --ip <GPU_IP_1> <GPU_IP_2> \
  --ids aws-nvidia-l40s-1 azure-amd-v710-1 \
  --concurrency-sweep 10:150:10 \
  --max-seconds 30 \
  --data "HuggingFaceH4/ultrachat_200k" \
  --data-column-mapper '{"text_column":"prompt"}'

# 최근 60분간 Prometheus 시계열 메트릭 CSV 내보내기:
bash ~/export_metrics.sh --minutes 60 --ips "<GPU_IP_1>,<GPU_IP_2>"

# TTFT / TPOT / ITL 고해상도 비교 그래프 생성:
cd scripts/usecases/llm/benchmark_results
uv run --with matplotlib --with pandas --with seaborn python3 plot_results.py \
  qwen25_7b/qwen25_7b_summary.csv qwen25_7b/qwen25_7b "Qwen2.5-7B-Instruct"
```

---

## 스크립트 레퍼런스

| 스크립트 | 역할 | 주요 옵션 |
|---|---|---|
| [`setup_gpu_sensor.sh`](../../../scripts/usecases/llm/telemetry/setup_gpu_sensor.sh) | Node Exporter(`:9100`), NVIDIA DCGM 또는 AMD ROCm Exporter(`:9400`), Telegraf 게이트웨이(`:9101`) 컨테이너 기동. | *(없음 — NVIDIA/AMD 및 Ollama 자동 감지)* |
| [`setup_monitoring.sh`](../../../scripts/usecases/llm/telemetry/setup_monitoring.sh) | Prometheus(`:9090`) + Grafana(`:3000`) Docker Compose 스택 배포 및 멀티 GPU 대시보드 자동 등록. | `<GPU_VM_IP1> [GPU_VM_IP2 ...]` |
| [`setupBenchmarkTarget.sh`](../../../scripts/usecases/llm/telemetry/setupBenchmarkTarget.sh) | GPU 타겟 원스톱 구성: HF 접근성 점검 → `deployvLLM.sh` → `servevLLM.sh` → `setup_gpu_sensor.sh`. | `--model`, `--hf-token`, `--port`, `--tp`, `--gpu-util`, `--ctx-len`, `--tool-parser`, `--no-tools`, `--version` |
| [`setupBenchmarkManager.sh`](../../../scripts/usecases/llm/telemetry/setupBenchmarkManager.sh) | 매니저 노드 원스톱 구성: `setup_monitoring.sh` + `export_metrics.sh`·`run_guidellm.sh` 내려받기. | `<GPU_VM_IP1> [GPU_VM_IP2 ...]` |
| [`run_guidellm.sh`](../../../scripts/usecases/llm/telemetry/run_guidellm.sh) | GuideLLM `>= 0.7` 설치 후 다중 타겟 벤치마크 실행 및 요약 CSV 생성(TTFT/TPOT/ITL/지연/처리량의 mean·median·p90·p95·p99). | `--ip`, `--ids`, `--label`, `--concurrency-sweep S:E:STEP`, `--profile`, `--rate`, `--max-seconds`, `--max-requests`, `--model`, `--data`, `--data-args`, `--data-column-mapper`, `--in-len`, `--out-len`, `--outputs` |
| [`export_metrics.sh`](../../../scripts/usecases/llm/telemetry/export_metrics.sh) | Prometheus `query_range` API를 조회해 메트릭·IP별 CSV 파일을 `./metrics_export/`에 저장. | `--minutes` (`60`), `--ips`, `--metrics`, `--step` (`15s`) |

---

## 검증 및 트러블슈팅

- **수집 상태 확인**: `http://<MANAGER_IP>:9090/targets`에서 모든 `<GPU_IP>:9101` 타겟이 `UP`인지 확인한다.
- **Grafana 접속**: `http://<MANAGER_IP>:3000` (`admin` / `admin`) → Dashboards → **LLM Monitoring → LLM Monitoring Overview**.
- **GuideLLM 결과 경로**: 매니저 노드의 `~/guidellm_bench/bench_<timestamp>_<target>/` 아래 `benchmarks.json`과 `summary.csv`가 생성된다.
- **타겟이 `DOWN`으로 표시될 때**: GPU 노드의 보안 그룹에서 `9101/TCP`가 열려 있는지 확인하고, GPU 노드에서 `sudo docker ps`로 `node-exporter`, `dcgm-exporter`(또는 `rocm-exporter`), `telegraf` 실행 여부를 점검한다.
