# agentgateway 기반 연합 MCP 및 AI 운영 모델 레지스트리

> 🌐 **Language**: **한국어** | [English](../en/mcp-agentgateway.md) · [📚 전체 유스케이스 목록](README.md)

**쿠버네티스 위에 Hugging Face 스타일 모델 카탈로그를 구축하고, 거버넌스가 적용된 복수의 MCP(Model Context Protocol) 어댑터를 [agentgateway](https://agentgateway.dev)로 연합(Federation)하여 AI 클라이언트가 자연어로 모델을 검색·분석·등록·삭제하고 웹 UI에 실시간 반영하는 유스케이스.**

- **스크립트 디렉토리**: [`scripts/usecases/mcp/`](../../../scripts/usecases/mcp/)
- **핵심 스크립트**: `deploy-registry-db.sh`, `deploy-registry-backend.sh`, `deploy-registry-web.sh`, `deploy-mcp-servers.sh`, `deploy-mcp-serving-adapter.sh`, `deploy-agentgateway.sh`, `test-mcp-e2e.sh`
- **CB-MapUI 카테고리**: `🔌 MCP (agentgateway)` (1~11단계 + 스케일아웃·토폴로지 시각화 옵션)

---

## 개요

Claude Code, VS Code Copilot, Hermes Agent 등 AI 에이전트를 내부 데이터베이스·REST API·MLOps 클러스터에 MCP로 연결할 때 실무에서 즉시 부딪히는 두 가지 과제가 있다:
1. **읽기/쓰기 거버넌스**: LLM에 DB 쓰기 권한을 직접 주면 위험하지만, 자유로운 분석 쿼리(SQL)를 막으면 활용성이 크게 떨어진다.
2. **도구 폭증과 연합(Federation)**: AI 클라이언트가 수십 개의 개별 MCP 서버에 직접 접속하면 관리가 복잡해지고 컨텍스트 창이 불필요한 도구 스키마로 채워진다.

이 유스케이스는 GPU 없이 CPU 노드만으로 구성된 K8s 클러스터(`namespace: mcp-demo`) 위에 두 문제를 정면으로 해결하는 완전한 데모 스택을 배포한다:
- **모델 레지스트리 앱**: 농축산 CPU 모델과 GPU LLM 샘플 카탈로그가 시딩된 PostgreSQL 16(`model-registry-db`), FastAPI CRUD API(`model-registry-backend`), 5초 주기 실시간 변경 피드·`NEW` 배지·A/B/C 서빙 방식 배지를 제공하는 웹 카탈로그(`model-registry-web`, NodePort `30902`).
- **거버넌스 기반 Stateless MCP 어댑터 (FastMCP 2.x)**:
  - `mcp-model-registry-backend`: 중복 검사·유효성 검증이 적용된 **유일한 쓰기 경로**(`registry_search_models`, `registry_register_model`, `registry_delete_model`, `registry_get_serving_guide`).
  - `mcp-model-registry-db`: 정책적으로 **읽기 전용 SQL만 허용**하는 분석 경로(`db_query`, `db_list_tables`).
  - `mcp-kserve-serving` *(선택)*: 동일 클러스터의 KServe `InferenceService` 현황을 조회(`serving_list_served_models`, `serving_get_served_model`)하여 *"카탈로그 모델 중 현재 서빙되지 않은 모델은?"* 같은 교차 질의를 가능하게 함.
- **연합 MCP 게이트웨이 (`agentgateway v1.3.1`)**: 모든 어댑터를 단일 Streamable HTTP 엔드포인트(`:30900`)로 통합하고, 소비자 역할별 **라우트 뷰**(`/mcp`, `/mcp-registry`, `/mcp-serving`) 및 관리자 UI(`:30901/ui/`)를 제공.

### 이 유스케이스의 의미와 가치

1. **엔터프라이즈 에이전트 아키텍처 청사진**: **MCP 연합 + 최소 권한 라우트 뷰 + 검증된 쓰기 API vs 읽기 전용 분석 분리**라는 실전 패턴을 클라우드 중립적인 쿠버네티스 환경에서 즉시 실증한다.
2. **무상태(Stateless) 수평 확장 MCP**: FastMCP 어댑터(`stateless_http=True`, ConfigMap 기반 무빌드 배포)와 `agentgateway`(클라이언트 토큰에 세션 정보 인코딩) 모두 스티키 세션 없이 자유롭게 수평 확장이 가능하다.
3. **라이브 시연 최적화**: AI 클라이언트에서 자연어로 모델을 등록하면 웹 카탈로그에 실시간 `NEW` 카드와 이벤트 피드가 뜨고, 모델 포맷별 KServe 서빙 가이드(A/B/C 방식)까지 AI가 스스로 설명한다.

---

## 아키텍처

```mermaid
flowchart TB
    Browser["웹 브라우저"] -->|"HTTP :30902"| Web
    AIClient["AI 클라이언트<br/>(Claude Code / VS Code Copilot / MCP Inspector)"] -->|"Streamable HTTP :30900<br/>/mcp · /mcp-registry · /mcp-serving"| AGW
    Admin["운영자"] -.->|"관리 UI :30901/ui/"| AGW

    subgraph K8s["Kubernetes 네임스페이스: mcp-demo"]
        Web["model-registry-web (nginx)<br/>실시간 변경 피드 + 서빙 배지"]
        AGW["agentgateway v1.3.1<br/>연합 MCP 게이트웨이"]

        Backend["model-registry-backend<br/>(FastAPI CRUD API)"]
        DB["model-registry-db<br/>(PostgreSQL 16 + 샘플 카탈로그)"]

        MCPReg["mcp-model-registry-backend<br/>(검증된 쓰기/조회 도구)"]
        MCPDB["mcp-model-registry-db<br/>(읽기 전용 SQL 도구)"]
        MCPServ["mcp-kserve-serving (선택)<br/>(실시간 KServe 상태 조회)"]

        Web -->|"/api 프록시"| Backend
        Backend --> DB

        AGW -->|"target: registry"| MCPReg
        AGW -->|"target: db"| MCPDB
        AGW -.->|"target: serving (자동 감지)"| MCPServ

        MCPReg --> Backend
        MCPDB -->|"SELECT 전용"| DB
    end

    MCPServ -.->|"K8s API"| KServe["KServe InferenceServices<br/>(동일 클러스터)"]
```

### 소비자 역할별 게이트웨이 라우트 뷰 (`:30900`)

| 경로 | 노출 도구 | 대상 소비자 |
|---|---|---|
| `/mcp` | 전체 연합 도구 (최대 10개) | 관리자 / 전체 권한 에이전트 |
| `/mcp-registry` | `registry_*` + `db_*` (8개) | 카탈로그 운영·분석 에이전트 |
| `/mcp-serving` | 서빙 조회 도구 (2개, 접두사 없음) | 읽기 전용 서빙 모니터링 에이전트 |

---

## 사전 요구사항 및 인프라 구성

- **컴퓨팅**: **GPU 불필요** — CPU 전용 쿠버네티스 클러스터로 충분([멀티클라우드 쿠버네티스 클러스터](kubernetes-multicloud-cluster.md) 참조). [KServe](kserve-model-serving.md)와 같은 클러스터에 배포하면 `serving` 어댑터 연계 가능.
- **필요한 인바운드 보안 그룹 포트**:

| 포트 | 프로토콜 | 서비스 | 보안 권장 사항 |
|---|---|---|---|
| `30900` | TCP | **agentgateway 연합 MCP** (`/mcp`, `/mcp-registry`, `/mcp-serving`) | 데모용 무인증 엔드포인트 — 신뢰 IP로 CIDR 제한 권장 |
| `30901` | TCP | **agentgateway 관리자 UI** (`/ui/`) | **내 IP(`/32`)로 CIDR 제한 권장** |
| `30902` | TCP | **모델 레지스트리 웹 카탈로그** | 브라우저 시연용 |

---

## 실행 방법

### 방법 1: CB-MapUI 11단계 자동화 워크플로우 (권장)

CB-MapUI **Remote Command**에서 **`🔌 MCP (agentgateway)`** 카테고리를 순서대로 실행한다:

1. **1~4단계**: K8s 클러스터 구축 및 확인 (`Deploy Control Plane` → `Get Join Command` → `Deploy Worker` → `Check Cluster Status`).
2. **5단계**: `5. Deploy Model Registry DB` — PostgreSQL 16 + 샘플 카탈로그 시딩 (`deploy-registry-db.sh`).
3. **6단계**: `6. Deploy Model Registry Backend` — FastAPI 백엔드 배포 (`deploy-registry-backend.sh`).
4. **7단계**: `7. Deploy Model Registry Web (NodePort 30902)` — 웹 카탈로그 배포. *(선택 `7-opt`로 웹 파드를 30개로 스케일아웃/1개로 축소하는 트래픽 버스트 데모 가능)*
5. **8단계**: `8. Deploy MCP Adapters` — `registry` + `db` MCP 어댑터 2종 배포 (`deploy-mcp-servers.sh`).
6. **8-opt단계** *(선택, KServe 설치 시)*: `8-opt. Deploy KServe Serving Adapter` (`deploy-mcp-serving-adapter.sh`).
7. **9단계**: `9. Deploy agentgateway` — 활성 어댑터를 자동 감지해 `:30900`/`:30901` 노출 및 `claude mcp add` / VS Code Copilot 등록 명령어 출력.
8. **10단계**: `10. Run E2E Demo` — `test-mcp-e2e.sh`로 게이트웨이 경유 도구 목록·SQL 분석·모델 등록/삭제 E2E 검증.
9. **11단계**: `11. Check MCP Stack Status` — 파드·서비스·외부 주소·로그 종합 확인. *(선택 `11-opt`로 Weave Scope 또는 Hubble UI 추가 가능)*

### 방법 2: 컨트롤 플레인 직접 실행 (SSH 또는 REST API)

```bash
BASE="https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/mcp"
curl -fsSL "$BASE/deploy-registry-db.sh" | bash
curl -fsSL "$BASE/deploy-registry-backend.sh" | bash
curl -fsSL "$BASE/deploy-registry-web.sh" | bash
curl -fsSL "$BASE/deploy-mcp-servers.sh" | bash
# 동일 클러스터에 KServe가 설치된 경우 선택 실행:
# curl -fsSL "$BASE/deploy-mcp-serving-adapter.sh" | bash
curl -fsSL "$BASE/deploy-agentgateway.sh" | bash
curl -fsSL "$BASE/test-mcp-e2e.sh" | bash
```

### AI 클라이언트 연결 예시

```bash
# 1. 실시간 웹 카탈로그 열기
open "http://<CONTROL_PLANE_PUBLIC_IP>:30902"

# 2. Claude Code에 연합 MCP 등록
claude mcp add --transport http model-registry "http://<CONTROL_PLANE_PUBLIC_IP>:30900/mcp"
# 예시 질문:
#   "우리 카탈로그에서 컨테이너 빌드 없이 바로 서빙 가능한 농축산 CPU 모델만 골라주고,
#    tomato-ripeness-cnn이라는 onnx 모델을 새로 등록해줘."

# 3. MCP Inspector로 대화형 테스트
npx @modelcontextprotocol/inspector
# Transport: Streamable HTTP → URL: http://<CONTROL_PLANE_PUBLIC_IP>:30900/mcp
```

---

## 스크립트 레퍼런스

| 스크립트 | 역할 |
|---|---|
| [`deploy-registry-db.sh`](../../../scripts/usecases/mcp/deploy-registry-db.sh) | `mcp-demo` 네임스페이스에 샘플 카탈로그가 시딩된 PostgreSQL 16 배포. |
| [`deploy-registry-backend.sh`](../../../scripts/usecases/mcp/deploy-registry-backend.sh) | 모델 검색·조회·등록·삭제 FastAPI 백엔드 배포. |
| [`deploy-registry-web.sh`](../../../scripts/usecases/mcp/deploy-registry-web.sh) | 실시간 변경 피드와 A/B/C 서빙 배지가 포함된 nginx 웹 UI(`:30902`) 배포. |
| [`deploy-mcp-servers.sh`](../../../scripts/usecases/mcp/deploy-mcp-servers.sh) | 카탈로그 쓰기/조회 어댑터(`registry`)와 읽기 전용 SQL 어댑터(`db`) 배포. |
| [`deploy-mcp-serving-adapter.sh`](../../../scripts/usecases/mcp/deploy-mcp-serving-adapter.sh) | 동일 클러스터의 KServe `InferenceService` 상태를 조회하는 3번째 어댑터 배포 (설치 후 `deploy-agentgateway.sh` 재실행). |
| [`deploy-agentgateway.sh`](../../../scripts/usecases/mcp/deploy-agentgateway.sh) | `agentgateway v1.3.1` 배포 (`/mcp`, `/mcp-registry`, `/mcp-serving` 연합 라우트 `:30900` + 관리자 UI `:30901`). |
| [`test-mcp-e2e.sh`](../../../scripts/usecases/mcp/test-mcp-e2e.sh) | 게이트웨이를 경유하는 자동화 E2E 테스트 스크립트. |

---

## 검증, 보안 및 정리

- **관리자 UI 안내**: 정적 설정 파일(`-f`) 모드에서는 `:30901/ui/`가 읽기 전용 조회 모드(**Traffic → Routes**)로 동작한다. 브라우저에서 직접 도구를 호출해 보려면 **MCP Inspector**를 사용한다.
- **보안 주의**: 데모 엔드포인트는 인증이 비활성화되어 있으므로 보안 그룹에서 내 IP(`/32`)로 제한하거나, 실운영 시 `agentgateway` JWT/인가 정책과 TLS를 적용한다.
- **정리**: `kubectl delete namespace mcp-demo`.
