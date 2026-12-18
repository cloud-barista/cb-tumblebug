# 멀티클라우드 Ray 분산 컴퓨팅 클러스터

> 🌐 **Language**: **한국어** | [English](../en/ray-distributed-computing.md) · [📚 전체 유스케이스 목록](README.md)

**CB-Tumblebug으로 프로비저닝한 이기종 멀티클라우드 VM 위에 [Ray](https://docs.ray.io/) 분산 컴퓨팅 클러스터(Head 노드 + 대시보드·Prometheus·Grafana + 다중 Worker 노드)를 구축하는 유스케이스.**

- **스크립트 디렉토리**: [`scripts/usecases/ray/`](../../../scripts/usecases/ray/)
- **핵심 스크립트**: `ray-head-setup.sh`, `ray-worker-setup.sh`
- **CB-MapUI 카테고리**: `🔬 ML (Ray)`

---

## 개요

**[Ray](https://docs.ray.io/)**는 분산 학습(`Ray Train`), 하이퍼파라미터 튜닝(`Ray Tune`), 강화학습(`Ray RLlib`), 대규모 데이터 처리(`Ray Data`), 모델 서빙(`Ray Serve`)을 단일 Python 인터페이스로 통합 지원하는 오픈소스 분산 컴퓨팅 프레임워크다.

이 유스케이스는 두 단계 스크립트로 멀티클라우드 Ray 클러스터를 신속히 구성한다:
1. **Ray Head 노드 (`ray-head-setup.sh`)**: `ray[all]` 설치, GCS(`:6379`) 및 Dashboard(`:8265`) 기동, 선택적 Prometheus(`:9090`) 및 Grafana Enterprise(`:3000`, `RAY_GRAFANA_IFRAME_HOST` 연동으로 대시보드 내부에 실시간 차트 임베딩) 자동 구성.
2. **Ray Worker 노드 (`ray-worker-setup.sh`)**: Ray 설치 후 Head의 GCS 주소(`<HEAD_IP>:6379`)로 연결하여 여러 클라우드의 CPU/GPU 자원을 하나의 Python 클러스터로 통합.

### 이 유스케이스의 의미와 가치

- **멀티클라우드 탄력적 연산 풀링**: 특정 클라우드 ML 서비스에 종속되지 않고 여러 CSP의 저비용·가용 컴퓨팅 자원을 묶어 배치 처리, 하이퍼파라미터 탐색, 분산 AI 작업을 수행할 수 있다.
- **레이블 기반 원격 자동화**: `role=head`와 `role=worker` 레이블 및 CB-Tumblebug `$$Func(GetPublicIP(...))`를 활용해 Head IP를 자동 해석하고 다수의 워커를 병렬 조인한다.
- **기본 내장 관측성**: Ray 대시보드에 Prometheus·Grafana가 즉시 통합되어 클러스터 자원 활용도와 태스크 스케줄링 현황을 실시간으로 모니터링한다.

---

## 아키텍처

```mermaid
flowchart LR
    User["ML 엔지니어 (브라우저 / Ray Client)"]
    User -->|"Dashboard :8265 · Client :10001"| Head
    User -.->|"Grafana :3000 · Prometheus :9090"| Head

    subgraph Head["Ray Head 노드 (레이블: role=head)"]
        GCS["Ray GCS :6379<br/>+ Dashboard :8265"]
        Prom["Prometheus :9090"]
        Graf["Grafana :3000<br/>(RAY_GRAFANA_IFRAME_HOST)"]
        GCS --> Prom --> Graf
    end

    subgraph Workers["멀티클라우드 Ray Worker 노드 (레이블: role=worker)"]
        W1["Worker 1 (예: AWS)<br/>ray start --address=HEAD:6379"]
        W2["Worker 2 (예: GCP)<br/>ray start --address=HEAD:6379"]
        W3["Worker N (예: Azure)<br/>ray start --address=HEAD:6379"]
    end

    W1 -->|"GCS :6379 + Worker 포트"| GCS
    W2 -->|"GCS :6379 + Worker 포트"| GCS
    W3 -->|"GCS :6379 + Worker 포트"| GCS
```

---

## 사전 요구사항 및 인프라 구성

- **OS**: Ubuntu 22.04 LTS 또는 24.04 LTS (Ray는 Head와 Worker 간 동일한 Python 마이너 버전을 요구하므로 전 노드 동일 OS 버전 권장)
- **노드 레이블**: Head 노드에 `role=head`, Worker 노드에 `role=worker` 부여.
- **필요한 인바운드 보안 그룹 포트**:

| 포트 | 프로토콜 | 서비스 | 비고 |
|---|---|---|---|
| `6379` | TCP | **Ray GCS** | Worker 등록용 (Head 노드 개방) |
| `8265` | TCP | **Ray Dashboard** | 무인증 — **신뢰 IP로 CIDR 제한 필수** |
| `10001` | TCP | **Ray Client** | 외부 Python 클라이언트 접속 (`ray.init("ray://<HEAD_IP>:10001")`) |
| `3000` / `9090` | TCP | **Grafana / Prometheus** *(`-m yes` 시)* | 내 IP(`/32`)로 CIDR 제한 권장 |
| `10002-19999` *(노드 간)* | TCP | Ray 워커 간 객체/노드 매니저 통신 | 클러스터 노드 간 허용 (크로스 클라우드 시 NAT/WireGuard 고려) |

---

## 실행 방법

### 방법 1: CB-MapUI 자동화 워크플로우 (권장)

CB-MapUI **Remote Command**에서 **`🔬 ML (Ray)`** 카테고리를 선택한다:

1. **`1. Deploy Ray Head`** *(자동 대상: `role=head`)*:
   `ray-head-setup.sh -i $$Func(GetPublicIP(target=this))` 실행. CB-MapUI가 포트 `8265`, `6379`, `10001` 개방 여부를 점검하며 완료 후 **Ray Dashboard**, **Prometheus**, **Grafana** 클릭 링크를 표시한다.
2. **`2. Deploy Ray Worker`** *(자동 대상: `role=worker`)*:
   `ray-worker-setup.sh -i $$Func(GetPublicIP(target=this)) -h $$Func(GetPublicIP(target=<INFRA>.<HEAD_NODE>))` 실행. *(Command 3의 `target=mc-ray.g1-1`을 실제 Infra/Head 노드 ID로 맞추거나 Head 공인 IP를 직접 입력한다.)*

### 방법 2: CB-Tumblebug REST API

```bash
export TB_ENDPOINT="http://localhost:1323/tumblebug"
export TB_AUTH="default:default"
export NS_ID="default"
export INFRA_ID="mc-ray"

# 1. Ray Head 배포
curl -sS -u "$TB_AUTH" -X POST \
  "${TB_ENDPOINT}/ns/${NS_ID}/cmd/infra/${INFRA_ID}?labelSelector=role=head&async=true" \
  -H "Content-Type: application/json" \
  -d '{"command":["curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/ray/ray-head-setup.sh -o ~/ray-head-setup.sh && chmod +x ~/ray-head-setup.sh && ~/ray-head-setup.sh -i $$Func(GetPublicIP(target=this))"]}'

# 2. Ray Worker 병렬 배포 (실제 Head 노드 ID로 변경)
curl -sS -u "$TB_AUTH" -X POST \
  "${TB_ENDPOINT}/ns/${NS_ID}/cmd/infra/${INFRA_ID}?labelSelector=role=worker&async=true" \
  -H "Content-Type: application/json" \
  -d '{"command":["curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/ray/ray-worker-setup.sh -o ~/ray-worker-setup.sh && chmod +x ~/ray-worker-setup.sh && ~/ray-worker-setup.sh -i $$Func(GetPublicIP(target=this)) -h $$Func(GetPublicIP(target=mc-ray.g1-1))"]}'
```

### 방법 3: 대상 VM 직접 실행 (SSH)

```bash
# Head VM에서 실행:
wget https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/ray/ray-head-setup.sh
chmod +x ray-head-setup.sh
./ray-head-setup.sh -c all -m yes

# 각 Worker VM에서 실행:
wget https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/ray/ray-worker-setup.sh
chmod +x ray-worker-setup.sh
./ray-worker-setup.sh -h <HEAD_IP>:6379
```

---

## 스크립트 레퍼런스

| 스크립트 | 옵션 | 기본값 | 설명 |
|---|---|---|---|
| [`ray-head-setup.sh`](../../../scripts/usecases/ray/ray-head-setup.sh) | `-c/--component` (`core\|air\|tune\|rllib\|serve\|all`), `-i/--ip`, `-m/--metrics` (`yes\|no`) | `all`, 자동 IP, `yes` | Ray 설치, Head 기동(`:6379`, Dashboard `:8265`), 선택적 Prometheus(`:9090`)·Grafana(`:3000`) 구성. |
| [`ray-worker-setup.sh`](../../../scripts/usecases/ray/ray-worker-setup.sh) | `-h/--head IP[:6379]` *(필수)*, `-c/--component`, `-i/--ip` | `all`, 자동 IP | Ray 설치 및 Head GCS 클러스터 조인. |

---

## 검증 및 트러블슈팅

```bash
# 클러스터 상태 확인
ray status

# Head 노드에서 분산 자원 집계 스모크 테스트
python3 -c "import ray; ray.init(address='auto'); print(ray.cluster_resources())"
```

- **Python / Ray 버전 불일치**: Head와 Worker의 Python 마이너 버전이 다르면 연결이 거부되므로 모든 노드에 동일한 Ubuntu 버전을 사용한다.
- **보안 주의**: Ray Dashboard(`:8265`)와 GCS(`:6379`)는 기본 인증이 없으므로 보안 그룹에서 클러스터 노드와 신뢰할 수 있는 클라이언트 IP(`/32`)만 허용해야 한다.
