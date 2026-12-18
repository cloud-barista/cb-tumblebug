# 멀티클라우드 Ceph 분산 스토리지 클러스터

> 🌐 **Language**: **한국어** | [English](../en/ceph-distributed-storage.md) · [📚 전체 유스케이스 목록](README.md)

**CB-Tumblebug VM 위에 `cephadm` 기반 Ceph(Reef `18.2.0`) 분산 스토리지 클러스터를 구축하고, 멤버 노드 확장 및 Flask 기반 RADOS 실시간 객체 읽기/쓰기 데모 앱까지 구동하는 유스케이스.**

- **스크립트 디렉토리**: [`scripts/usecases/ceph/`](../../../scripts/usecases/ceph/)
- **핵심 파일**: `1.setupCephMaster.sh`, `2.setupCephMemberWithPubKey.sh`, `3.setupDemoAppDepenancies.sh`, `app.py`

---

## 개요

**[Ceph](https://ceph.io/)**는 단일 장애점 없이 오브젝트(RADOS/RGW), 블록(RBD), 파일(CephFS) 스토리지를 통합 제공하는 오픈소스 소프트웨어 정의 스토리지(SDS) 플랫폼이다.

이 유스케이스는 컨테이너 기반 **Ceph Reef (`18.2.0`)** 클러스터를 `cephadm`으로 단계별 구축한다:
1. **마스터 노드 부트스트랩 (`1.setupCephMaster.sh`)**: Docker와 `cephadm`(Reef)을 설치하고 `--ssh-user cb-user`로 초기 MON·MGR·HTTPS 대시보드(`:8443`)를 기동한다.
2. **멤버 노드 준비 (`2.setupCephMemberWithPubKey.sh`)**: Docker를 설치하고 마스터의 Ceph 클러스터 SSH 공개키를 `~/.ssh/authorized_keys`에 등록해 `ceph orch host add`로 즉시 클러스터에 편입할 수 있게 준비한다.
3. **RADOS 읽기/쓰기 데모 앱 (`3.setupDemoAppDepenancies.sh` + `app.py`)**: `/etc/ceph/ceph.conf`에 직접 연결해 `mypool` 풀을 생성하고, 브라우저 버튼으로 `Faker` 더미 객체를 연속 기록·실시간 조회·일괄 삭제하며 분산 스토리지 동작을 직관적으로 시연한다.

### 이 유스케이스의 의미와 가치

- **클라우드 독립적 소프트웨어 정의 스토리지**: 특정 CSP의 블록/오브젝트 스토리지에 종속되지 않고, 여러 VM에 부착한 데이터 디스크를 하나의 복제형 Ceph 스토리지 풀로 통합하는 패턴을 검증한다.
- **CB-Tumblebug DataDisk 및 상태 유지(Stateful) 워크로드 실증**: 멀티클라우드 VM과 DataDisk 부착 생명주기를 실제 분산 스토리지 I/O 워크로드와 결합해 검증할 수 있다.

---

## 아키텍처

```mermaid
flowchart TB
    Admin["운영자 / 브라우저"]
    Admin -->|"HTTPS :8443 (Ceph 대시보드)"| Master
    Admin -->|"HTTP :5000 (Flask RADOS 데모)"| DemoApp

    subgraph Cluster["CB-Tumblebug Ceph Reef 클러스터 (cephadm + Docker)"]
        subgraph Master["Ceph 마스터 노드"]
            MON["MON / MGR / Dashboard :8443"]
            DemoApp["app.py (Flask + python-rados)<br/>Pool: mypool"]
        end

        subgraph Members["Ceph 멤버 노드 (스토리지 / OSD 호스트)"]
            M1["멤버 1<br/>(Docker + Ceph SSH 키 + OSD 디스크)"]
            M2["멤버 2<br/>(Docker + Ceph SSH 키 + OSD 디스크)"]
        end

        MON <-->|"cephadm SSH (cb-user) + Ceph 클러스터 포트"| M1
        MON <-->|"cephadm SSH (cb-user) + Ceph 클러스터 포트"| M2
    end
```

---

## 사전 요구사항 및 인프라 구성

- **OS**: **Ubuntu 22.04 LTS** (3개 스크립트 모두 Ubuntu 22.04를 명시적으로 검증).
- **디스크**: OSD 구성을 위해 스토리지 노드별로 포맷되지 않은 원시(Raw) DataDisk를 1개 이상 부착 권장.
- **필요한 인바운드 보안 그룹 포트**:

| 포트 | 프로토콜 | 서비스 |
|---|---|---|
| `8443` | TCP | **Ceph Manager 대시보드** (HTTPS) — 내 IP(`/32`)로 CIDR 제한 권장 |
| `3300`, `6789` | TCP | Ceph Monitor v2 / v1 (클러스터 노드 간 통신) |
| `6800-7300` | TCP | Ceph OSD / MGR 데몬 (클러스터 노드 간 통신) |
| `5000` | TCP | Flask RADOS 데모 앱 (`app.py`, 선택) |

---

## 실행 방법

### 방법 1: CB-Tumblebug REST API / CB-MapUI 사용자 정의 명령

마스터와 멤버 노드 간 공개키 전달이 필요하므로 CB-MapUI의 커스텀 원격 명령 또는 REST API로 순차 실행한다:

```bash
export TB_ENDPOINT="http://localhost:1323/tumblebug"
export TB_AUTH="default:default"
export NS_ID="default"
export INFRA_ID="mc-ceph"

# 1. 마스터 노드(g1-1)에 Ceph 부트스트랩
curl -sS -u "$TB_AUTH" -X POST \
  "${TB_ENDPOINT}/ns/${NS_ID}/cmd/infra/${INFRA_ID}?nodeId=g1-1&async=true" \
  -H "Content-Type: application/json" \
  -d '{"command":["curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/ceph/1.setupCephMaster.sh -o ~/1.setupCephMaster.sh && chmod +x ~/1.setupCephMaster.sh && ~/1.setupCephMaster.sh"]}'

# 2. 마스터에서 Ceph SSH 공개키 조회
curl -sS -u "$TB_AUTH" -X POST \
  "${TB_ENDPOINT}/ns/${NS_ID}/cmd/infra/${INFRA_ID}?nodeId=g1-1" \
  -H "Content-Type: application/json" \
  -d '{"command":["sudo ceph cephadm get-pub-key"]}'

# 3. 멤버 노드들에 공개키 등록 및 Docker 설치
curl -sS -u "$TB_AUTH" -X POST \
  "${TB_ENDPOINT}/ns/${NS_ID}/cmd/infra/${INFRA_ID}?labelSelector=role=member" \
  -H "Content-Type: application/json" \
  -d '{"command":["curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/ceph/2.setupCephMemberWithPubKey.sh -o ~/2.setupCephMember.sh && chmod +x ~/2.setupCephMember.sh && ~/2.setupCephMember.sh \"<CEPH_PUB_KEY>\""]}'
```

### 방법 2: 대상 VM 직접 실행 (SSH)

```bash
# 1. Ceph 마스터 VM (Ubuntu 22.04):
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/ceph/1.setupCephMaster.sh -o 1.setupCephMaster.sh
chmod +x 1.setupCephMaster.sh && ./1.setupCephMaster.sh
# 출력된 admin 대시보드 초기 비밀번호를 기록하고 공개키 조회:
sudo ceph cephadm get-pub-key

# 2. 각 멤버 VM:
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/ceph/2.setupCephMemberWithPubKey.sh -o 2.setupCephMemberWithPubKey.sh
chmod +x 2.setupCephMemberWithPubKey.sh
./2.setupCephMemberWithPubKey.sh "<복사한_CEPH_공개키>"

# 3. 마스터 VM에서 멤버 호스트 편입 및 가용 디스크 OSD 등록:
sudo ceph orch host add <MEMBER_HOSTNAME> <MEMBER_IP>
sudo ceph orch apply osd --all-available-devices

# 4. (선택) RADOS 읽기/쓰기 데모 웹 앱 기동:
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/ceph/3.setupDemoAppDepenancies.sh | bash
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/ceph/app.py -o app.py
sudo python3 app.py
```

---

## 스크립트 레퍼런스

| 파일 | 역할 |
|---|---|
| [`1.setupCephMaster.sh`](../../../scripts/usecases/ceph/1.setupCephMaster.sh) | Ubuntu 22.04 검증, Docker 및 `cephadm` Reef(`18.2.0`) 설치, `cb-user` 기반 Ceph 부트스트랩 및 대시보드(`:8443`) 활성화. |
| [`2.setupCephMemberWithPubKey.sh`](../../../scripts/usecases/ceph/2.setupCephMemberWithPubKey.sh) | 멤버 노드에 Docker 설치 후 마스터의 Ceph SSH 공개키(`$1`)를 `~/.ssh/authorized_keys`에 추가. |
| [`3.setupDemoAppDepenancies.sh`](../../../scripts/usecases/ceph/3.setupDemoAppDepenancies.sh) | 데모 앱 실행용 `python3-pip`, `Faker`, `Flask` 설치. |
| [`app.py`](../../../scripts/usecases/ceph/app.py) | Ceph `mypool`에 더미 객체를 기록·조회·삭제하는 Flask 웹 데모 앱. |

---

## 검증 및 트러블슈팅

```bash
sudo ceph status
sudo ceph orch host ls --detail
sudo ceph osd tree
```

- **대시보드 접속**: `https://<MASTER_PUBLIC_IP>:8443` (자체 서명 인증서 허용, 계정 `admin`, 초기 비밀번호는 부트스트랩 출력 참조).
- **OS 버전 오류**: 스크립트가 Ubuntu `22.04`를 강제 검사하므로 Ubuntu 22.04 LTS 이미지를 사용한다.
- **OSD 미생성 / `HEALTH_WARN`**: 노드에 미사용 DataDisk를 연결한 뒤 `sudo ceph orch device ls`와 `sudo ceph orch apply osd --all-available-devices`를 실행한다.
