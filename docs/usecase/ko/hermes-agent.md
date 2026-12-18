# Hermes Agent 멀티클라우드 PoC

> 🌐 **Language**: **한국어** | [English](../en/hermes-agent.md) · [📚 전체 유스케이스 목록](README.md)

**Cloud-Barista(CB-Tumblebug 및 CB-MapUI)를 활용하여 복수의 클라우드 프로바이더 환경에서 자율 에이전트형 AI(Agentic AI) 워크로드를 재현 가능하게 배포·운영하는 PoC 가이드.**

- **핵심 스크립트**: [`scripts/usecases/llm/deployHermesAgent.sh`](../../../scripts/usecases/llm/deployHermesAgent.sh)
- **연계 스크립트**: [`scripts/usecases/llm/deployvLLM.sh`](../../../scripts/usecases/llm/deployvLLM.sh) (`all` / `vllm-only` 모드에서 자동 호출)
- **CB-MapUI 프리셋**: `🤖 LLM (vLLM) → Deploy Hermes Agent` (올인원 GPU 노드) 및 `🚀 KServe (LLM Serving) → 9. Deploy Hermes Agent` (KServe 분리형 모드)

---

## 📑 목차

1. [Hermes Agent란 무엇인가?](#hermes-agent란-무엇인가)
2. [이 유스케이스의 의미와 멀티클라우드 가치](#이-유스케이스의-의미와-멀티클라우드-가치)
3. [배포 토폴로지 및 아키텍처](#배포-토폴로지-및-아키텍처)
4. [`deployHermesAgent.sh` 내부 동작 상세](#deployhermesagentsh-내부-동작-상세)
5. [사전 요구사항 및 GPU/리소스 산정 가이드](#사전-요구사항-및-gpu리소스-산정-가이드)
6. [실행 방법](#실행-방법)
   - [방법 1: CB-MapUI를 통한 자동화 배포 (권장)](#방법-1-cb-mapui를-통한-자동화-배포-권장)
   - [방법 2: CB-Tumblebug REST API 원격 명령 실행](#방법-2-cb-tumblebug-rest-api-원격-명령-실행)
   - [방법 3: 대상 VM에서 직접 실행 (SSH)](#방법-3-대상-vm에서-직접-실행-ssh)
7. [스크립트 옵션 레퍼런스](#스크립트-옵션-레퍼런스)
8. [자동 구성되는 내장 스킬·메모리 및 외부 채널 연동](#자동-구성되는-내장-스킬메모리-및-외부-채널-연동)
9. [검증, 운영 및 트러블슈팅](#검증-운영-및-트러블슈팅)

---

## Hermes Agent란 무엇인가?

**[Hermes Agent](https://github.com/NousResearch/hermes-agent)**는 **Nous Research**가 개발한 오픈소스(MIT 라이선스) 기반의 **자가 개선형 자율 AI 에이전트(Self-Improving Autonomous AI Agent) 런타임**이다. 단순한 일회성 채팅 래퍼나 IDE 내 보조 도구와 달리, 서버에 상시 구동되면서 세션 간 기억을 유지하고 반복 작업을 재사용 가능한 절차(Skill)로 학습하며 다양한 메신저·API 채널을 통해 사용자와 상호작용하도록 설계되었다.

### Hermes Agent의 핵심 특징

| 기능 영역 | 설명 |
|---|---|
| **자가 개선형 절차 스킬 (Dynamic Skills)** | 복잡한 다단계 작업 경험과 운영 절차를 마크다운 기반의 **스킬**(`~/.hermes/skills/**/SKILL.md`)로 축적·재사용하여 시간이 지날수록 에이전트의 수행 정확도를 높임. |
| **세션 간 영구 메모리 (Persistent Memory)** | 사용자 선호, 운영 규칙, 과거 작업 컨텍스트를 `~/.hermes/memories/MEMORY.md` 및 시맨틱 메모리에 저장하여 재부팅이나 신규 세션에서도 문맥을 유지함. |
| **멀티 플랫폼 게이트웨이 (`hermes gateway`)** | 백그라운드 데몬으로 동작하며 Discord, Telegram, WhatsApp, 네이티브 `ntfy` 알림, 주기적 크론(Cron) 작업, OpenAI 호환 HTTP API 서버를 동시에 통합 처리함. |
| **웹 대시보드 & TUI (`hermes dashboard`)** | WebSocket 기반의 실시간 웹 채팅 UI, 세션 추적, 런타임 상태 모니터링을 제공함. |
| **모델 독립적 OpenAI 호환 백엔드** | 자체 호스팅 오픈웨이트 추론 엔진(**vLLM**, **KServe**, **Ollama**)과 외부 API를 모두 지원하며, 다양한 LLM의 Tool Calling 파서(`hermes`, `llama3_json`, `mistral` 등)와 결합됨. |
| **확장 가능한 도구 생태계** | 셸 명령 실행, 파일 제어, 웹 검색(Tavily), 푸시 알림(ntfy), 스케줄링, MCP 연동 등을 벤더 종속 없이 구성할 수 있음. |

---

## 이 유스케이스의 의미와 멀티클라우드 가치

자체 호스팅 오픈웨이트 LLM 기반의 자율 AI 에이전트를 실사용 수준으로 배포하려면 GPU 드라이버, Python/CUDA 런타임, Tool Calling 파서를 포함한 vLLM 서빙, Node.js 기반 대시보드 빌드, 재부팅 복구용 `systemd` 데몬, WebSocket을 지원하는 `nginx` 리버스 프록시, 시크릿 관리, 메신저·알림 채널 연동까지 수많은 계층을 일관되게 조합해야 한다.

**Hermes Agent 멀티클라우드 PoC**는 **Cloud-Barista(CB-Tumblebug + CB-MapUI)** 위에서 에이전트형 AI 워크로드를 운영할 때 다음과 같은 전략적·기술적 가치를 실증한다.

1. **멀티클라우드 전반의 완전한 재현성 (Reproducibility)**
   동일한 인프라 모델과 단일 스크립트(`deployHermesAgent.sh`)만으로 AWS, Azure, GCP, Alibaba Cloud, IBM Cloud, 온프레미스 OpenStack 등 이기종 CSP 어디에나 동일한 Hermes Agent + vLLM 환경을 수분~십여 분 내에 재현할 수 있다.
2. **GPU 수급 불안정 극복 및 클라우드 종속 탈피**
   L4, L40S, A100, H100 같은 고성능 GPU 인스턴스는 리전·CSP별 재고 편차와 단가 차이가 매우 크다. CB-Tumblebug의 통합 인프라 프로비저닝 및 스펙 추천 기능과 결합하면 가용하고 비용 효율적인 클라우드에 GPU를 즉시 확보하고 동일한 에이전트를 투입할 수 있다.
3. **데이터 주권 및 프라이빗 에이전트 운영 (Sovereign AI)**
   오픈웨이트 LLM(vLLM/KServe)과 Hermes Agent를 사용자가 제어하는 클라우드 인프라에 직접 배포하므로, 대화 기록·도구 실행 결과·내부 메모리와 스킬이 외부 상용 API로 유출되지 않는다.
4. **올인원(Colocated) 및 제어/추론 분리형(Decoupled) 아키텍처 모두 검증**
   `--mode all`, `--mode hermes-only`, `--mode vllm-only` 옵션을 통해 단일 GPU VM 올인원 구성뿐만 아니라, 경량 CPU 노드(또는 K8s 컨트롤 플레인)에서 Hermes Agent를 구동하고 별도의 GPU 추론 클러스터(원격 vLLM 또는 KServe)를 호출하는 **크로스 클라우드 분리형 구성**도 지원한다.
5. **Day-2 운영까지 고려된 에이전트 부트스트래핑**
   단순 설치에 그치지 않고, 재부팅 시 자동 복구되는 `systemd` 서비스 구성, Hugging Face 토큰의 비영구 메모리 정리, 그리고 배포 직후부터 에이전트가 스스로 알림을 보내고 LLM 상태를 점검할 수 있는 **내장 DevOps 스킬(`notify-ntfy`, `checkllm`)**까지 자동 주입한다.

---

## 배포 토폴로지 및 아키텍처

### 토폴로지 A: 올인원 GPU 노드 (`--mode all`, 기본값)

단일 멀티클라우드 GPU VM 위에 vLLM 추론 서버와 Hermes Agent 스택 전체를 함께 배포한다.

```mermaid
flowchart LR
    subgraph Client["사용자 및 외부 연동 채널"]
        Browser["웹 브라우저"]
        Discord["Discord 채널"]
        APIUser["OpenAI 호환 API 클라이언트"]
        NtfySub["ntfy 알림 구독자"]
        Tavily["Tavily 웹 검색 API"]
    end

    subgraph CloudVM["멀티클라우드 GPU 노드 (CB-Tumblebug Infra)"]
        Nginx["nginx 리버스 프록시<br/>:9120/TCP (WebSocket 지원)"]
        Dash["hermes-dashboard.service<br/>127.0.0.1:9119 (Vite UI + TUI)"]
        GW["hermes-gateway.service<br/>:8642/TCP (API + 채널 + Cron)"]
        Skills["~/.hermes/<br/>config.yaml, .env, MEMORY.md<br/>내장 스킬: notify-ntfy, checkllm"]
        VLLM["vllm.service<br/>:8000/TCP (/v1 + tool-call-parser)"]
        GPU["NVIDIA / AMD GPU"]
    end

    Browser -->|"HTTP / WS :9120"| Nginx
    Nginx -->|"proxy_pass :9119"| Dash
    Dash <--> GW
    Discord <-->|"Bot Gateway"| GW
    APIUser -->|"Bearer API_SERVER_KEY :8642/v1"| GW
    GW -->|"알림 푸시"| NtfySub
    GW <-->|"실시간 웹 검색"| Tavily
    GW --- Skills
    GW -->|"http://127.0.0.1:8000/v1"| VLLM
    VLLM --> GPU
```

### 토폴로지 B: 분리형 에이전트 + 외부 vLLM / KServe (`--mode hermes-only --skip-vllm`)

CPU 노드 또는 Kubernetes 컨트롤 플레인에 Hermes Agent만 배포하고, 추론은 동일 클러스터의 KServe(`http://localhost:30800/openai/v1`) 또는 다른 클라우드의 원격 vLLM GPU 노드로 위임한다.

```mermaid
flowchart LR
    User["사용자 (브라우저 / Discord / API)"] -->|"Port 9120 / 8642"| HermesNode

    subgraph HermesNode["CPU 노드 또는 K8s 컨트롤 플레인 (--mode hermes-only)"]
        Nginx2["nginx :9120"] --> Dash2["Hermes Dashboard :9119"]
        GW2["Hermes Gateway :8642"]
    end

    subgraph InferencePlane["추론 플레인 (동일 또는 타 클라우드)"]
        KServe["KServe InferenceService<br/>http://localhost:30800/openai/v1"]
        RemoteVLLM["원격 GPU VM vLLM<br/>http://&lt;GPU_IP&gt;:8000/v1"]
        Ollama["선택적 Ollama 비교 엔드포인트<br/>http://&lt;OLLAMA_IP&gt;:3000/v1"]
    end

    GW2 -->|"--vllm-base-url"| KServe
    GW2 -.->|"또는 원격 vLLM"| RemoteVLLM
    GW2 -.->|"--ollama-base-url"| Ollama
```

---

## `deployHermesAgent.sh` 내부 동작 상세

`deployHermesAgent.sh`는 `set -Eeuo pipefail`과 오류 트랩을 적용해 안전하게 단계별 배포를 수행하며, 전체 실행 로그를 `/tmp/hermes-agent-deploy-<타임스탬프>.log`에 기록하고 단계별 소요 시간 요약표를 출력한다.

| 단계 | 작업 항목 | 내부 동작 및 엔지니어링 포인트 |
|---|---|---|
| **0. 초기화** | 인자 파싱 및 시크릿 보호 | `--run-as-user`(MapUI 기본 `cb-user`) 확인. 별도 지정이 없으면 `HERMES_CONTEXT_LENGTH`를 vLLM의 `--ctx-len`과 자동 동기화. `--hermes-api-key`가 비어 있거나 16자 미만이면 Hermes 보안 정책에 맞는 강력한 `hermes-<uuid>` 키를 자동 생성. |
| **1. OS 의존성** | 시스템 패키지 설치 | 비대화형 `apt-get`으로 `curl`, `jq`, `nginx`, `openssl`, `gnupg`, `python3-venv`, `python3-yaml`, `build-essential`, `cmake`, `ninja-build`(JIT 컴파일 필수), `lsof`, `net-tools` 설치. |
| **2. vLLM 설치** *(생략 가능)* | `deployvLLM.sh` 연동 | [`deployvLLM.sh`](../../../scripts/usecases/llm/deployvLLM.sh)를 내려받아 `~<user>/venv_vllm`에 설치(`--vllm-version` 고정 지원) 후 소유권을 `--run-as-user`로 복원. |
| **3. 모델 사전 다운로드** *(선택)* | Gated HF 모델 사전 캐싱 | `--hf-token` 또는 `--hf-token-file` 제공 시 디스크 여유 공간을 점검(80 GB 미만 경고)하고, `HF_XET_HIGH_PERFORMANCE=1`로 `snapshot_download`를 최대 3회 재시도. **완료 직후 환경변수에서 HF 토큰을 즉시 소거**하여 systemd 유닛이나 셸 프로파일에 토큰이 남지 않도록 보호. |
| **4. vLLM 서비스** | `vllm.service` 구성 및 헬스체크 | `/etc/systemd/system/vllm.service` 생성(`--trust-remote-code`, `--max-model-len`, `--gpu-memory-utilization 0.88`, `--max-num-batched-tokens 4096`, `--enable-auto-tool-choice --tool-call-parser hermes`). `/v1/models` 200 응답을 대기하면서 로그에서 OOM·디스크 부족·`ninja` 누락 등 치명적 오류를 **즉시 감지(Fail-Fast)**하여 불필요한 대기 방지. |
| **5. Hermes 설치** | Hermes Agent CLI 설치 | `NousResearch/hermes-agent` 공식 설치 스크립트를 `--run-as-user` 권한으로 실행(`~/.local/bin/hermes`), `/usr/local/bin/hermes` 심볼릭 링크 생성. |
| **6. 웹 UI 빌드** | Dashboard 프론트엔드 빌드 | Node.js 20 이상 여부 확인(미만 시 NodeSource로 Node.js 22 LTS 자동 설치) 후 `~/.hermes/hermes-agent/web`에서 Vite 빌드 수행(`hermes_cli/web_dist/index.html` 검증). |
| **7. 환경 변수** | `~/.hermes/.env` (`0600`) | OpenAI 호환 API 서버(`API_SERVER_ENABLED/HOST/PORT/KEY`), 게이트웨이 접근 정책, 네이티브 `ntfy` 설정, Discord 봇 토큰·홈 채널, Tavily API 키 기록. |
| **8. YAML 설정** | `~/.hermes/config.yaml` (`0600`) | `model`(`provider: custom`, `base_url`, `context_length`, `max_tokens`), `max_turns`(90), `platforms.api_server`(구버전 호환용 최상위 키 병행), `providers.custom` 타임아웃(`300s`/`60s`), 선택적 `ollama_fallback`, `platforms.ntfy` 설정 병합. |
| **9. 내장 스킬** | `notify-ntfy` & `checkllm` 생성 | `~/.hermes/scripts/notify_ntfy.sh`, `~/.hermes/skills/devops/notify-ntfy/SKILL.md`, `~/.hermes/memories/MEMORY.md` 알림 정책 힌트 및 `~/.hermes/skills/devops/checkllm/SKILL.md` 자동 생성. |
| **10. 데몬 등록** | Hermes systemd 서비스 활성화 | `hermes-gateway.service`(`hermes gateway run`)와 `hermes-dashboard.service`(`hermes dashboard --host 127.0.0.1 --port 9119 --tui --no-open`)를 등록·기동하여 재부팅 자동 복구 보장. |
| **11. 프록시** | `nginx` 리버스 프록시 (`:9120 → :9119`) | WebSocket 업그레이드 헤더(`Upgrade`, `Connection "upgrade"`), `proxy_buffering off`, 3600초 타임아웃을 설정. WebSocket 흐름이 깨지는 것을 방지하기 위해 기본 Basic Auth는 비활성화하며, 클라우드 보안 그룹(CIDR)으로 접근 통제 권장. |
| **12. 검증·요약** | 헬스체크 및 MapUI 마커 출력 | `:8642/health`, `:9119/api/status`, `:9120/api/status` HTTP 200 검증, 완료 ntfy 알림 발송, 단계별 소요 시간 요약 및 CB-MapUI 클릭형 마커(`$$ENDPOINT[...]`, `$$FILEPATH[...]`) 출력. |

---

## 사전 요구사항 및 GPU/리소스 산정 가이드

### 1. 컴퓨팅, GPU 및 스토리지

- **OS**: `systemd` 기반 Ubuntu 22.04 LTS 또는 24.04 LTS
- **GPU 드라이버 (올인원 모드)**: NVIDIA 또는 AMD ROCm 드라이버가 설치되어 있어야 함. 일반 OS 이미지라면 먼저 `installGpuDriver.sh`를 실행(CB-MapUI: `🤖 LLM (vLLM) → 1. Install GPU Driver` → `2. Reboot Node` → `3. Check GPU Driver`).
- **루트 디스크**: **100 GB 이상 권장** (30B FP8 모델 다운로드 시 모델 가중치 + Hugging Face Xet 임시 재구성 파일로 약 64 GB 이상 일시 소요).
- **내장 CB-Tumblebug 인프라 템플릿** (`make init` 시 `system` 네임스페이스에 자동 적재):
  - 단일 CSP GPU 테스트: `infra-aws-gpu-simple` (AWS L4 + L40S, `accelerator=gpu` 레이블, 100 GB 디스크)
  - 멀티클라우드 이기종 GPU 테스트: `infra-usecase-llm-bench` (Alibaba A10/L20, AWS L4/L40S, Azure AMD V710, GCP L4 등, 200 GB 디스크)
  - K8s + KServe 분리형 테스트: `infra-usecase-k8s-ai` (`role=control` + `accelerator=gpu,role=node` + `role=node`)

### 2. GPU VRAM별 모델 및 컨텍스트 길이 권장 조합

> **기본값 주의**: CLI에서 인자 없이 직접 실행할 때의 기본값은 `Qwen/Qwen3-30B-A3B-Instruct-2507-FP8` 및 `--ctx-len 65536`(48~80 GB GPU 기준)이다. 반면 **CB-MapUI**는 24 GB GPU에서도 바로 동작하도록 `Qwen/Qwen2.5-7B-Instruct` 및 `CTX_LEN=32768`을 기본값으로 사용한다. 보유 GPU VRAM에 맞춰 아래 조합을 선택하라.

| GPU 등급 | VRAM | 에이전트 Tool-Calling 권장 모델 | 권장 `--ctx-len` |
|---|---|---|---|
| **NVIDIA L4 / A10G** | 24 GB | `microsoft/Phi-4-mini-instruct` (~8 GB BF16)<br/>`Qwen/Qwen2.5-7B-Instruct` (~14 GB BF16)<br/>`Qwen/Qwen3-8B` (~16 GB BF16) | `16384` – `32768` |
| **NVIDIA L40S / L20** | 48 GB | `Qwen/Qwen2.5-14B-Instruct` (~14 GB FP8)<br/>`Qwen/Qwen3-14B` (~14 GB FP8)<br/>`Qwen/Qwen3-30B-A3B-Instruct-2507-FP8` (~30 GB FP8) | `32768` – `65536` |
| **NVIDIA A100 / H100** | 80 GB | `Qwen/Qwen3-30B-A3B-Instruct-2507-FP8` (~30 GB)<br/>`Qwen/Qwen2.5-32B-Instruct` (~32 GB FP8)<br/>`meta-llama/Llama-3.3-70B-Instruct` 🔒 (~70 GB FP8, H100)<br/>`Qwen/Qwen2.5-72B-Instruct` (~72 GB FP8, H100) | `65536` – `131072` |

*(🔒 표시는 Hugging Face 라이선스 승인 및 `--hf-token`이 필요한 Gated 모델)*

### 3. 필요한 인바운드 보안 그룹(Security Group) 포트

| 포트 | 프로토콜 | 서비스 | 보안 권장 사항 |
|---|---|---|---|
| `9120` | TCP | **Hermes Dashboard** (nginx 프록시) | 웹 UI 접속 필수. WebSocket 호환성을 위해 Basic Auth가 꺼져 있으므로 **내 IP(`/32`)로 CIDR 제한 강력 권장**. |
| `8000` | TCP | **vLLM OpenAI API** | 외부 클라이언트나 Open WebUI에서 vLLM을 직접 호출할 경우 개방 (로컬 Hermes만 사용 시 폐쇄 가능). |
| `8642` | TCP | **Hermes OpenAI 호환 API** | 외부 클라이언트가 Hermes API를 직접 호출할 경우 개방 (`API_SERVER_KEY` Bearer 인증 적용). |

> **CB-MapUI 자동 점검**: `HermesAgent` 프리셋을 선택하면 **App Readiness 패널**이 보안 그룹 포트(`9120`, `8000`)와 루트 디스크 크기(`≥ 100 GB`)를 자동 검사하며, 버튼 한 번으로 필요한 포트(My IP `/32` 제한 포함)를 개방할 수 있다.

---

## 실행 방법

### 방법 1: CB-MapUI를 통한 자동화 배포 (권장)

CB-MapUI는 **올인원 GPU 모드**와 **KServe 연계 모드** 모두에 대해 파라미터 폼, VRAM별 모델 프리셋, 레이블 자동 타겟팅, 포트 점검, 실시간 SSE 로그 스트리밍을 통합 제공한다.

#### 시나리오 1A: 올인원 GPU 노드 배포

1. **GPU 인프라 프로비저닝**: `accelerator=gpu` 레이블과 100 GB 이상 루트 디스크를 가진 GPU 인프라를 생성한다(`infra-aws-gpu-simple` 템플릿 또는 **Autopilot Provision** 활용).
2. **Remote Command 창 열기**: 지도에서 해당 Infra를 선택하고 **Remote Command**를 연다.
3. **GPU 드라이버 준비** (AWS DLAMI, Azure `ubuntu-hpc` 등 사전 설치 이미지는 생략 가능):
   - **`🤖 LLM (vLLM)`** 카테고리 선택.
   - **`1. Install GPU Driver (auto-skips if active)`** → *(신규 설치 시)* **`2. Reboot Node`** → **`3. Check GPU Driver (NVIDIA/AMD)`** 순서로 실행.
4. **Hermes Agent 프리셋 선택 및 파라미터 입력**:
   - **`🤖 LLM (vLLM)`** 카테고리에서 **`Deploy Hermes Agent`** 클릭.
   - 대상 레이블(`accelerator=gpu`)이 자동 선택되고 상단에 통합 **Parameters** 패널이 나타난다:
     - `HERMES_MODEL`: VRAM별 드롭다운 프리셋 선택(기본 `Qwen/Qwen2.5-7B-Instruct`) 또는 직접 입력.
     - `CTX_LEN`: 컨텍스트 길이 프리셋 선택(기본 `32768`).
     - `VLLM_VERSION`: 선택 사항(비워두면 최신 버전).
     - `HERMES_API_KEY`: 마스킹 입력(비워두면 강력한 키 자동 생성).
     - `HF_TOKEN`: Gated 모델 사용 시 입력(마스킹 처리).
     - `DISCORD_TOKEN`, `DISCORD_HOME_CHANNEL`, `DISCORD_HOME_CHANNEL_NAME`: Discord 봇 연동 시 입력.
     - `NTFY_TOPIC`: 본인 고유의 ntfy 토픽 이름으로 변경 권장.
     - `TAVILY_API_KEY`: 웹 검색 기능 활성화 시 입력.
5. **보안 그룹 및 디스크 준비 상태 확인**: 포트 점검 패널에서 `9120/TCP`(및 필요 시 `8000/TCP`)가 닫혀 있다면 원클릭으로 개방한다.
6. **비동기(Async SSE) 실행**: 실행 버튼을 누르면 실시간 로그가 스트리밍되며, 완료 후 출력 하단의 **`Hermes Dashboard`** 링크(`http://<PUBLIC_IP>:9120/chat`)를 클릭해 바로 에이전트와 대화할 수 있다.

#### 시나리오 1B: KServe 추론 엔드포인트 기반 분리형 배포

이미 K8s + KServe로 LLM을 서빙 중이라면([KServe 모델 서빙 가이드](kserve-model-serving.md) 참조):
1. **`6. Serve LLM Model`** 단계에서 NodePort `30800`으로 모델이 노출되어 있는지 확인한다.
2. **`🚀 KServe (LLM Serving)`** 카테고리에서 **`9. Deploy Hermes Agent (uses KServe endpoint)`**를 선택한다.
3. CB-MapUI가 자동으로 `role=control` 노드를 타겟팅해 `--mode hermes-only --skip-vllm --vllm-base-url http://localhost:30800/openai/v1 --model "${MODEL##*/}"` 형태로 실행한다.
4. 컨트롤 플레인 보안 그룹에서 `9120/TCP`를 개방하고 `http://<CONTROL_PLANE_IP>:9120/chat`에 접속한다.

---

### 방법 2: CB-Tumblebug REST API 원격 명령 실행

모델 다운로드 및 대시보드 빌드가 포함되므로 `?async=true` 모드로 실행하는 것을 권장한다.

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

응답으로 받은 `xRequestId`를 사용해 실시간 SSE 로그를 구독할 수 있다:

```bash
curl -N -u "$TB_AUTH" \
  "${TB_ENDPOINT}/ns/${NS_ID}/cmd/infra/${INFRA_ID}/stream/<xRequestId>"
```

---

### 방법 3: 대상 VM에서 직접 실행 (SSH)

#### GPU VM 올인원 배포 (Discord + ntfy + Tavily 전체 연동)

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

#### 크로스 클라우드 분리형 배포 (외부 vLLM 엔드포인트 연결)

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

## 스크립트 옵션 레퍼런스

### 기본 및 실행 모드 옵션

| 옵션 | 기본값 | 설명 |
|---|---|---|
| `--mode all\|hermes-only\|vllm-only` | `all` | vLLM+Hermes 통합, Hermes 단독, vLLM 단독 모드 선택. |
| `--run-as-user USER` | `$SUDO_USER` / `$USER` | `venv_vllm`, `~/.hermes` 소유 및 systemd 실행 계정 (CB-Tumblebug 노드는 `cb-user` 권장). |
| `--skip-vllm` / `--skip-hermes` | `false` | vLLM 또는 Hermes 단계를 개별 건너뜀. |
| `--public-ip IP` | 자동 감지 | 요약 출력에 표시할 공인 IP 수동 지정. |
| `--no-services` | `false` | 설정과 유닛 파일만 생성하고 서비스 기동·헬스체크 생략. |

### vLLM 및 모델 옵션

| 옵션 | 기본값 | 설명 |
|---|---|---|
| `--model MODEL` | `Qwen/Qwen3-30B-A3B-Instruct-2507-FP8` | Hugging Face 모델 ID (KServe 분리형 모드에서는 서빙된 모델 이름). |
| `--vllm-version VERSION` | *(최신)* | 특정 vLLM 버전 고정 (예: `0.8.5`). |
| `--hf-token TOKEN` / `--hf-token-file PATH` | *(비어 있음)* | Gated 모델 사전 다운로드용 HF 토큰 (다운로드 완료 후 메모리에서 즉시 제거). |
| `--vllm-host HOST` / `--vllm-port PORT` | `0.0.0.0` / `8000` | vLLM 바인딩 주소 및 포트. |
| `--vllm-base-url URL` | `http://127.0.0.1:<port>/v1` | Hermes가 호출할 OpenAI 호환 API 기본 URL. |
| `--vllm-api-key VALUE` | `EMPTY` | vLLM 백엔드 호출 시 사용할 API 키. |
| `--ctx-len TOKENS` | `65536` | vLLM `--max-model-len` (별도 지정 없으면 Hermes `context_length`와 자동 동기화). |
| `--gpu-util FLOAT` | `0.88` | vLLM `--gpu-memory-utilization` 비율. |
| `--max-batched-tokens TOKENS` | `4096` | vLLM `--max-num-batched-tokens`. |
| `--tool-call-parser NAME` / `--no-tool-call-parser` | `hermes` | vLLM Tool-Call 파서 지정 (`--enable-auto-tool-choice` 동시 활성화). |
| `--vllm-health-timeout SECONDS` | `1800` | vLLM 초기 기동 및 모델 로딩 최대 대기 시간(초). |
| `--ollama-base-url URL` / `--ollama-model MODEL` | *(비어 있음)* / `qwen3:30b` | 비교·대체용 Ollama 엔드포인트 (`config.yaml` 및 `checkllm` 스킬에 반영). |

### Hermes, 게이트웨이, 대시보드 및 외부 채널 옵션

| 옵션 | 기본값 | 설명 |
|---|---|---|
| `--hermes-context-length TOKENS` | `--ctx-len` 추종 | Hermes `model.context_length` 개별 덮어쓰기. |
| `--hermes-max-tokens TOKENS` | `4096` | 턴당 최대 생성 토큰 수. |
| `--hermes-api-port PORT` | `8642` | Hermes OpenAI 호환 API 포트 (`0.0.0.0:8642`). |
| `--hermes-api-key KEY` | 자동 생성 | Hermes API Bearer 인증 키 (16자 이상 강제). |
| `--max-turns N` | `90` | 단일 작업당 최대 도구 호출 턴 수. |
| `--provider-timeout-seconds N` / `--provider-stale-timeout-seconds N` | `300` / `60` | LLM 요청 및 스트리밍 정체 타임아웃(초). |
| `--dashboard-port PORT` / `--nginx-port PORT` | `9119` / `9120` | 로컬 대시보드 포트 및 외부 nginx 프록시 포트. |
| `--discord-token TOKEN` | *(비어 있음)* | Discord 봇 토큰. |
| `--discord-home-channel ID` / `--discord-home-channel-name NAME` | *(비어 있음)* / `hermes-bot` | Discord 기본 채널 ID 및 이름. |
| `--discord-allowed-users CSV` / `--gateway-allow-all-users true\|false` | *(비어 있음)* / `true` | 게이트웨이 허용 사용자 제어 (공유 서버에서는 `false` + 허용 ID 지정 권장). |
| `--ntfy-topic TOPIC` | `etri-son-hermes-agent` | **반드시 본인 고유의 토픽명으로 변경 권장** (`[a-zA-Z0-9_-]+`). |
| `--ntfy-native true\|false` / `--ntfy-allow-inbound true\|false` | `true` / `false` | 네이티브 ntfy 게이트웨이 활성화 및 인바운드 명령 수신 허용 여부. |
| `--ntfy-server-url URL` / `--ntfy-token TOKEN` / `--ntfy-markdown true\|false` | `https://ntfy.sh` / *(비어 있음)* / `true` | 자체 호스팅(또는 CB-Tumblebug Notifier) ntfy 서버 URL·토큰 및 마크다운 설정. |
| `--tavily-api-key KEY` | *(비어 있음)* | 실시간 웹 검색을 위한 Tavily API 키. |

---

## 자동 구성되는 내장 스킬·메모리 및 외부 채널 연동

이 PoC 스크립트의 돋보이는 점은 설치 직후부터 에이전트가 실전 운영 능력을 갖추도록 `~/.hermes/` 내부를 자동 부트스트래핑한다는 것이다.

1. **`notify-ntfy` 스킬 + 헬퍼 스크립트 + 영구 메모리 정책**
   - `~/.hermes/scripts/notify_ntfy.sh`와 `~/.hermes/skills/devops/notify-ntfy/SKILL.md`를 생성하고, `~/.hermes/memories/MEMORY.md`에 알림 정책을 기록한다.
   - 사용자가 *"완료되면 알려줘"*, *"크론 결과 알림 보내줘"* 등으로 요청하면 Hermes가 상황별 우선순위(완료/경고/장애/크론)와 태그를 맞춰 네이티브 `ntfy` 채널(또는 헬퍼 스크립트 폴백)로 즉시 푸시 알림을 발송한다.
   - `--ntfy-server-url` 및 `--ntfy-token`을 지정하면 CB-Tumblebug의 자체 [Notifier (ntfy)](../../feature_guide/ko/notifier-ntfy.md) 관리형 서버와도 손쉽게 연동된다.
2. **`checkllm` 자가 진단 스킬**
   - `~/.hermes/skills/devops/checkllm/SKILL.md`를 자동 배치한다.
   - 사용자가 *"vLLM 상태 점검해줘"*, *"응답이 왜 느린지 확인해줘"* 등을 요청하면 SSH나 시크릿 노출 없이 순수 HTTP API로 `/v1/models`, 단건 지연시간, SSE 스트리밍, Prometheus `/metrics`, Ollama 비교 엔드포인트, `~/.hermes/config.yaml`을 일괄 점검하고 9개 섹션 진단 리포트를 작성한다.
3. **Discord 봇 채널 연동**
   - `--discord-token`과 `--discord-home-channel`을 넘기면 Discord에서 원격으로 에이전트에게 작업을 지시할 수 있다.
   - **사전 수동 설정 필요**: Discord Developer Portal → Bot 설정에서 **Message Content Intent** 등의 Privileged Intents는 스크립트로 자동 활성화할 수 없으므로 반드시 포털에서 직접 켜야 한다.
4. **Tavily 웹 검색 연동**
   - `--tavily-api-key`를 설정하면 자체 호스팅 오픈웨이트 LLM에서도 최신 외부 웹 정보를 검색·요약하는 에이전트 워크플로우를 수행할 수 있다.

---

## 검증, 운영 및 트러블슈팅

### 상태 점검 및 API 키 확인

```bash
# systemd 서비스 상태 확인
sudo systemctl status vllm hermes-gateway hermes-dashboard nginx --no-pager

# 로컬 엔드포인트 헬스체크
curl -s http://127.0.0.1:8000/v1/models | jq .
curl -s http://127.0.0.1:8642/health | jq .
curl -s http://127.0.0.1:9120/api/status | jq .

# 자동 생성된 Hermes API 키 확인 (:8642/v1 호출 시 Bearer 토큰으로 사용)
grep '^API_SERVER_KEY=' ~/.hermes/.env
```

### 주요 로그 경로

| 로그 종류 | 파일 경로 |
|---|---|
| 전체 배포 로그 | `/tmp/hermes-agent-deploy-<YYYYMMDD-HHMMSS>.log` |
| vLLM 설치 로그 | `~/vllm_install.log` |
| vLLM 서빙 런타임 로그 | `~/vllm-serve.log` |
| Hermes Gateway / API 로그 | `~/hermes-gateway.log` |
| Hermes Dashboard 로그 | `~/hermes-dashboard.log` |
| nginx 오류 로그 | `/var/log/nginx/error.log` |

### 자주 발생하는 문제와 해결책

- **vLLM 기동 중 `CUDA out of memory` 발생**: `--ctx-len`을 낮추고(예: `16384` 또는 `8192`) `--gpu-util`을 조정(`0.85`)하거나, 위 VRAM 표에 맞춰 GPU 크기에 적합한 모델을 선택한다.
- **Gated 모델 다운로드 실패 (`401` / `403`)**: Hugging Face 계정에서 해당 모델 라이선스 동의를 완료했는지 확인하고 `--hf-token`을 전달한다. 사전 다운로드가 디스크 부족으로 실패한 경우 디스크를 확장한 뒤 재실행하거나, 임시로 `/etc/systemd/system/vllm.service`에 `Environment=HUGGING_FACE_HUB_TOKEN=...`을 추가한다.
- **대시보드 화면은 뜨지만 채팅 연결이 끊김**: `:9120` 앞단에 WebSocket `Upgrade` 헤더를 제거하는 프록시가 없는지 확인하고, WebSocket 인증 전달 설정 없이 임의로 nginx Basic Auth를 켜지 않는다.
- **Discord 봇이 온라인이지만 응답하지 않음**: Discord Developer Portal에서 **Message Content Intent**가 활성화되었는지 확인하고 `~/hermes-gateway.log`와 `--discord-allowed-users` 설정을 점검한다.
- **운영 보안 체크리스트**:
  - 기본 `--ntfy-topic`(`etri-son-hermes-agent`)을 본인 전용 토픽명 또는 토큰 보호 서버로 변경한다.
  - 보안 그룹에서 `:9120`, `:8642`, `:8000` 포트의 허용 CIDR을 신뢰하는 IP(`/32`)로 제한한다.
  - 공용 Discord 서버에서는 `--gateway-allow-all-users false`와 `--discord-allowed-users`를 반드시 설정한다.
