# llm-d 기반 쿠버네티스 분산 LLM 추론

> 🌐 **Language**: **한국어** | [English](../en/llm-distributed-inference-llmd.md) · [📚 전체 유스케이스 목록](README.md)

**CB-Tumblebug 기반 멀티클라우드 GPU 쿠버네티스 클러스터에 [llm-d](https://llm-d.ai/) — KV-캐시 프리픽스 인지 라우팅(Gateway API Inference Extension), Istio/kgateway, LeaderWorkerSet, 멀티 레플리카 vLLM — 를 배포하는 유스케이스.**

- **핵심 스크립트**: [`scripts/usecases/llm/deploy-llm-d.sh`](../../../scripts/usecases/llm/deploy-llm-d.sh) + [`scripts/usecases/k8s/k8s-control-plane-setup.sh`](../../../scripts/usecases/k8s/k8s-control-plane-setup.sh) (`--llm-d` 모드)
- **CB-MapUI 카테고리**: `☸️ Kubernetes` (`1-alt`, `4~7`, `9~13`단계)
- **내장 인프라 템플릿**: `infra-usecase-llm-d-high`

---

## 개요

**[llm-d](https://llm-d.ai/)**는 **vLLM**, **Kubernetes Gateway API Inference Extension**(`InferencePool` 및 Endpoint Picker/EPP), **LeaderWorkerSet(LWS)**을 결합한 쿠버네티스 네이티브 분산 LLM 추론 아키텍처다. 일반 HTTP 라운드로빈과 달리 각 vLLM 파드의 KV-캐시 히트율과 대기 큐 길이를 인식해 최적의 파드로 요청을 지능적으로 라우팅하며, 대규모 추론 시 Prefill/Decode 분리 토폴로지까지 지원한다.

`deploy-llm-d.sh`는 공식 `llm-d`의 `inference-scheduling` 가이드(3개 Helm 차트: `llm-d-infra`, `inferencepool`, `llm-d-modelservice`)를 `helmfile`로 배포하며, 사전 조건 검사(`--check`), Prometheus Operator CRD 자동 설치, 모델·레플리카·TP·CPU/메모리 오버라이드, 이기종 가속기(`cuda`, `amd`, `xpu`, `cpu`) 선택, 외부 NodePort(`:30080`) 노출을 자동화한다.

### 이 유스케이스의 의미와 가치

1. **추론 인지형(Inference-Aware) 지능형 라우팅**: 일반 로드밸런서는 모델 파드 내부의 KV-캐시 상태나 토큰 큐를 알지 못한다. `llm-d`의 EPP 스케줄러를 통해 대규모 동시 요청에서 TTFT 단축과 GPU 활용률 극대화를 실증할 수 있다.
2. **클라우드 독립적 엔터프라이즈 AI 서빙 스택**: 특정 CSP의 독점 추론 게이트웨이에 종속되지 않고 AWS·Azure·GCP·OpenStack 어디서나 동일한 쿠버네티스 표준(Gateway API) 기반 분산 추론 인프라를 구축한다.
3. **복잡한 사전 컴포넌트 일괄 자동 설치**: `k8s-control-plane-setup.sh --llm-d` 한 번으로 Gateway API CRD(`v1.4.0`), Inference Extension CRD(`v1.3.0`), LeaderWorkerSet(`v0.7.0`), Istio Gateway, NVIDIA GPU Operator, `helm`, `helmfile`, `yq`를 비대화형으로 완비한다.

---

## 아키텍처

```mermaid
flowchart TB
    Client["외부 OpenAI API 클라이언트"] -->|"HTTP :30080 (NodePort)"| GW

    subgraph K8s["CB-Tumblebug 쿠버네티스 클러스터 (네임스페이스: llm-d)"]
        GW["1. llm-d-infra<br/>Istio / kgateway 게이트웨이"]
        EPP["2. inferencepool<br/>Gateway API Inference Extension<br/>Endpoint Picker (EPP)"]
        subgraph ModelSvc["3. llm-d-modelservice (GPU 워커의 vLLM 파드)"]
            P1["Decode / Prefill 파드 1<br/>(vLLM + GPU)"]
            P2["Decode / Prefill 파드 2<br/>(vLLM + GPU)"]
        end
        GW <-->|"라우팅 결정 (KV-캐시 / 큐 깊이)"| EPP
        GW --> P1
        GW --> P2
    end
```

---

## 사전 요구사항 및 인프라 구성

- **내장 인프라 템플릿**: `infra-usecase-llm-d-high` (`init/templates/infra-usecase-llm-d-high.json`) — 컨트롤 플레인(`role=control`)과 대용량 GPU 워커(`accelerator=gpu,role=node`, 500 GB 디스크)를 자동 프로비저닝.
- **최소 클러스터 조건**:
  - `k8s-control-plane-setup.sh --llm-d`로 구성된 Kubernetes `1.29+`
  - 1대 이상의 GPU 워커(NVIDIA CUDA 또는 AMD ROCm 디바이스 플러그인). 단일 GPU 테스트 시 `--replicas 1 --tp 1` 지정 필수(업스트림 기본값은 `Qwen/Qwen3-32B`, 8 replicas, TP=2).
  - GPU 워커 루트 디스크 `≥ 100 GB`.
- **필요한 인바운드 보안 그룹 포트**:

| 포트 | 프로토콜 | 서비스 |
|---|---|---|
| `6443` | TCP | Kubernetes API 서버 (워커 조인 및 외부 `kubectl`) |
| `30080` | TCP | `llm-d` 게이트웨이 NodePort (`--nodeport 30080`) |

---

## 실행 방법

### 방법 1: CB-MapUI 자동화 워크플로우 (권장)

CB-MapUI **Remote Command**에서 **`☸️ Kubernetes`** 카테고리를 선택해 순차 실행한다:

1. **`1-alt. Deploy Control Plane (llm-d)`** *(대상: `role=control`)* — `k8s-control-plane-setup.sh --llm-d` 실행.
2. **`2. Get Join Command`** *(대상: `role=control`)* — `kubeadm join ...` 문자열 확보.
3. **`4~6. GPU 드라이버 단계`** *(대상: `accelerator=gpu`, Azure `ubuntu-hpc` 등 사전 설치 이미지는 생략 가능)*.
4. **`7. Deploy Worker & Join Cluster`** *(대상: `role=node`)* — `<PASTE_JOIN_COMMAND_HERE>`에 조인 명령 입력.
5. **`9. Check GPU Operator Status`** *(대상: `role=control`)* — 워커 노드의 `nvidia.com/gpu` 할당 가능 수량 확인.
6. **`10. Check llm-d Prerequisites`** *(대상: `role=control`)* — `deploy-llm-d.sh --check`로 CRD·게이트웨이·GPU 준비 상태 검증.
7. **`11. Deploy llm-d with Model`** *(대상: `role=control`)* — 필요 시 `<HF_TOKEN>` 입력 후 `--replicas 1 --tp 1 --nodeport 30080`으로 배포.
8. **`12. Check llm-d Status`** *(대상: `role=control`)* — Helm 릴리스, 파드, `InferencePool`, `Gateway`, 외부 접속 엔드포인트 종합 조회.
9. *(정리)* **`13. Uninstall llm-d`** — `deploy-llm-d.sh --uninstall` 실행.

### 방법 2: CB-Tumblebug REST API

```bash
export TB_ENDPOINT="http://localhost:1323/tumblebug"
export TB_AUTH="default:default"
export NS_ID="default"
export INFRA_ID="my-llmd-infra"

# 1. llm-d용 K8s 컨트롤 플레인 구축
curl -sS -u "$TB_AUTH" -X POST \
  "${TB_ENDPOINT}/ns/${NS_ID}/cmd/infra/${INFRA_ID}?labelSelector=role=control&async=true" \
  -H "Content-Type: application/json" \
  -d '{"command":["curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/k8s/k8s-control-plane-setup.sh | bash -s -- --llm-d"]}'

# 2. GPU 워커 조인 후 llm-d 배포 (단일 GPU 최소 구성 예시)
curl -sS -u "$TB_AUTH" -X POST \
  "${TB_ENDPOINT}/ns/${NS_ID}/cmd/infra/${INFRA_ID}?labelSelector=role=control&async=true" \
  -H "Content-Type: application/json" \
  -d '{"command":["curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/llm/deploy-llm-d.sh | bash -s -- --model Qwen/Qwen3-8B --replicas 1 --tp 1 --nodeport 30080"]}'
```

### 방법 3: 컨트롤 플레인 직접 실행 (SSH)

```bash
# 사전 조건 검증
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/llm/deploy-llm-d.sh | bash -s -- --check

# 단일 GPU 모델 서빙 (NodePort 30080 노출)
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/llm/deploy-llm-d.sh | bash -s -- \
  --model Qwen/Qwen3-8B \
  --replicas 1 \
  --tp 1 \
  --cpu 8 \
  --memory 32Gi \
  --nodeport 30080

# 제거
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/llm/deploy-llm-d.sh | bash -s -- --uninstall
```

---

## 스크립트 옵션 레퍼런스 (`deploy-llm-d.sh`)

| 옵션 | 기본값 | 설명 |
|---|---|---|
| `-m, --model MODEL` | `Qwen/Qwen3-32B` (가이드 기본) | 서빙할 Hugging Face 모델 지정. |
| `-r, --replicas N` | `8` (가이드 기본) | Decode 레플리카 수 (단일 GPU 환경에서는 `1` 지정). |
| `--tp, --tensor-parallel N` | `2` (가이드 기본) | 레플리카당 Tensor Parallelism 수 (단일 GPU는 `1`). |
| `-n, --namespace NS` | `llm-d` | 배포 대상 쿠버네티스 네임스페이스. |
| `-v, --version VER` | `main` | 업스트림 `llm-d` Git 브랜치/태그. |
| `--hf-token TOKEN` | *(비어 있음)* | Gated 모델 다운로드용 시크릿(`llm-d-hf-token`) 생성. |
| `--gateway PROVIDER` | `istio` | 게이트웨이 컨트롤 플레인: `istio`, `kgateway`, `gke`, `digitalocean`. |
| `--hardware HW` | `cuda` | 가속기 백엔드: `cuda`, `amd`, `xpu`, `cpu`, `hpu`, `tpu`. |
| `--guide GUIDE` | `inference-scheduling` | 배포할 업스트림 가이드 시나리오. |
| `--cpu N` / `--memory SIZE` | `32` / `100Gi` (차트 기본) | Decode 파드 CPU/메모리 제한 오버라이드 (소규모 VM에서 필수). |
| `--nodeport [PORT]` | *(ClusterIP)* | 게이트웨이 외부 노출 NodePort 지정 (기본 `30080`). |
| `--check` / `--uninstall` | `false` | 사전 조건만 검증하거나 배포 전체를 제거(`helmfile destroy`). |

---

## 검증 및 트러블슈팅

```bash
# InferencePool, Gateway, 파드 확인
kubectl get pods,svc,inferencepool,gateway -n llm-d -o wide

# 외부 llm-d 게이트웨이 API 테스트
curl -s "http://<NODE_PUBLIC_IP>:30080/v1/models" | jq .
```

- **Decode 파드가 CPU/RAM 부족으로 `Pending` 상태에 머무름**: 업스트림 차트 기본값이 32 vCPU / 100 GiB RAM이므로 VM 사양에 맞춰 `--cpu 8 --memory 32Gi` 등으로 오버라이드한다.
- **`PodMonitor`/`ServiceMonitor` CRD 누락**: `deploy-llm-d.sh`가 미설치 감지 시 경량 Prometheus Operator CRD(`v0.82.2`)를 자동 설치한다.
- **GPU가 인식되지 않음**: 워커 조인 후 `gpu-operator` 네임스페이스 파드 초기화에 3~5분 소요될 수 있으므로 `kubectl get pods -n gpu-operator`로 상태를 확인한다.
