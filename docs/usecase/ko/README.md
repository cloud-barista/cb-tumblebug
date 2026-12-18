# CB-Tumblebug 멀티클라우드 유스케이스 가이드 (한국어)

> 🌐 **Language**: **한국어** | [English](../en/README.md) · [⬆️ 유스케이스 루트](../README.md)

이 카탈로그는 [`scripts/usecases/`](../../../scripts/usecases/)에 포함된 모든 멀티클라우드 워크로드 유스케이스를 정리한다. 각 문서는 해당 유스케이스가 **무엇인지**, 멀티클라우드 관점에서 **어떤 의미와 가치**가 있는지, 그리고 **CB-MapUI**, **CB-Tumblebug REST API**, **직접 SSH 실행**을 통해 어떻게 재현·운영하는지를 상세히 다룬다.

---

## 📚 전체 유스케이스 목록

### 🤖 에이전트형 AI 및 대규모 언어 모델 (Agentic AI & LLMs)

| 유스케이스 | 설명 | 스크립트 위치 | CB-MapUI 카테고리 |
|---|---|---|---|
| **[⭐ Hermes Agent 멀티클라우드 PoC](hermes-agent.md)** | 멀티클라우드 환경에서 자체 호스팅 자율 AI 에이전트(**Nous Research Hermes Agent** + vLLM 또는 KServe + Gateway/Dashboard/nginx + Discord/ntfy/Tavily + 내장 DevOps 스킬)를 재현 가능하게 배포. | `scripts/usecases/llm/deployHermesAgent.sh` | `🤖 LLM (vLLM)` / `🚀 KServe` |
| **[멀티클라우드 LLM 서빙](llm-serving.md)** | NVIDIA CUDA & AMD ROCm 통합 GPU 드라이버, vLLM 및 Ollama 멀티 모델 서빙, 통합 Open WebUI 포털, Netdata 실시간 모니터링. | `scripts/usecases/llm/` | `🤖 LLM (vLLM)`, `🤖 LLM (Ollama)` |
| **[이기종 GPU LLM 벤치마킹 및 텔레메트리](llm-benchmark-telemetry.md)** | 크로스 클라우드 자동 벤치마크(`GuideLLM >= 0.7`), 단일 포트 Telegraf 텔레메트리(`DCGM`/`ROCm` + `vLLM` + `Node Exporter`), Prometheus/Grafana, CSV 내보내기 및 비교 차트 생성. | `scripts/usecases/llm/telemetry/`, `benchmark_results/` | `📊 LLM Benchmark` |
| **[llm-d 기반 분산 LLM 추론](llm-distributed-inference-llmd.md)** | Kubernetes Gateway API Inference Extension(`InferencePool`/EPP), Istio/kgateway, LeaderWorkerSet, 멀티 레플리카 vLLM 기반 KV-캐시 인지 분산 추론. | `scripts/usecases/llm/deploy-llm-d.sh` | `☸️ Kubernetes` (`1-alt`, `10~13`) |

### ☸️ 쿠버네티스 및 클라우드 네이티브 AI 플랫폼

| 유스케이스 | 설명 | 스크립트 위치 | CB-MapUI 카테고리 |
|---|---|---|---|
| **[멀티클라우드 쿠버네티스 클러스터 및 네트워킹](kubernetes-multicloud-cluster.md)** | Flannel/Cilium CNI 기반 자체 관리형 `kubeadm` 클러스터, Hubble UI 서비스 맵, 크로스 클라우드 WireGuard 메시 VPN, GPU 워커 및 외부 NAT/SAN Kubeconfig 재발급. | `scripts/usecases/k8s/` | `☸️ Kubernetes`, `🌐 Network` |
| **[KServe 기반 AI/LLM 모델 서빙 및 GPU 공유](kserve-model-serving.md)** | 경량 KServe(`RawDeployment`) 멀티 LLM 서빙, GPU Time-Slicing & NVIDIA MIG 분할, Open WebUI 자동 탐색, DCGM/vLLM Grafana 모니터링, 프라이빗 레지스트리 및 A/B/C 서빙 비교 데모. | `scripts/usecases/kserve/` | `🚀 KServe (LLM Serving)` |
| **[agentgateway 기반 연합 MCP 및 AI 모델 레지스트리](mcp-agentgateway.md)** | 쓰기 API와 읽기 전용 SQL이 분리된 FastMCP 어댑터, 선택적 KServe 어댑터, 소비자별 라우트 뷰를 제공하는 `agentgateway` 연합 MCP 데모. | `scripts/usecases/mcp/` | `🔌 MCP (agentgateway)` |

### ☁️ 분산 컴퓨팅, 스토리지 및 중첩 클라우드

| 유스케이스 | 설명 | 스크립트 위치 | CB-MapUI 카테고리 |
|---|---|---|---|
| **[멀티클라우드 Ray 분산 컴퓨팅 클러스터](ray-distributed-computing.md)** | 분산 Python/ML 컴퓨팅 클러스터(`Ray Head` + Dashboard + 내장 Prometheus/Grafana + 멀티클라우드 `Ray Worker`). | `scripts/usecases/ray/` | `🔬 ML (Ray)` |
| **[중첩 OpenStack 클라우드 배포 및 동적 CSP 등록](openstack-nested-cloud.md)** | 베어메탈 클라우드 VM 위에 자체 호스팅 OpenStack `2025.2`(DevStack 또는 Docker Kolla-Ansible)를 구축하고 무중단으로 CB-Tumblebug에 신규 CSP로 동적 등록. | `scripts/usecases/openstack/` | `☁️ OpenStack (Kolla-Ansible)`, `☁️ OpenStack (DevStack)` |
| **[멀티클라우드 Ceph 분산 스토리지 클러스터](ceph-distributed-storage.md)** | `cephadm` 기반 컨테이너형 Ceph Reef(`18.2.0`) 분산 스토리지, HTTPS 대시보드(`:8443`) 및 Flask RADOS 읽기/쓰기 데모 앱. | `scripts/usecases/ceph/` | *(사용자 정의 원격 명령 / API)* |

### 📊 관측성, 실시간 미디어 및 웹 애플리케이션

| 유스케이스 | 설명 | 스크립트 위치 | CB-MapUI 카테고리 |
|---|---|---|---|
| **[Elastic Stack (ELK + Filebeat) 중앙 로그 파이프라인](elastic-stack-logging.md)** | Elasticsearch/Logstash/Kibana `8.3.0` 서버 및 멀티클라우드 Filebeat 수집기의 설치·조회·중지·삭제 전체 생명주기 관리(`.deb`/`.rpm`). | `scripts/usecases/elastic-stack/` | *(앱 생명주기 / 사용자 정의 명령)* |
| **[Weave Scope 실시간 토폴로지 시각화](weavescope-topology-monitoring.md)** | 멀티클라우드 VM 메시(`:4040`) 및 쿠버네티스 `containerd` 클러스터(`:30040`)의 실시간 호스트·컨테이너·파드 연결 시각화. | `scripts/usecases/weavescope/` | `📊 Monitoring`, `☸️ Kubernetes` |
| **[Jitsi Meet 자체 호스팅 화상회의](jitsi-video-conferencing.md)** | Let's Encrypt 자동 HTTPS, 1080p AV1/VP9 미디어 튜닝, 100 MB UDP 커널 버퍼, 대규모 회의 OS 한도가 적용된 WebRTC 화상회의 서버. | `scripts/usecases/jitsi/` | `🔧 Utility` |
| **[Nginx 멀티클라우드 웹 및 정적 앱 호스팅](nginx-web-hosting.md)** | Route53/NLB 검증용 호스트 IP·지리 위치 페이지 배포 및 파일 전송 기반 아카이브 자동 압축 해제·HTML5 게임 센터 호스팅. | `scripts/usecases/nginx/` | `🔧 Utility` |
| **[Xonotic 멀티클라우드 FPS 게임 서버](xonotic-game-server.md)** | 지연 민감형 리전 배치 시연을 위한 `systemd` 기반 Xonotic 전용 아레나 FPS 서버 및 AI 봇 구성. | `scripts/usecases/xonotic/` | `🎮 Game` |

---

## ⚙️ Cloud-Barista의 유스케이스 자동화 메커니즘

Cloud-Barista는 VM마다 수동 SSH 접속해 IP를 하드코딩하는 방식 대신, 다음 네 가지 핵심 기능으로 모든 유스케이스를 멀티클라우드 전반에서 일관되게 자동화한다.

### 1. CB-MapUI 원격 명령 컴포저 (`http://localhost:1324`)

**CB-MapUI**에서 Infra를 선택하고 **Remote Command**를 열면 다음 자동화 기능을 즉시 사용할 수 있다:
- **단계별 프리셋 카테고리**: `🤖 LLM (vLLM)`, `📊 LLM Benchmark`, `☸️ Kubernetes`, `🚀 KServe`, `🔌 MCP`, `☁️ OpenStack` 등 유스케이스별 번호가 매겨진 실행 단계를 제공한다.
- **노드 레이블 자동 타겟팅**: 단계 선택 시 `accelerator=gpu`, `role=control`, `role=node`, `role=observability`, `role=head`, `role=worker` 등의 `labelSelector`가 자동 지정되어 해당 역할의 노드에만 병렬 실행된다.
- **통합 파라미터 폼 및 시크릿 마스킹**: 스크립트 내 `<PLACEHOLDER>` 패턴을 자동 감지해 입력 필드를 생성하며, GPU VRAM별(24/48/80 GB) 모델 프리셋과 토큰 마스킹(`HF_TOKEN`, `DISCORD_TOKEN`, `TAVILY_API_KEY`, `HERMES_API_KEY`)을 지원한다.
- **App Readiness 사전 점검 (보안 그룹 & 디스크)**: 실행 전 필요한 인바운드 포트와 최소 루트 디스크 용량을 자동 검사하고, 버튼 한 번으로 포트를 개방(무인증 UI용 **내 IP `/32`** 제한 옵션 포함)한다.
- **실시간 SSE 로그 스트리밍 및 클릭형 결과 마커**: 비동기 실행(`?async=true`)으로 노드별 진행 로그를 실시간 스트리밍하며, 스크립트가 출력하는 `$$ENDPOINT[...]`, `$$FILEPATH[...]`, `$$CREDENTIAL[...]`, `$$CMD[...]` 마커를 클릭 가능한 UI 버튼으로 렌더링한다.

### 2. CB-Tumblebug 동적 내장 함수 (`$$Func(...)`)

CB-Tumblebug은 Bastion SSH로 명령을 전달하기 전에 내장 함수를 실시간으로 해석하여 클라우드 간 IP·메타데이터 하드코딩을 제거한다:

| 내장 함수 | 해석 결과 | 주요 활용 사례 |
|---|---|---|
| `$$Func(GetPublicIP(target=this, prefix=..., postfix=...))` | 현재(또는 지정 `<infra>.<node>`) 노드의 공인 IP | 대시보드/Open WebUI 접속 URL, Ray Head 주소, Nginx 표시 IP |
| `$$Func(GetPublicIPs(label='accelerator=gpu', separator=..., prefix=..., postfix=...))` | 레이블 조건에 일치하는 노드들의 공인 IP 목록 | 모든 GPU 노드를 Open WebUI, Prometheus, GuideLLM에 자동 연결 |
| `$$Func(GetPrivateIPs(separator=...))` | Infra 내 사설 IP 목록 | 크로스 클라우드 NAT, Weave Scope 피어 메시 |
| `$$Func(GetNodeIds(label='accelerator=gpu', separator=' '))` | `GetPublicIPs`와 동일 순서의 노드 ID 목록 | GuideLLM 벤치마크 CSV의 클라우드/GPU 노드 레이블링 |
| `$$Func(AssignTask(task='m1, m2, m3'))` | 쉼표로 구분된 작업 목록을 각 노드에 하나씩 자동 배분 | 여러 클라우드 GPU 노드에 서로 다른 Ollama 모델 병렬 풀링 |
| `$$Func(GetInfraId())` / `$$Func(GetNodeId())` | 현재 Infra ID / Node ID | 고유 OpenStack CSP명(`openstack-<infra>-<node>`), Xonotic 서버명 |
| `$$Func(GetLocationLatitude())` / `GetLocationLongitude()` / `GetLocationDisplay()` | 노드의 위도·경도·지역 표시명 | 중첩 OpenStack 클라우드를 CB-MapUI 지도의 정확한 위치에 등록 |

### 3. 바로 사용할 수 있는 내장 인프라 템플릿 (`init/templates/`)

`make init` 실행 시 `system` 네임스페이스에 아래 유스케이스 전용 인프라 템플릿이 자동 적재된다:
- `infra-aws-gpu-simple` — AWS NVIDIA L4 + L40S 간편 GPU 인프라 (`accelerator=gpu`)
- `infra-usecase-llm-bench` — 멀티 CSP 이기종 GPU 벤치마크 인프라 (Alibaba A10/L20, AWS L4/L40S, Azure AMD V710, GCP L4 + `role=observability` 매니저)
- `infra-usecase-k8s-ai` — K8s + KServe / MCP AI 클러스터 (`role=control`, `accelerator=gpu,role=node`, `role=node`)
- `infra-usecase-llm-d-high` — `llm-d`용 고용량 GPU K8s 클러스터
- `infra-usecase-multi-openstack-base` — 중첩 OpenStack용 글로벌 9개 리전 AWS `m5.metal` 베어메탈 인프라
- `infra-usecase-aws-ap-northeast-2-web` + `sg-usecase-web` — 경량 웹 호스팅 데모 인프라
