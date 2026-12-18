# 멀티클라우드 중첩 OpenStack 클라우드 배포 및 동적 CSP 등록

> 🌐 **Language**: **한국어** | [English](../en/openstack-nested-cloud.md) · [📚 전체 유스케이스 목록](README.md)

**글로벌 리전의 베어메탈 인스턴스 위에 자체 호스팅 OpenStack 프라이빗 클라우드(DevStack 또는 Docker 기반 Kolla-Ansible)를 자동 구축하고, 서버 재시작 없이 CB-Tumblebug에 신규 CSP로 즉시 동적 등록하는 유스케이스.**

- **스크립트 디렉토리**: [`scripts/usecases/openstack/`](../../../scripts/usecases/openstack/) (DevStack) 및 [`scripts/usecases/openstack/kolla/`](../../../scripts/usecases/openstack/kolla/) (Kolla-Ansible)
- **CB-MapUI 카테고리**: `☁️ OpenStack (Kolla-Ansible)` *(지속 운영 권장)*, `☁️ OpenStack (DevStack)` *(경량 개발/테스트용)* + **런타임 CSP 등록 기능**
- **내장 인프라 템플릿**: `infra-usecase-multi-openstack-base` (글로벌 9개 AWS `m5.metal` 리전)

---

## 개요

멀티클라우드 연합(Federation), 소버린 프라이빗 클라우드 검증, 또는 CB-Tumblebug의 1:N OpenStack 계열 CSP 지원 기능을 시험하려면 지리적으로 분산된 다수의 OpenStack 클라우드가 필요하다. 물리 서버를 직접 구축하는 대신 퍼블릭 클라우드의 **베어메탈 VM**(예: AWS `m5.metal`, 하드웨어 KVM 지원) 위에 OpenStack을 자동 배포하면 1시간 이내에 글로벌 멀티 OpenStack 실험 환경을 확보할 수 있다.

이 유스케이스는 **OpenStack `2025.2`**(Keystone, Nova/KVM, Ubuntu 22.04 클라우드 이미지가 적재된 Glance, Neutron, Cinder, Horizon 및 CB-Spider `gophercloud v2` 호환 서비스 카탈로그)를 자동 구축하고, 생성된 OpenStack을 **다시 CB-Tumblebug의 신규 CSP로 등록**하여 동일한 Cloud-Barista 지도 위에서 중첩 VM을 프로비저닝할 수 있게 해준다.

### DevStack vs. Kolla-Ansible 비교

| 구분 | **DevStack** (`scripts/usecases/openstack/`) | **Kolla-Ansible** (`scripts/usecases/openstack/kolla/`) |
|---|---|---|
| **권장 용도** | 단발성 경량 개발·테스트 | 지속적 테스트·프로덕션급 **(권장)** |
| **실행 구조** | OS 프로세스 + Apache 경로 프록시 (`/identity`, `/compute/v2.1`) | Docker 컨테이너(`kolla_keystone`, `kolla_nova` 등) + 표준 포트(`:5000`, `:8774`, `:9292`, `:9696`, `:8776`, `:80`) |
| **재부팅 후 유지** | ❌ 불가 (`stack.sh` 재실행 필요) | ✅ 가능 (Docker 자동 재시작 정책으로 복구) |
| **설치 소요 시간** | 약 20~40분 (원격 명령 타임아웃 `120분` 필요, MapUI 자동 설정) | 약 20~40분 |
| **CB-Spider 호환** | `load-balancer`(Octavia), `shared-file-system`(Manila) 플레이스홀더 자동 생성 | 동일하게 플레이스홀더 자동 생성 |

### 이 유스케이스의 의미와 가치

1. **1시간 만에 완성하는 글로벌 "Cloud-on-Cloud" 멀티 OpenStack**: `infra-usecase-multi-openstack-base` 템플릿으로 서울·홍콩·스톡홀름·캐나다·미국 서부·상파울루·케이프타운·시드니·밀라노 등 9개 리전에 베어메탈 OpenStack을 병렬 배포하고 각각을 독립 CSP(`openstack-<infraId>-<nodeId>`)로 운영할 수 있다.
2. **무중단 동적 CSP 등록 (Runtime CSP Registration)**: CB-MapUI가 설치 스크립트 출력의 `cloudinfo.yaml` / `credentials.yaml` 스니펫을 자동 파싱하여 CB-Tumblebug의 런타임 API(`POST /cloudInfo/{provider}` → `POST /credential` → `GET /loadAssets?providers={provider}`)를 순차 호출한다. 서버 재시작이나 전체 `make init` 없이 수초 만에 새 OpenStack의 스펙·이미지를 적재하고 즉시 VM 생성에 활용할 수 있다.
3. **완전한 생명주기 및 IP 변경 복구**: 등록 정보 재출력(`2.getRegistrationInfo.sh`), VM 중지/재시작으로 공인 IP가 변경됐을 때 Keystone 서비스 카탈로그 엔드포인트를 일괄 갱신하는 스크립트(`3.updateEndpoints.sh`), 재설치용 정리 스크립트(`4.cleanDevStack.sh` / `4.cleanKolla.sh`)까지 완비한다.

---

## 아키텍처

```mermaid
flowchart TB
    subgraph ControlPlane["Cloud-Barista 컨트롤 플레인"]
        MapUI["CB-MapUI (:1324)<br/>1. OpenStack 자동 배포<br/>2. YAML 붙여넣기 → 런타임 CSP 등록"]
        TB["CB-Tumblebug (:1323)<br/>1:N OpenStack 계열 CSP 지원"]
        Spider["CB-Spider (:1024)<br/>openstack-driver (gophercloud v2)"]
        MapUI --> TB --> Spider
    end

    subgraph BareMetal["AWS 베어메탈 노드 (예: m5.metal, KVM)"]
        subgraph OS["자체 호스팅 OpenStack 2025.2 (Kolla 컨테이너 또는 DevStack)"]
            Horizon["Horizon 대시보드 :80"]
            Keystone["Keystone :5000 (Kolla) / :80/identity (DevStack)"]
            Nova["Nova :8774 + Placement :8780 + noVNC :6080"]
            Glance["Glance :9292 (Ubuntu 22.04 이미지)"]
            Neutron["Neutron :9696"]
            Cinder["Cinder :8776 (50 GiB LVM 루프백)"]
        end
        KVM["하드웨어 KVM 하이퍼바이저"] --> NestedVMs["중첩 OpenStack VM<br/>(CB-Tumblebug으로 프로비저닝!)"]
        Nova --> KVM
    end

    Spider -->|"OpenStack REST API"| OS
```

---

## 사전 요구사항 및 인프라 구성

- **인스턴스 타입**: 하드웨어 KVM을 지원하는 **베어메탈** 인스턴스 (예: AWS `m5.metal`). 비베어메탈은 소프트웨어 에뮬레이션(`qemu`)으로 매우 느림.
  - **비용 유의**: `m5.metal`은 시간당 약 \$4.6 수준이므로 미사용 시 반드시 중지/종료할 것(Elastic IP 또는 `3.updateEndpoints.sh` 활용).
- **OS 및 디스크**: Ubuntu 22.04 LTS (DevStack은 24.04도 지원), 루트 디스크 **100 GB 이상 권장**(`infra-usecase-multi-openstack-base`는 300 GB, Kolla Cinder가 50 GiB 루프백 LVM 할당).
- **내장 템플릿**: `infra-usecase-multi-openstack-base` (`init/templates/infra-usecase-multi-openstack-base.json`).
- **필요한 인바운드 보안 그룹 포트**:

| 배포 방식 | 필수 인바운드 TCP 포트 |
|---|---|
| **Kolla-Ansible** | `80`(Horizon), `5000`(Keystone), `6080`(noVNC), `8774`(Nova), `8776`(Cinder), `8780`(Placement), `9292`(Glance), `9696`(Neutron), `9876`(Octavia) |
| **DevStack** | `80`(Horizon & Keystone), `6080`(noVNC), `8774`(Nova), `8776`(Cinder), `9292`(Glance), `9696`(Neutron), `9876`(Octavia) |

---

## 실행 방법

### 방법 1: CB-MapUI 자동 배포 및 무중단 런타임 CSP 등록 (권장)

1. **베어메탈 인프라 프로비저닝**: `m5.metal` 노드 1대 이상 또는 `infra-usecase-multi-openstack-base` 템플릿으로 인프라를 생성한다.
2. **OpenStack 설치 실행**:
   - **Remote Command**에서 **`☁️ OpenStack (Kolla-Ansible)`** *(권장)* 또는 **`☁️ OpenStack (DevStack)`** 카테고리를 선택하고 **`1. Install Kolla-Ansible`** (또는 **`1. Install DevStack`**)을 실행한다.
   - CB-MapUI가 노드별 고유 CSP 이름과 위치 좌표를 `$$Func(...)`로 자동 주입한다:
     `--csp-name openstack-$$Func(GetInfraId())-$$Func(GetNodeId()) --latitude $$Func(GetLocationLatitude()) --longitude $$Func(GetLocationLongitude()) --location "$$Func(GetLocationDisplay())"`
   - DevStack 프리셋은 원격 명령 타임아웃을 자동으로 `120분`으로 상향하며, `stack.sh`가 세션 분리(detached) 모드로 실행되어 SSH 끊김에도 설치가 중단되지 않는다.
   - **App Readiness 패널**에서 필요한 OpenStack API 포트를 원클릭으로 개방한다.
3. **CB-MapUI 런타임 CSP 등록 (재시작 불필요)**:
   - 1단계 완료 로그(또는 **`2. Get Registration Info`** 출력)의 `cloudinfo.yaml` / `credentials.yaml` 스니펫을 복사한다.
   - CB-MapUI의 **CSP 등록(Register CSP)** 다이얼로그에 붙여 넣으면 모든 필드가 자동 파싱되며, 다음 3개 API를 순서대로 호출한다:
     1. `POST /cloudInfo/{provider}`
     2. `POST /credential`
     3. `GET /loadAssets?providers={provider}` (해당 OpenStack 스펙·이미지만 수초 내 적재)
   - 완료 즉시 새 OpenStack 클라우드가 지도의 해당 위경도 위치에 표시되며 중첩 VM 프로비저닝이 가능하다!
4. **운영 보조 프리셋**:
   - **`3. Update Endpoints (IP changed)`**: 중지/재시작으로 공인 IP가 바뀌었을 때 서비스 카탈로그 URL 일괄 갱신.
   - **`4. Clean / Rollback`**: 실패하거나 오래된 설치 정리 후 재설치 준비.

### 방법 2: 정적 설정 파일 등록 (`make enc-cred && make init`)

영구 설정 파일로 관리하려면([OpenStack 계열 CSP 지원 가이드](../../feature_guide/ko/openstack-type-csp-support.md) 참조):
1. 출력된 `cloudinfo.yaml` 스니펫을 `assets/cloudinfo.yaml`에 추가한다.
2. 출력된 `credentials.yaml` 스니펫을 `~/.cloud-barista/credentials.yaml`에 추가한다.
3. `make enc-cred && make init`을 실행한다.

### 방법 3: 베어메탈 VM 직접 실행 (SSH)

```bash
# Kolla-Ansible (권장)
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/openstack/kolla/1.installKolla.sh -o /tmp/installKolla.sh
bash /tmp/installKolla.sh \
  --csp-name openstack-seoul-1 \
  --password "YourStrongPassword!" \
  --release 2025.2 \
  --latitude 37.5665 --longitude 126.9780 --location "Seoul, South Korea"

# 또는 DevStack
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/openstack/1.installDevStack.sh -o /tmp/installDevStack.sh
bash /tmp/installDevStack.sh --csp-name openstack-devstack --password "YourStrongPassword!" --branch stable/2025.2
```

---

## 스크립트 레퍼런스

| 단계 | DevStack (`scripts/usecases/openstack/`) | Kolla-Ansible (`scripts/usecases/openstack/kolla/`) | 역할 및 주요 옵션 |
|---|---|---|---|
| **1. 설치** | [`1.installDevStack.sh`](../../../scripts/usecases/openstack/1.installDevStack.sh) | [`1.installKolla.sh`](../../../scripts/usecases/openstack/kolla/1.installKolla.sh) | OpenStack `2025.2` 설치, Ubuntu 22.04 이미지 등록, CB-Spider 플레이스홀더 생성 및 등록 YAML 출력 (`--password`, `--branch`/`--release`, `--csp-name`, `--latitude`, `--longitude`, `--location`). |
| **2. 등록정보** | [`2.getRegistrationInfo.sh`](../../../scripts/usecases/openstack/2.getRegistrationInfo.sh) | [`2.getRegistrationInfo.sh`](../../../scripts/usecases/openstack/kolla/2.getRegistrationInfo.sh) | 플레이스홀더·엔드포인트 검증 및 `cloudinfo.yaml` / `credentials.yaml` 스니펫 재출력. |
| **3. IP 갱신** | [`3.updateEndpoints.sh`](../../../scripts/usecases/openstack/3.updateEndpoints.sh) | [`3.updateEndpoints.sh`](../../../scripts/usecases/openstack/kolla/3.updateEndpoints.sh) | 공인 IP 변경 시 Keystone 서비스 카탈로그 엔드포인트 일괄 수정. |
| **4. 정리** | [`4.cleanDevStack.sh`](../../../scripts/usecases/openstack/4.cleanDevStack.sh) | [`4.cleanKolla.sh`](../../../scripts/usecases/openstack/kolla/4.cleanKolla.sh) | 재설치를 위한 롤백 및 정리 (`--full` 시 소스/Docker 이미지 포함 완전 삭제). |

---

## 검증 및 트러블슈팅

- **Horizon 대시보드**: `http://<PUBLIC_IP>/` (Kolla) 또는 `http://<PUBLIC_IP>/dashboard` (DevStack), 계정 `admin`, 기본 비밀번호 `cbtumblebug` *(테스트 외 환경에서는 반드시 변경)*.
- **"No suitable endpoint could be found in the service catalog"**: CB-Spider(`gophercloud v2`)가 `block-storage`, `load-balancer`, `shared-file-system` 서비스 타입을 모두 확인한다. `2.getRegistrationInfo.sh` 또는 `3.updateEndpoints.sh`를 실행하면 누락된 플레이스홀더가 자동 복구된다.
- **재부팅 후 Kolla 컨테이너 미기동 시**: `docker restart $(docker ps -a --filter "name=kolla" -q)`.
- **중첩 VM 서비스 외부 노출**: 베어메탈 호스트에서 CB-MapUI의 `🌐 Network → Port Forwarding: Add rule`(`iptables DNAT`)을 사용해 외부 포트를 OpenStack 플로팅 IP로 포워딩할 수 있다.
