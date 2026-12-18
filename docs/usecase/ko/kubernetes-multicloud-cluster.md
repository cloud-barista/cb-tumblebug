# 멀티클라우드 쿠버네티스 클러스터 구축 및 네트워킹

> 🌐 **Language**: **한국어** | [English](../en/kubernetes-multicloud-cluster.md) · [📚 전체 유스케이스 목록](README.md)

**CB-Tumblebug VM 위에 `kubeadm` 기반 자체 관리형 쿠버네티스 클러스터(Flannel/Cilium CNI, Hubble UI, 크로스 클라우드 WireGuard 메시 VPN, GPU 워커, 외부/NAT Kubeconfig SAN 재발급)를 자동 구축하는 유스케이스.**

- **스크립트 디렉토리**: [`scripts/usecases/k8s/`](../../../scripts/usecases/k8s/)
- **핵심 스크립트**: `k8s-control-plane-setup.sh`, `k8s-worker-setup.sh`, `setup-wireguard-mesh.sh`, `enable-hubble-ui.sh`
- **CB-MapUI 카테고리**: `☸️ Kubernetes` (및 `🌐 Network → Setup WireGuard Mesh VPN`)
- **내장 인프라 템플릿**: `infra-usecase-k8s-ai`, `infra-usecase-llm-d-high`, `sg-k8s`

---

## 개요

클라우드 관리형 쿠버네티스(EKS, AKS, GKE)는 단일 CSP에 종속되고 커널·GPU 런타임 커스터마이징이나 서로 다른 클라우드 간 워커 노드 결합이 제한된다.

이 유스케이스는 CB-Tumblebug이 프로비저닝한 VM 위에 CNCF 표준 **자체 관리형 Kubernetes(`v1.35` 기본)** 클러스터(`containerd` + `SystemdCgroup=true` + `kubeadm` + Flannel 또는 Cilium CNI)를 비대화형으로 구축한다. 이 클러스터는 Cloud-Barista의 상위 AI 유스케이스인 **[KServe 모델 서빙](kserve-model-serving.md)**, **[MCP + agentgateway](mcp-agentgateway.md)**, **[llm-d 분산 추론](llm-distributed-inference-llmd.md)**의 공통 기반 레이어 역할을 한다.

### 이 유스케이스의 의미와 가치

1. **클라우드 네이티브 AI 워크로드의 공통 기반**: 단일 부트스트랩 절차로 일반 CPU 앱, NVIDIA GPU 워커(`nvidia-ctk` 런타임 자동 보존), Cilium eBPF 서비스 맵(`Hubble UI`), KServe, MCP, `llm-d`를 모두 수용한다.
2. **크로스 클라우드 및 중첩(Nested) 클라우드 이식성**:
   - `setup-wireguard-mesh.sh`로 VPC 피어링이 없는 이기종 클라우드 노드 간 암호화된 풀메시 VPN(`10.200.0.0/24`, UDP `51820`)을 구성할 수 있다.
   - `k8s-control-plane-setup.sh`가 사설 IP와 공인 IP를 API 서버 인증서 SAN에 자동 포함하고 파싱 가능한 `[K8S_JOIN_COMMAND]`, `[K8S_KUBECONFIG_BASE64]` 블록을 출력한다.
   - CB-MapUI의 **`3-alt. Get Kubeconfig for a designated IP`**(`K8sGetKubeconfigExternal`)는 OpenStack 플로팅 IP나 DNAT 포트 포워딩 환경에서도 클러스터 재구축 없이 API 서버 인증서 SAN을 즉시 재발급한다.
3. **시각화 및 데모 툴킷 통합**: CB-MapUI에서 `hello-kubernetes` 스케일링 데모, Batch Job 부하 테스트, Kubernetes Dashboard(`:30443`), Portainer CE(`:30779`), Cilium Hubble UI(`:30012`), Weave Scope(`:30040`)까지 원클릭으로 실행할 수 있다.

---

## 아키텍처

```mermaid
flowchart TB
    Operator["운영자 (kubectl / 브라우저)"]
    Operator -->|"6443/TCP (kubeconfig-external.yaml)"| CP
    Operator -.->|"30012/TCP Hubble UI · 30443 K8s Dashboard · 30779 Portainer"| CP

    subgraph Cluster["CB-Tumblebug 자체 관리형 쿠버네티스 클러스터"]
        subgraph CP["컨트롤 플레인 노드 (레이블: role=control)"]
            API["kube-apiserver + etcd<br/>(SAN: 사설 IP + 공인 IP)"]
            CNI["CNI: Flannel (기본) 또는 Cilium + Hubble"]
            Opt["선택적 --llm-d:<br/>Gateway API + LWS + Istio + GPU Operator"]
        end

        subgraph W1["CPU 워커 노드 (레이블: role=node)"]
            K1["kubelet + containerd"]
        end

        subgraph W2["GPU 워커 노드 (레이블: role=node, accelerator=gpu)"]
            K2["kubelet + containerd (nvidia 런타임)"]
            GPU["NVIDIA / AMD GPU"]
        end
    end

    CP <-->|"동일 vNet 또는 WireGuard 메시 (wg0, UDP 51820)"| W1
    CP <-->|"동일 vNet 또는 WireGuard 메시 (wg0, UDP 51820)"| W2
```

---

## 사전 요구사항 및 인프라 구성

- **OS**: Ubuntu 22.04 LTS 또는 24.04 LTS (Swap은 스크립트가 자동 비활성화)
- **권장 노드 레이블**:
  - 컨트롤 플레인: `role=control` (4 vCPU+, 8 GB RAM+, 디스크 50 GB+; `--llm-d`는 80 GB+)
  - CPU 워커: `role=node`
  - GPU 워커: `role=node,accelerator=gpu` (GPU 사전 설치 이미지가 아니라면 조인 전 드라이버 설치)
- **내장 템플릿**: `infra-usecase-k8s-ai` (컨트롤 1 + GPU 워커 1 + CPU 워커 3), `sg-k8s`.
- **필요한 인바운드 보안 그룹 포트**:

| 포트 | 프로토콜 | 구성 요소 | 비고 |
|---|---|---|---|
| `6443` | TCP | Kubernetes API 서버 | 워커 조인 및 외부 `kubectl` 접속 |
| `51820` | UDP | WireGuard 메시 VPN *(선택)* | 크로스 VPC/크로스 클라우드 구성 시 필요 |
| `30012` | TCP | Cilium Hubble UI *(선택)* | 무인증 UI — 내 IP(`/32`)로 제한 권장 |
| `30443` / `30779` | TCP | K8s Dashboard / Portainer CE *(선택)* | 내 IP(`/32`)로 제한 권장 |
| `30000-32767` | TCP | NodePort 서비스 *(필요 포트만)* | 배포 앱에 맞춰 개별 개방 |

---

## 실행 방법

### 방법 1: CB-MapUI 단계별 자동화 워크플로우 (권장)

CB-MapUI **Remote Command**에서 **`☸️ Kubernetes`** 카테고리를 선택해 진행한다:

| 단계 | CB-MapUI 프리셋 | 자동 타겟 레이블 | 역할 |
|---|---|---|---|
| **0** *(선택)* | `0. Setup WireGuard VPN` | *(전체 노드)* | 크로스 클라우드 WireGuard 메시 구성 (`--nodes "<NODES_MAPPING>"`). |
| **1** | `1. Deploy Control Plane (Standard; opt CNI=cilium)` | `role=control` | `k8s-control-plane-setup.sh --cni <K8S_CNI>` 실행 (`flannel` 또는 `cilium`, `llm-d`는 `1-alt`). |
| **2** | `2. Get Join Command` | `role=control` | `[K8S_JOIN_COMMAND]` 출력 (토큰 만료 시 자동 신규 발급). |
| **3** | `3. Get Kubeconfig (Base64)` | `role=control` | `[K8S_KUBECONFIG_BASE64]` 출력 (`~/kubeconfig-external.yaml`). 중첩/NAT 환경은 `3-alt`로 SAN 재발급. |
| **4~6** *(선택)* | `Install GPU Driver` → `Reboot` → `Check GPU Driver` | `accelerator=gpu` | 워커 조인 전 GPU 드라이버 설치·검증. |
| **7** | `7. Deploy Worker & Join Cluster` | `role=node` | `<PASTE_JOIN_COMMAND_HERE>`에 조인 명령을 붙여 넣어 모든 워커를 병렬 조인. |
| **8** | `8. Check Cluster Status` | `role=control` | `kubectl get nodes -o wide` 및 `kubectl get pods -A` 확인. |
| **14~20** *(선택)* | 데모 웹 앱 / 스케일링 / 부하 테스트 / Dashboard / Portainer / Weave Scope / Hubble UI | `role=control` | 클러스터 시각화 및 데모 (`enable-hubble-ui.sh`는 `CNI=cilium` 필요). |

### 방법 2: CB-Tumblebug REST API

```bash
export TB_ENDPOINT="http://localhost:1323/tumblebug"
export TB_AUTH="default:default"
export NS_ID="default"
export INFRA_ID="my-k8s-infra"

# 1. 컨트롤 플레인 구축 (Cilium CNI 예시)
curl -sS -u "$TB_AUTH" -X POST \
  "${TB_ENDPOINT}/ns/${NS_ID}/cmd/infra/${INFRA_ID}?labelSelector=role=control&async=true" \
  -H "Content-Type: application/json" \
  -d '{"command":["curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/k8s/k8s-control-plane-setup.sh | bash -s -- --cni cilium"]}'

# 2. 모든 워커 노드 병렬 조인 (컨트롤 플레인 출력의 JOIN 명령으로 대체)
curl -sS -u "$TB_AUTH" -X POST \
  "${TB_ENDPOINT}/ns/${NS_ID}/cmd/infra/${INFRA_ID}?labelSelector=role=node&async=true" \
  -H "Content-Type: application/json" \
  -d '{"command":["curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/k8s/k8s-worker-setup.sh | bash -s -- -j \"kubeadm join <CP_IP>:6443 --token <TOKEN> --discovery-token-ca-cert-hash sha256:<HASH>\""]}'
```

### 방법 3: 대상 VM 직접 실행 (SSH)

```bash
# 컨트롤 플레인에서 실행:
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/k8s/k8s-control-plane-setup.sh | bash -s -- --cni cilium

# 각 워커 노드에서 실행:
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/k8s/k8s-worker-setup.sh | bash -s -- \
  -j "kubeadm join <CP_IP>:6443 --token <TOKEN> --discovery-token-ca-cert-hash sha256:<HASH>"

# 선택: Cilium Hubble UI 활성화 (컨트롤 플레인, --cni cilium 필요)
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/k8s/enable-hubble-ui.sh | bash

# 선택: 크로스 클라우드 WireGuard 메시 (각 노드에서 1회 실행 후 /etc/wireguard/peer_keys 교환 뒤 재실행)
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/k8s/setup-wireguard-mesh.sh -o ~/setup-wireguard-mesh.sh
chmod +x ~/setup-wireguard-mesh.sh
sudo ~/setup-wireguard-mesh.sh --nodes "54.1.1.1:10.200.0.1,35.2.2.2:10.200.0.2"
```

---

## 스크립트 레퍼런스

| 스크립트 | 역할 | 주요 옵션 |
|---|---|---|
| [`k8s-control-plane-setup.sh`](../../../scripts/usecases/k8s/k8s-control-plane-setup.sh) | `containerd`, `kubeadm`/`kubelet`/`kubectl` 설치, 클러스터 초기화, CNI(`flannel`/`cilium`) 적용, `~/kubeconfig-external.yaml` 생성. | `-i/--ip`, `-e/--external-ip`, `-p/--pod-cidr` (`10.244.0.0/16`), `-v/--version` (`1.35`), `--cni flannel\|cilium`, `--llm-d` |
| [`k8s-worker-setup.sh`](../../../scripts/usecases/k8s/k8s-worker-setup.sh) | OS/`containerd` 구성(NVIDIA GPU 감지 시 `nvidia-ctk` 런타임 유지), K8s 패키지 설치 및 `kubeadm join` 수행. | `-j/--join-command`, `-c/--control-plane`, `-t/--token`, `--hash`, `-v/--version`, `-i/--ip` |
| [`setup-wireguard-mesh.sh`](../../../scripts/usecases/k8s/setup-wireguard-mesh.sh) | `/etc/wireguard/peer_keys` 기반 풀메시 WireGuard(`wg0`, `10.200.0.0/24`) 터널 및 IP 포워딩 구성. | `-n/--nodes "pub1:wg1,pub2:wg2"`, `-p/--port` (`51820`), `-i/--interface` (`wg0`) |
| [`enable-hubble-ui.sh`](../../../scripts/usecases/k8s/enable-hubble-ui.sh) | `cilium` CLI 설치 및 `cilium hubble enable --ui` 실행 후 NodePort `30012`로 노출. | 환경변수 `NODEPORT` (기본 `30012`) |

---

## 검증 및 트러블슈팅

```bash
# 로컬 워크스테이션에서 kubeconfig 디코딩 및 연결 확인
echo "<3단계_BASE64_문자열>" | base64 -d > ~/.kube/cb-k8s.yaml
kubectl --kubeconfig ~/.kube/cb-k8s.yaml get nodes -o wide

# WireGuard 메시 피어 상태 확인 (사용 시)
sudo wg show
```

- **24시간 경과 후 조인 토큰 만료**: 컨트롤 플레인에서 `sudo kubeadm token create --print-join-command` 또는 CB-MapUI `2. Get Join Command`를 재실행한다.
- **Hubble UI 설치 시 Cilium 미설치 오류**: 컨트롤 플레인을 반드시 `--cni cilium` 옵션으로 구축해야 한다.
- **보안 주의**: Hubble UI(`:30012`)는 별도 인증이 없으므로 보안 그룹에서 본인 IP(`/32`)만 허용해야 한다.
