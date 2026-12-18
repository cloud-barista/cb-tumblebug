# Weave Scope 실시간 멀티클라우드 및 K8s 토폴로지 시각화

> 🌐 **Language**: **한국어** | [English](../en/weavescope-topology-monitoring.md) · [📚 전체 유스케이스 목록](README.md)

**멀티클라우드 VM 간 또는 쿠버네티스 클러스터 내부의 호스트·컨테이너·파드·프로세스 및 실시간 네트워크 연결 토폴로지를 브라우저에서 인터랙티브하게 시각화하는 유스케이스.**

- **스크립트 디렉토리**: [`scripts/usecases/weavescope/`](../../../scripts/usecases/weavescope/)
- **핵심 스크립트**: `startServer.sh`, `statusServer.sh`, `stopServer.sh` (VM/Docker 메시 모드) 및 `deploy-weavescope-k8s.sh` (K8s `containerd` CRI 모드)
- **CB-MapUI 카테고리**: `📊 Monitoring → Install WeaveScope` (VM 모드) 및 `☸️ Kubernetes` / `🔌 MCP` → `Install Weave Scope (NodePort 30040)` (K8s 모드)

---

## 개요

**Weave Scope**는 멀티클라우드 VM 또는 쿠버네티스 클러스터의 호스트, 컨테이너, 파드, 서비스, 프로세스 간 실시간 네트워크 흐름을 자동 탐지하여 인터랙티브 그래프로 그려주고 CPU/메모리 추이와 컨테이너 로그·셸 접속까지 브라우저에서 바로 확인할 수 있게 해준다.

이 유스케이스는 두 가지 배포 모드를 지원한다:
1. **멀티클라우드 VM 메시 모드 (`startServer.sh` / `statusServer.sh` / `stopServer.sh`)**: CB-Tumblebug Infra의 모든 VM에 Docker와 `scope` CLI를 설치하고 `$$Func(GetPublicIPs)` 및 `$$Func(GetPrivateIPs)`로 모든 피어 IP를 자동 전달해 포트 `4040`에서 통합 토폴로지를 구성한다.
2. **자체 내장형 쿠버네티스 모드 (`deploy-weavescope-k8s.sh`)**: 2024년 Weaveworks 서비스 종료로 기존 호스팅 매니페스트(`cloud.weave.works`)가 사라진 문제를 해결하기 위해 완전한 자체 매니페스트(`weaveworks/scope:1.13.2`)를 내장하고, 최신 **`containerd` CRI**(`/run/containerd/containerd.sock`)에 맞춰 `weave` 네임스페이스에 `scope-app`(`NodePort 30040`), `scope-agent` DaemonSet, `scope-cluster-agent`를 배포한다.

### 이 유스케이스의 의미와 가치

- **멀티클라우드·K8s 라이브 데모 시각화**: 눈에 보이지 않는 파드/컨테이너 간 트래픽과 스케일아웃(예: MCP 웹 카탈로그 30개 파드 확장 데모)을 청중이 실시간 그래프로 직관적으로 확인할 수 있다.
- **최신 `containerd` 기반 K8s 호환성 보존**: Docker-shim 제거 이후에도 `--probe.cri=true` 설정을 통해 컨테이너 뷰와 클러스터 뷰가 정상 동작하도록 유지한다.

> ⚠️ **중요 보안 경고**: Weave Scope는 **아카이브된 프로젝트**(보안 패치 중단)이며, UI에 **인증이 없고 컨테이너 `exec`/중지 권한**까지 포함된다. 반드시 단기 데모·실습 용도로만 사용하고, 보안 그룹에서 포트 `4040` / `30040`을 **본인 IP(`/32`)로만 엄격히 제한**해야 한다. 상시 K8s 네트워크 관측이 필요하다면 Cilium **Hubble UI**(`enable-hubble-ui.sh`)를 권장한다.

---

## 아키텍처

```mermaid
flowchart LR
    Operator["운영자 브라우저<br/>(본인 IP /32 제한 필수)"]

    subgraph VMMode["모드 A: 멀티클라우드 VM 메시 (startServer.sh)"]
        V1["VM 1 (AWS)<br/>scope :4040"] <-->|"피어 메시"| V2["VM 2 (GCP)<br/>scope :4040"]
        V2 <-->|"피어 메시"| V3["VM 3 (Azure)<br/>scope :4040"]
    end

    subgraph K8sMode["모드 B: 쿠버네티스 클러스터 (deploy-weavescope-k8s.sh, ns: weave)"]
        App["scope-app Deployment<br/>NodePort :30040"]
        HostAgent["scope-agent DaemonSet<br/>(CRI: containerd.sock)"]
        ClusterAgent["scope-cluster-agent<br/>(K8s API 감시)"]
        HostAgent --> App
        ClusterAgent --> App
    end

    Operator -->|"HTTP :4040"| V1
    Operator -->|"HTTP :30040"| App
```

---

## 사전 요구사항 및 보안 그룹 포트

| 모드 | 포트 | 프로토콜 | 보안 설정 요구사항 |
|---|---|---|---|
| **VM 메시 모드** | `4040` | TCP | 클러스터 피어 VM + **내 IP(`/32`)만 허용** |
| **쿠버네티스 모드** | `30040` | TCP | **내 IP(`/32`)만 허용** (`0.0.0.0/0` 절대 금지) |

---

## 실행 방법

### 방법 1: CB-MapUI 자동화 실행 (권장)

- **멀티클라우드 VM 대상**: **Remote Command** → **`📊 Monitoring`** → **`Install WeaveScope`** 선택.
  CB-MapUI가 `$$Func(GetPublicIPs(separator=' ')) $$Func(GetPrivateIPs(separator=' '))`를 자동 주입하며 포트 `4040/TCP`에 대해 **My IP(`/32`) 제한 개방**을 안내한다.
- **쿠버네티스 클러스터 대상**: **Remote Command** → **`☸️ Kubernetes`** (19단계) 또는 **`🔌 MCP (agentgateway)`** (11-opt단계) → **`Install Weave Scope (Live Topology Map — NodePort 30040)`** 선택(`role=control` 자동 타겟팅).

### 방법 2: 직접 실행 (SSH 또는 REST API)

```bash
# 모드 A: 멀티클라우드 VM 메시 (전체 피어 IP 목록을 넘겨 모든 VM에서 실행)
wget https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/weavescope/startServer.sh
chmod +x startServer.sh
sudo ./startServer.sh <VM1_IP> <VM2_IP> <VM3_IP>
# 상태 조회 / 중지:
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/weavescope/statusServer.sh | sudo bash
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/weavescope/stopServer.sh | sudo bash

# 모드 B: 쿠버네티스 컨트롤 플레인 (containerd 클러스터)
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/weavescope/deploy-weavescope-k8s.sh | bash
# 접속: http://<CONTROL_PLANE_PUBLIC_IP>:30040
# 제거:
kubectl delete namespace weave
```

---

## 스크립트 레퍼런스

| 스크립트 | 모드 | 설명 |
|---|---|---|
| [`startServer.sh`](../../../scripts/usecases/weavescope/startServer.sh) | VM 메시 | Docker + `scope` 설치 후 피어 연결된 Weave Scope(`:4040`) 기동. |
| [`statusServer.sh`](../../../scripts/usecases/weavescope/statusServer.sh) | VM 메시 | VM 내 Weave Scope 실행 상태 확인. |
| [`stopServer.sh`](../../../scripts/usecases/weavescope/stopServer.sh) | VM 메시 | VM 내 Weave Scope 중지. |
| [`deploy-weavescope-k8s.sh`](../../../scripts/usecases/weavescope/deploy-weavescope-k8s.sh) | 쿠버네티스 | `weave` 네임스페이스에 RBAC, `scope-app`(`NodePort 30040`), CRI `scope-agent` DaemonSet, `scope-cluster-agent` 배포 (`NODEPORT`, `SCOPE_VERSION` 환경변수 오버라이드 지원). |
