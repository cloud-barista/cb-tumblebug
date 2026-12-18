# KServe 기반 AI/LLM 모델 서빙 및 GPU 공유

> 🌐 **Language**: **한국어** | [English](../en/kserve-model-serving.md) · [📚 전체 유스케이스 목록](README.md)

**Knative·Istio 없이 경량 `RawDeployment` 모드로 KServe를 구축하고, 멀티 LLM vLLM 서빙, GPU Time-Slicing 및 MIG 분할, Open WebUI 자동 연동, DCGM/vLLM Grafana 모니터링, 클러스터 내 프라이빗 레지스트리 및 A/B/C 서빙 방식 비교 데모까지 일괄 배포하는 유스케이스.**

- **스크립트 디렉토리**: [`scripts/usecases/kserve/`](../../../scripts/usecases/kserve/) 및 [`scripts/usecases/kserve/examples/`](../../../scripts/usecases/kserve/examples/)
- **CB-MapUI 카테고리**: `🚀 KServe (LLM Serving)` (15단계 + GPU 공유·Hermes Agent·프라이빗 레지스트리·A/B/C 예제)
- **내장 인프라 템플릿**: `infra-usecase-k8s-ai`

---

## 개요

**[KServe](https://kserve.github.io/website/)**는 전통적 ML(scikit-learn, XGBoost, LightGBM, ONNX, PyTorch, TensorFlow)과 생성형 AI/LLM(`InferenceService` CRD + vLLM 백엔드)을 표준화된 방식으로 서빙하는 쿠버네티스 MLOps 프레임워크다.

이 유스케이스는 무거운 Knative/Istio 의존성을 제거한 **KServe `v0.19.0` (`RawDeployment` 모드)**를 기반으로 다음 기능을 자동화한다:
- **멀티 LLM vLLM 서빙**: 모델 패밀리별 Tool-Call 파서 자동 감지, 단일 GPU 교체 시 데드락을 방지하는 `deploymentStrategy: Recreate`, 모델별 고유 NodePort(`30800`, `30801`, ...) 외부 노출.
- **GPU 공유 및 하드웨어 분할**: L4/L40S/A10용 소프트웨어 **GPU Time-Slicing**(`--gpu-mem-util` 조합)과 A100/H100용 하드웨어 격리 **NVIDIA MIG 파티셔닝**.
- **Open WebUI 자동 모델 탐색**(`:30080`): 클러스터에 서빙 중인 모든 Hugging Face `InferenceService`를 자동 검색해 단일 채팅 화면에 연결.
- **GPU & LLM 통합 모니터링**: `kube-prometheus-stack`으로 NVIDIA DCGM 및 vLLM 메트릭을 수집해 Grafana(`:30300`)에 자동 시각화.
- **Hermes Agent 연계**: [Hermes Agent](hermes-agent.md)를 `hermes-only` 모드로 배포해 KServe의 `:30800/openai/v1` 엔드포인트와 직접 연결.
- **A/B/C 비(非)LLM 서빙 방식 비교 데모(`examples/`)**: 동일한 scikit-learn 손글씨 숫자 인식 모델을 **(A) KServe 표준 런타임(이미지 빌드 없음)**, **(B) 클러스터 내부 프라이빗 레지스트리 기반 커스텀 컨테이너**, **(C) 일반 Kubernetes Deployment + FastAPI** 세 방식으로 나란히 비교 실행.

### 이 유스케이스의 의미와 가치

1. **서비스 메시 부담 없는 표준 MLOps**: `RawDeployment` 모드를 통해 CB-Tumblebug으로 구축한 어떤 클라우드 K8s 클러스터에서도 수분 만에 표준 `InferenceService` 기반 모델 서빙을 가동한다.
2. **고가 멀티클라우드 GPU 자원 효율 극대화**: 48 GB L40S나 80 GB A100/H100 1장을 단일 7B 모델에 낭비하지 않고, 노드별 Time-Slicing 또는 MIG를 적용해 혼합 GPU 클러스터에서 다수 LLM을 효율적으로 공존시킨다.
3. **서빙 아키텍처 선택 기준(A vs B vs C) 실증**: 모델 포맷에 따라 컨테이너 빌드 없이 선언적 YAML만으로 서빙하는 이점을 직접 체험하며, **[MCP + agentgateway](mcp-agentgateway.md)** 모델 레지스트리 유스케이스와 유기적으로 연결된다.

---

## 아키텍처

```mermaid
flowchart TB
    Users["사용자 (브라우저 / API / Hermes Agent)"]
    Users -->|"Open WebUI :30080"| WebUI
    Users -->|"OpenAI API :30800 / :30801"| ISVC1
    Users -->|"Grafana :30300"| Grafana

    subgraph K8s["CB-Tumblebug K8s 클러스터 (KServe RawDeployment)"]
        subgraph Stack["플랫폼 구성 요소"]
            SC["local-path 기본 StorageClass"]
            GPUOp["NVIDIA GPU Operator<br/>(driver.enabled=false, mig.strategy=single)"]
            CM["cert-manager v1.16.2"]
            KS["KServe v0.19.0 컨트롤러"]
            Reg["선택: 프라이빗 레지스트리 :30500<br/>(vNet 내부 전용)"]
        end

        subgraph Serving["InferenceService 및 앱"]
            ISVC1["InferenceService: llm (vLLM)<br/>NodePort :30800 (/openai/v1)"]
            ISVC2["InferenceService: llm2 (vLLM)<br/>NodePort :30801 (/openai/v1)"]
            WebUI["Open WebUI<br/>(모든 HF ISVC 자동 탐색)"]
            Ex["선택: A/B/C ML 서빙 비교 데모<br/>(sklearn / 커스텀 / 일반 Deployment)"]
        end

        subgraph Obs["모니터링 (네임스페이스: monitoring)"]
            Prom["Prometheus<br/>(DCGM + KServe ServiceMonitor)"]
            Grafana["Grafana :30300<br/>(DCGM & vLLM 대시보드)"]
            Prom --> Grafana
        end
    end

    WebUI --> ISVC1
    WebUI --> ISVC2
    Prom -->|"스크래핑 :9400 / :8080/metrics"| GPUOp
    Prom --> ISVC1
```

---

## 사전 요구사항 및 인프라 구성

- **클러스터**: [멀티클라우드 쿠버네티스 클러스터](kubernetes-multicloud-cluster.md)로 구축된 K8s 클러스터 (내장 템플릿: `infra-usecase-k8s-ai`).
- **GPU 워커**: NVIDIA 드라이버 사전 설치(Azure `ubuntu-hpc` 등 또는 `installGpuDriver.sh` + 재부팅), 7B~8B 기준 VRAM 24 GB+ 및 루트 디스크 100 GB+ 권장.
- **필요한 인바운드 보안 그룹 포트**:

| 포트 | 프로토콜 | 서비스 | 비고 |
|---|---|---|---|
| `30800` *(+30801...)* | TCP | KServe vLLM OpenAI API (`<VLLM_NODEPORT>`) | 모델별 고유 포트 |
| `30080` | TCP | Open WebUI (KServe) | 웹 채팅 UI |
| `30300` | TCP | Grafana 모니터링 *(선택)* | 초기 계정 `admin` / `admin` |
| `9120` | TCP | Hermes Agent 대시보드 *(선택)* | 내 IP(`/32`)로 CIDR 제한 권장 |
| `30500` | *(외부 폐쇄 유지)* | 클러스터 내 프라이빗 레지스트리 | vNet 내부 전용 — **외부 개방 금지** |

---

## 실행 방법

### 방법 1: CB-MapUI 자동화 워크플로우 (권장)

CB-MapUI **Remote Command**에서 **`🚀 KServe (LLM Serving)`** 카테고리를 선택한다:

| 단계 | CB-MapUI 프리셋 | 자동 타겟 레이블 | 실행 내용 |
|---|---|---|---|
| **1~4** | `Deploy Control Plane` → `Get Join Command` → *(선택 GPU 드라이버)* → `Deploy Worker` → `Check Cluster Status` | `role=control` / `role=node` | 기본 K8s 클러스터 구성. |
| **5** | `5. Deploy KServe Stack` | `role=control` | `deploy-kserve-stack.sh` 실행 (local-path SC, Helm, GPU Operator, cert-manager, KServe RawDeployment). |
| **5-opt** | `Enable GPU Time-Slicing` 또는 `Enable MIG Partitioning` | `role=control` | 선택: 단일 L40S/L4에 `<GPU_TIMESLICE_REPLICAS>`개 파드 공유 또는 A100/H100에 `<MIG_PROFILE>` 하드웨어 분할 적용. |
| **6** | `6. Serve LLM Model` | `role=control` | `serve-vllm-model.sh` 실행 (`<VLLM_MODEL>`, `<VLLM_ISVC_NAME>`, `<VLLM_NODEPORT>`, `<VLLM_CTX_LEN>`, `<VLLM_GPU_UTIL>`, `<VLLM_TARGET_NODE>`). `llm2`/`30801`로 반복 실행 시 멀티 LLM 추가 가능. |
| **7** | `7. Check Serving Status` | `role=control` | `InferenceService`, 파드, GPU 할당량, 외부 `/openai/v1` 주소 및 최근 로그 출력. |
| **8** | `8. Install Open WebUI (KServe)` | `role=control` | 배포된 모든 LLM을 자동 연결하는 Open WebUI(`:30080`) 배포 (`llm2` 추가 후 재실행 시 자동 반영). |
| **9** *(선택)* | `9. Deploy Hermes Agent (uses KServe endpoint)` | `role=control` | KServe 엔드포인트(`http://localhost:30800/openai/v1`)를 사용하는 분리형 Hermes Agent 배포. |
| **10~14** *(선택)* | `Example A` / `Example C` / `Private Registry` / `Registry Access (ALL nodes)` / `Example B` | `role=control` *(13번은 전체 노드)* | CPU만으로 실행 가능한 A/B/C ML 서빙 방식 비교 데모. |
| **15** *(선택)* | `15. Deploy Monitoring` | `role=control` | DCGM + vLLM Grafana 대시보드(`:30300`) 배포. |

### 방법 2: 컨트롤 플레인 직접 실행 및 REST API

```bash
# K8s 컨트롤 플레인에서 실행 (SSH 또는 POST /ns/{nsId}/cmd/infra/{infraId}?labelSelector=role=control)

# 1. KServe 스택 배포
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/kserve/deploy-kserve-stack.sh | bash

# 2. (선택) GPU Time-Slicing 활성화 (GPU당 2개 모델 공유)
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/kserve/config-gpu-timeslicing.sh | bash -s -- --replicas 2

# 3. 48 GB GPU 1장에 두 개 LLM 동시 서빙
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/kserve/serve-vllm-model.sh -o /tmp/serve.sh
bash /tmp/serve.sh --model Qwen/Qwen2.5-14B-Instruct --name llm  --nodeport 30800 --gpu-mem-util 0.45
bash /tmp/serve.sh --model Qwen/Qwen2.5-7B-Instruct  --name llm2 --nodeport 30801 --gpu-mem-util 0.45

# 4. Open WebUI 및 Prometheus/Grafana 모니터링 배포
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/kserve/deploy-open-webui-kserve.sh | bash -s -- --nodeport 30080
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/kserve/deploy-monitoring.sh | bash
```

---

## 스크립트 레퍼런스

| 스크립트 | 역할 | 주요 옵션 |
|---|---|---|
| [`deploy-kserve-stack.sh`](../../../scripts/usecases/kserve/deploy-kserve-stack.sh) | `local-path` StorageClass, Helm, NVIDIA GPU Operator(`driver.enabled=false`), cert-manager `v1.16.2`, KServe `v0.19.0` (`RawDeployment`) 설치. | *(없음)* |
| [`serve-vllm-model.sh`](../../../scripts/usecases/kserve/serve-vllm-model.sh) | vLLM 백엔드 KServe `InferenceService` 및 외부 NodePort 서비스(`<name>-api`) 생성/업데이트. | `-m/--model`, `-n/--name`, `--served-name`, `--hf-token`, `--ctx-len`, `--tool-parser`, `--nodeport`, `--gpu`, `--gpu-mem-util`, `--node`, `--memory` |
| [`config-gpu-timeslicing.sh`](../../../scripts/usecases/kserve/config-gpu-timeslicing.sh) | 클러스터 전체 또는 특정 GPU 노드에 Time-Slicing 적용/해제. | `--replicas N`, `--node NAME`, `--disable` |
| [`config-gpu-mig.sh`](../../../scripts/usecases/kserve/config-gpu-mig.sh) | A100/H100 노드에 하드웨어 격리 MIG 프로파일 적용 (`nvidia-mig-manager`). | `--profile P` (`all-3g.40gb`, `all-2g.20gb`, `all-1g.10gb`, `all-disabled`), `--node NAME`, `--disable` |
| [`deploy-open-webui-kserve.sh`](../../../scripts/usecases/kserve/deploy-open-webui-kserve.sh) | 모든 Hugging Face `InferenceService`를 자동 탐색·연결하는 Open WebUI 배포. | `-n/--name`, `--backend-url`, `--nodeport` (`30080`) |
| [`deploy-monitoring.sh`](../../../scripts/usecases/kserve/deploy-monitoring.sh) | `kube-prometheus-stack`, DCGM/KServe `ServiceMonitor`, 공식 DCGM·vLLM Grafana 대시보드 설치. | `--nodeport` (`30300`), `--password` (`admin`) |
| [`deploy-private-registry.sh`](../../../scripts/usecases/kserve/deploy-private-registry.sh) & [`config-registry-access.sh`](../../../scripts/usecases/kserve/config-registry-access.sh) | 클러스터 내부 HTTP 레지스트리(`:30500`) 구축 및 전체 노드 `containerd` 레지스트리 접근 설정. | *(없음)* |
| [`examples/`](../../../scripts/usecases/kserve/examples/) (`a-sklearn-isvc.sh`, `build-serve-custom-model.sh`, `c-plain-deployment.sh`) | A(무빌드 KServe 런타임) · B(커스텀 컨테이너) · C(일반 FastAPI Deployment) 서빙 비교 데모. | *(없음)* |

---

## 검증 및 트러블슈팅

```bash
kubectl get isvc
kubectl get pods -l serving.kserve.io/inferenceservice -o wide
curl -s http://<CONTROL_PLANE_IP>:30800/openai/v1/models | jq .
```

- **모델 아키텍처 미인식 오류**: KServe `v0.19`에 번들된 vLLM 버전이 지원하지 않는 최신 아키텍처일 수 있으므로 `Qwen2.5`, `Llama-3.x`, `Mistral`, `Phi-4` 등 검증된 모델 계열을 선택한다.
- **Time-Slicing 환경 OOM**: Time-Slicing은 VRAM을 물리 격리하지 않으므로 반드시 모델마다 `--gpu-mem-util`(예: 2모델 시 각 `0.45`)을 지정해야 한다. A100/H100에서는 하드웨어 VRAM 격리를 제공하는 MIG(`config-gpu-mig.sh`)를 권장한다.
- **MIG 적용 시 기존 파드 재시작**: MIG 프로파일 변경 시 GPU가 리셋되며 `nvidia.com/mig.config.state=success` 도달까지 1~3분 소요된다.
