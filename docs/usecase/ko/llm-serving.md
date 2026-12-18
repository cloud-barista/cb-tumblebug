# 멀티클라우드 LLM 서빙 (vLLM, Ollama 및 Open WebUI)

> 🌐 **Language**: **한국어** | [English](../en/llm-serving.md) · [📚 전체 유스케이스 목록](README.md)

**이기종 멀티클라우드 GPU 인스턴스에 NVIDIA/AMD 드라이버, 고성능 vLLM 또는 경량 Ollama 추론 엔진, 통합 Open WebUI 포털 및 Netdata 실시간 모니터링을 자동 배포하는 유스케이스.**

- **스크립트 디렉토리**: [`scripts/usecases/llm/`](../../../scripts/usecases/llm/)
- **주요 스크립트**: `installGpuDriver.sh`, `installCudaDriver.sh`, `deployvLLM.sh`, `servevLLM.sh`, `deployOllama.sh`, `deployOpenWebUI.sh`, `deployNetdataMonitor.sh`, `llmServer.py` (`startServer.sh` / `statusServer.sh` / `stopServer.sh`)
- **CB-MapUI 카테고리**: `🤖 LLM (vLLM)`, `🤖 LLM (Ollama)`

---

## 개요

이 유스케이스는 여러 클라우드에 분산 배치된 GPU VM들을 CB-Tumblebug으로 통합 오케스트레이션하여 **자체 호스팅 LLM 서빙 플랫폼**을 구축한다. 프로덕션급 처리량과 OpenAI 호환 API·Tool Calling을 제공하는 **vLLM**과 Q4 양자화 기반으로 다수 모델을 빠르게 시험할 수 있는 **Ollama** 두 경로를 모두 지원하며, 단일 **Open WebUI** 화면에서 멀티클라우드 전체 GPU 노드의 모델을 동시에 선택·비교할 수 있다.

### 이 유스케이스의 의미와 가치

1. **이기종 GPU(NVIDIA CUDA & AMD ROCm) 자동 추상화**
   `installGpuDriver.sh`와 `deployvLLM.sh`는 실행 시점에 GPU 벤더를 자동 판별한다. NVIDIA의 경우 vGPU/분할 GPU(`--vgpu` 프로프라이어터리 드라이버 강제)와 다중 GPU NVSwitch/Fabric Manager까지 처리하며, AMD ROCm의 경우 호스트 `glibc` 버전에 맞는 사전 빌드 ROCm vLLM 휠을 자동 선택한다.
2. **멀티클라우드 병렬 모델 배분과 자동 집계 (`$$Func`)**
   CB-Tumblebug의 `$$Func(AssignTask(...))` 내장 함수를 사용하면 단일 명령으로 여러 클라우드의 GPU 노드마다 *서로 다른 모델*을 자동 분배하여 다운로드할 수 있으며, `$$Func(GetPublicIPs(label='accelerator=gpu'))`를 통해 모든 GPU 엔드포인트가 Open WebUI에 자동 연결된다.
3. **클라우드 실전 운영 장애 예방 설계**
   - AWS DLAMI, Azure `ubuntu-hpc` 등 GPU 드라이버가 이미 활성화된 이미지에서는 불필요한 재설치·재부팅을 자동 건너뜀.
   - `huggingface.co` 접근이 제한되는 리전(예: 중국 리전)을 감지하면 `hf-mirror.com`과 `HF_HUB_DISABLE_XET=1`로 자동 전환.
   - Gated 모델 토큰 누락 시 설치 전 즉시 실패(Fail-Fast), FlashInfer JIT 컴파일용 `nvcc`/`curand.h` 자동 설치, 모델 패밀리별 `--tool-call-parser` 자동 매핑.

---

## 아키텍처

```mermaid
flowchart TB
    User["최종 사용자 (웹 브라우저 / API 클라이언트)"]

    subgraph PortalNode["포털 / CPU 노드 (단독 또는 겸용)"]
        WebUI["Open WebUI 컨테이너<br/>:80/TCP"]
    end

    subgraph MultiCloudGPUs["멀티클라우드 GPU 노드 (레이블: accelerator=gpu)"]
        subgraph AWS["AWS (NVIDIA L4 / L40S)"]
            V1["vLLM :8000/v1<br/>또는 Ollama :3000"]
            N1["Netdata :19999"]
        end
        subgraph Azure["Azure (AMD V710 / NVIDIA H100)"]
            V2["vLLM (ROCm/CUDA) :8000/v1<br/>또는 Ollama :3000"]
            N2["Netdata :19999"]
        end
        subgraph GCP["GCP / Alibaba / IBM"]
            V3["vLLM :8000/v1<br/>또는 Ollama :3000"]
            N3["Netdata :19999"]
        end
    end

    User -->|"HTTP :80"| WebUI
    WebUI -->|"OPENAI_API_BASE_URLS 또는 OLLAMA_BASE_URLS<br/>($$Func(GetPublicIPs) 자동 해석)"| V1
    WebUI --> V2
    WebUI --> V3
    User -.->|"직접 OpenAI API 호출 :8000/v1"| V1
```

---

## 사전 요구사항 및 인프라 구성

- **OS**: Ubuntu 22.04 LTS 또는 24.04 LTS
- **노드 레이블**: GPU 노드에 `accelerator=gpu` 레이블을 부여하면 CB-MapUI 및 `$$Func(GetPublicIPs(label='accelerator=gpu'))`가 자동 인식함.
- **루트 디스크**: vLLM **100 GB 이상** 권장(설치 전 최소 12 GB 여유 필요), Ollama **50 GB 이상** 권장.
- **내장 인프라 템플릿**: `infra-aws-gpu-simple` (AWS L4 + L40S) 또는 `infra-usecase-llm-bench` (멀티 CSP NVIDIA + AMD GPU).
- **필요한 인바운드 보안 그룹 포트**:

| 포트 | 프로토콜 | 구성 요소 | 비고 |
|---|---|---|---|
| `8000` | TCP | **vLLM OpenAI API** | GPU 노드에서 개방 (Open WebUI 및 API 클라이언트 접속) |
| `3000` | TCP | **Ollama REST API** | Ollama 사용 시 GPU 노드에서 개방 (CB-Tumblebug 기본 포트 `:3000`) |
| `80` | TCP | **Open WebUI** | 포털 노드에서 개방 |
| `19999` | TCP | **Netdata 모니터** *(선택)* | 내 IP(`/32`)로 CIDR 제한 권장 |
| `5001` / `5000` | TCP | **레거시 `llmServer.py`** *(선택)* | Flask/LangChain 데모 사용 시에만 필요 |

---

## 실행 방법

### 방법 1: CB-MapUI를 통한 자동화 워크플로우 (권장)

#### 경로 A: vLLM 고성능 서빙 (`🤖 LLM (vLLM)`)

GPU Infra 선택 후 **Remote Command**에서 **`🤖 LLM (vLLM)`** 카테고리를 순서대로 실행한다.

| 단계 | CB-MapUI 프리셋 | 자동 타겟 레이블 | 역할 및 주요 파라미터 |
|---|---|---|---|
| **1** | `1. Install GPU Driver (auto-skips if active)` | `accelerator=gpu` | `installGpuDriver.sh` 실행 (NVIDIA/AMD 자동 감지, 분할 vGPU는 `NvidiaVgpu` 사용). |
| **2** | `2. Reboot Node` *(선택)* | `accelerator=gpu` | 드라이버가 새로 설치된 경우에만 실행. |
| **3** | `3. Check GPU Driver (NVIDIA/AMD)` | `accelerator=gpu` | `nvidia-smi` / `rocm-smi` 및 4-GPU 이상 시스템의 Fabric Manager 점검. |
| **4** | `4. Install vLLM` | `accelerator=gpu` | `deployvLLM.sh` 실행 (Python 3.12 `~/venv_vllm`, `uv`, CUDA/ROCm 휠, FlashInfer 헤더). |
| **5** | `5. Serve LLM Model` | `accelerator=gpu` | `servevLLM.sh` 실행 (24/48/80 GB VRAM별 `<VLLM_MODEL>` 프리셋, `<VLLM_HF_TOKEN>`, `<VLLM_GPU_UTIL>`, `<VLLM_CTX_LEN>`, `<VLLM_TOOL_PARSER>`). |
| **6** | `6. Install Monitoring` *(선택)* | *(전체/선택)* | Netdata 실시간 모니터(`:19999`) 설치. |
| **7** | `7. Install Open WebUI (vLLM)` | *(포털 노드 1대)* | `$$Func(GetPublicIPs(label='accelerator=gpu'))`로 모든 GPU 노드의 `:8000/v1` 주소를 자동 주입해 Open WebUI 배포. |

#### 경로 B: Ollama 다중 모델 서빙 (`🤖 LLM (Ollama)`)

**Remote Command**에서 **`🤖 LLM (Ollama)`** 카테고리를 선택한다.

1. **1~3단계**: GPU 드라이버 설치·검증 (vLLM과 동일).
2. **4단계**: `4. Install Ollama` — `deployOllama.sh` 실행(`OLLAMA_HOST=0.0.0.0:3000` systemd 구성).
3. **5단계**: `5. Pull LLM Model` — `OLLAMA_HOST=0.0.0.0:3000 ollama pull $$Func(AssignTask(task='<OLLAMA_MODELS>'))` 실행. 4개 VRAM 등급(`3-4B`, `7-14B`, `22-32B`, `70B+`)의 쉼표 구분 모델 목록에서 각 GPU 노드가 서로 다른 모델을 자동 분배받아 풀링한다.
4. **6단계** *(선택)*: `6. Install Monitoring` (Netdata).
5. **7단계**: `7. Install Open WebUI` — 모든 GPU 노드의 `:3000` 엔드포인트를 포트 `80`의 Open WebUI에 자동 연결.

> CB-MapUI의 **App Readiness 패널**이 실행 전 필요한 보안 그룹 포트(`8000`, `3000`, `80`, `19999`)와 루트 디스크 용량을 자동 검사하고 원클릭 개방을 지원한다.

---

### 방법 2: CB-Tumblebug REST API

```bash
export TB_ENDPOINT="http://localhost:1323/tumblebug"
export TB_AUTH="default:default"
export NS_ID="default"
export INFRA_ID="my-gpu-infra"

# 1. 모든 GPU 노드에 병렬로 vLLM 설치
curl -sS -u "$TB_AUTH" -X POST \
  "${TB_ENDPOINT}/ns/${NS_ID}/cmd/infra/${INFRA_ID}?labelSelector=accelerator=gpu&async=true" \
  -H "Content-Type: application/json" \
  -d '{"command":["curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/llm/deployvLLM.sh -o /tmp/deployvLLM.sh && bash /tmp/deployvLLM.sh"]}'

# 2. 모델 서빙 (Tool-Call 파서 자동 감지)
curl -sS -u "$TB_AUTH" -X POST \
  "${TB_ENDPOINT}/ns/${NS_ID}/cmd/infra/${INFRA_ID}?labelSelector=accelerator=gpu&async=true" \
  -H "Content-Type: application/json" \
  -d '{"command":["curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/llm/servevLLM.sh -o /tmp/servevLLM.sh && bash /tmp/servevLLM.sh --model Qwen/Qwen2.5-7B-Instruct"]}'

# 3. 포털 노드에 Open WebUI 배포 (모든 GPU 노드 IP 자동 연결)
curl -sS -u "$TB_AUTH" -X POST \
  "${TB_ENDPOINT}/ns/${NS_ID}/cmd/infra/${INFRA_ID}?nodeId=portal-1" \
  -H "Content-Type: application/json" \
  -d '{"command":["curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/llm/deployOpenWebUI.sh | bash -s -- vllm \"$$Func(GetPublicIPs(target=this, label='\''accelerator=gpu'\'', separator=;, prefix=http://, postfix=:8000/v1))\""]}'
```

---

### 방법 3: 대상 VM 직접 실행 (SSH)

```bash
# GPU 드라이버 설치 (NVIDIA/AMD 자동 감지, 분할 vGPU는 --vgpu 추가)
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/llm/installGpuDriver.sh -o /tmp/installGpuDriver.sh
bash /tmp/installGpuDriver.sh

# vLLM 설치 및 모델 서빙
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/llm/deployvLLM.sh -o /tmp/deployvLLM.sh
bash /tmp/deployvLLM.sh
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/llm/servevLLM.sh -o /tmp/servevLLM.sh
bash /tmp/servevLLM.sh --model Qwen/Qwen2.5-7B-Instruct --ctx-len 32768

# 또는 Ollama 배포
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/llm/deployOllama.sh | sh
OLLAMA_HOST=0.0.0.0:3000 ollama pull qwen2.5:7b

# Open WebUI 배포 (복수 백엔드 URL은 세미콜론 ';'으로 구분)
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/llm/deployOpenWebUI.sh | bash -s -- vllm "http://<GPU1_IP>:8000/v1;http://<GPU2_IP>:8000/v1"
```

---

## 스크립트 구성 및 주요 옵션

| 스크립트 | 역할 | 주요 옵션 |
|---|---|---|
| [`installGpuDriver.sh`](../../../scripts/usecases/llm/installGpuDriver.sh) | NVIDIA CUDA 및 AMD ROCm 통합 드라이버 + Container Toolkit 설치 (멱등 실행). | `--gpu nvidia\|amd`, `--vgpu`, `--force`, `--no-reboot`, `--with-toolkit`, `--driver-only`, `--cuda-version VER`, `--rocm-version VER` |
| [`installCudaDriver.sh`](../../../scripts/usecases/llm/installCudaDriver.sh) | NVIDIA 전용 드라이버 + Container Toolkit 설치 (`installGpuDriver.sh`의 레거시 버전). | `--with-toolkit`, `--no-reboot`, `--driver-only` |
| [`deployvLLM.sh`](../../../scripts/usecases/llm/deployvLLM.sh) | Python 3.12 가상환경(`~/venv_vllm`), `uv`, CUDA 또는 glibc 호환 ROCm vLLM 휠, FlashInfer용 `nvcc`/`curand.h` 설치. | `--hf-token TOKEN`, `--version VER` |
| [`servevLLM.sh`](../../../scripts/usecases/llm/servevLLM.sh) | vLLM OpenAI 서버 기동/모델 교체, HF 접근성 사전 검증, 미러 자동 전환, 멀티 GPU TP, Tool 파서 자동 설정. | `--model MODEL`, `--host`, `--port` (`8000`), `--hf-token`, `--gpu-util`, `--ctx-len`, `--tp`, `--tool-parser`, `--no-tools`, `--enforce-eager`, `--restart`, `--check-access` |
| [`deployOllama.sh`](../../../scripts/usecases/llm/deployOllama.sh) | `0.0.0.0:3000`에 바인딩된 Ollama systemd 서비스 설치. | *(없음)* |
| [`deployOpenWebUI.sh`](../../../scripts/usecases/llm/deployOpenWebUI.sh) | Docker 설치 후 포트 `80`으로 `ghcr.io/open-webui/open-webui:main` 컨테이너 실행. | `<ollama\|vllm\|openai> <url[;url2...]> [api_key]` |
| [`deployNetdataMonitor.sh`](../../../scripts/usecases/llm/deployNetdataMonitor.sh) | Netdata 실시간 시스템 모니터링 에이전트(`:19999`) 설치. | *(없음)* |
| [`llmServer.py`](../../../scripts/usecases/llm/llmServer.py) + `startServer.sh` / `statusServer.sh` / `stopServer.sh` | 레거시 Flask + Flasgger + LangChain vLLM REST 데모 (`:5000`/`:5001`, `/status`, `/query`). | `--ip`, `--port`, `--model`, `--token` |

---

## 검증 및 트러블슈팅

```bash
# vLLM OpenAI API 테스트
curl -s http://<GPU_IP>:8000/v1/models | jq .
curl -s http://<GPU_IP>:8000/v1/chat/completions \
  -H "Content-Type: application/json" \
  -d '{"model":"Qwen/Qwen2.5-7B-Instruct","messages":[{"role":"user","content":"안녕하세요, Cloud-Barista!"}]}' | jq .

# 로그 및 서비스 확인
tail -n 100 ~/vllm-serve.log
sudo systemctl status ollama netdata --no-pager
sudo docker logs --tail 50 open-webui
```

- **Open WebUI에서 `tool_choice="auto"` 400 오류 발생 시**: `servevLLM.sh`는 기본적으로 `--enable-auto-tool-choice`와 모델별 `--tool-call-parser`를 자동 설정한다. `--no-tools`를 제거하거나 모델에 맞는 파서(`hermes`, `llama3_json`, `mistral` 등)를 명시한다.
- **분할 vGPU 인스턴스(예: AWS `g6f`) 드라이버 오류 시**: 오픈 커널 모듈은 vGPU를 지원하지 않으므로 `installGpuDriver.sh --vgpu` (CB-MapUI `NvidiaVgpu`)로 프로프라이어터리 드라이버를 설치한다.
- **실행 중인 GPU의 모델 교체**: `servevLLM.sh --model <새 모델>`을 다시 실행하면 기존 vLLM 프로세스와 고아 `VLLM::EngineCore` 프로세스를 자동 정리하여 VRAM을 완전히 회수한 뒤 새 모델을 적재한다.
