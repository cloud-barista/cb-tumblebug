# Xonotic 멀티클라우드 저지연 FPS 게임 서버

> 🌐 **Language**: **한국어** | [English](../en/xonotic-game-server.md) · [📚 전체 유스케이스 목록](README.md)

**글로벌 멀티클라우드 리전에 AI 봇이 포함된 오픈소스 [Xonotic](https://xonotic.org/) (`0.8.6`) 전용 아레나 FPS 게임 서버를 `systemd` 서비스로 자동 배포하여 지연 민감형 멀티클라우드 인프라를 실증하는 유스케이스.**

- **스크립트 디렉토리**: [`scripts/usecases/xonotic/`](../../../scripts/usecases/xonotic/)
- **핵심 스크립트**: `startServer.sh`, `statusServer.sh`, `stopServer.sh`
- **CB-MapUI 카테고리**: `🎮 Game → Xonotic (FPS Game)` (시작·상태 조회·중지 생명주기 통합 지원)

---

## 개요

**[Xonotic](https://xonotic.org/)**은 50 ms 이하의 네트워크 지연 시간이 플레이 체감 품질을 즉각 좌우하는 오픈소스 아레나 FPS 게임이다.

`scripts/usecases/xonotic/startServer.sh`는 `xonotic-0.8.6.zip`을 다운로드해 전용 서버 설정(`sv_public 1`, `maxplayers 32`, 서버명·포트·AI 봇 수·난이도 커스터마이징)을 생성하고 `xonotic-linux64-dedicated`를 `xonotic.service` systemd 서비스(`/var/log/xonotic/` 로깅)로 구동하여, PC 클라이언트가 `<PUBLIC_IP>:<PORT>`로 즉시 접속해 플레이할 수 있게 만든다.

### 이 유스케이스의 의미와 가치

- **지연 민감형 멀티클라우드 배치 효과의 직관적 체감**: 배치 작업과 달리 실시간 FPS 게임은 서울·도쿄·미 서부 등 클라우드 리전 위치에 따른 핑(Ping)과 응답성 차이를 사용자가 직접 체감할 수 있는 훌륭한 데모 시나리오다.
- **Infra ID 기반 자동 서버 명명**: CB-MapUI가 `Cloud-Barista-$$Func(GetInfraId())`로 서버명을 자동 부여하고 `<PUBLIC_IP>:26000`을 출력하므로, 게임 내 서버 목록에서 방금 배포한 클라우드 노드를 즉시 식별할 수 있다.

---

## 아키텍처

```mermaid
flowchart LR
    Players["PC Xonotic 클라이언트<br/>(xonotic.org/download)"]
    Players -->|"UDP/TCP :26000 (최저 지연 리전 접속)"| S1
    Players -.->|"UDP/TCP :26000"| S2

    subgraph MultiCloud["멀티클라우드 게임 Infra (CB-Tumblebug)"]
        S1["리전 A (예: AWS 서울)<br/>xonotic.service (최대 32인 + AI 봇)"]
        S2["리전 B (예: GCP 도쿄)<br/>xonotic.service (최대 32인 + AI 봇)"]
    end
```

---

## 사전 요구사항 및 보안 그룹 포트

- **OS**: Ubuntu / Debian (x86_64), 2 vCPU+, 2 GB RAM+, 디스크 여유 5 GB+ (`xonotic-0.8.6.zip` 약 1.2 GB).
- **필수 인바운드 보안 그룹 포트**:

| 포트 | 프로토콜 | 용도 |
|---|---|---|
| `26000` *(또는 사용자 지정 `$2`)* | **UDP** | 실시간 게임 패킷 트래픽 |
| `26000` *(또는 사용자 지정 `$2`)* | **TCP** | 서버 상태 조회 |

---

## 실행 방법

### 방법 1: CB-MapUI 자동화 실행 (권장)

1. **Remote Command** → **`🎮 Game`** → **`Xonotic (FPS Game)`** 선택.
2. CB-MapUI가 아래 3개 명령을 자동 구성한다:
   - `startServer.sh` 다운로드
   - `sudo ~/startServer.sh Cloud-Barista-$$Func(GetInfraId()) 26000 8 8` (AI 봇 8명, 난이도 8)
   - `echo '$$Func(GetPublicIP(target=this,postfix=:26000))'`
3. App Readiness 바에서 `UDP 26000`, `TCP 26000` 포트를 원클릭 개방한 뒤 실행한다.
4. CB-MapUI의 앱 **Status** / **Stop** 버튼(`statusServer.sh` / `stopServer.sh`)으로 상태를 확인하거나 중지할 수 있다.

### 방법 2: 대상 VM 직접 실행 (SSH 또는 REST API)

```bash
BASE="https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/xonotic"

# 설치 및 실행: startServer.sh [서버명] [포트] [봇수] [봇난이도]
wget "$BASE/startServer.sh" -O ~/startServer.sh && chmod +x ~/startServer.sh
sudo ~/startServer.sh "Cloud-Barista-Seoul" 26000 8 8

# 상태 확인 및 중지:
wget "$BASE/statusServer.sh" -O ~/statusServer.sh && chmod +x ~/statusServer.sh && sudo ~/statusServer.sh
wget "$BASE/stopServer.sh"   -O ~/stopServer.sh   && chmod +x ~/stopServer.sh   && sudo ~/stopServer.sh
```

---

## 스크립트 레퍼런스 및 게임 접속 방법

| 스크립트 | 위치 인자 (기본값) | 설명 |
|---|---|---|
| [`startServer.sh`](../../../scripts/usecases/xonotic/startServer.sh) | `[serverName]` (`Xonotic-0.8.6-Cloud-Barista`), `[port]` (`26000`), `[numBot]` (`2`), `[skillBot]` (`5`) | Xonotic `0.8.6` 다운로드, `server.cfg` 생성 및 `xonotic.service` 활성화·기동. |
| [`statusServer.sh`](../../../scripts/usecases/xonotic/statusServer.sh) | *(없음)* | `xonotic.service` 실행 상태 및 PID 확인. |
| [`stopServer.sh`](../../../scripts/usecases/xonotic/stopServer.sh) | *(없음)* | `xonotic.service` 중지. |

**접속 방법**: [xonotic.org/download](https://xonotic.org/download/)에서 무료 클라이언트를 설치한 뒤 **Multiplayer → Join** 메뉴에서 `<PUBLIC_IP>:26000`으로 직접 접속하거나 공개 서버 목록에서 `Cloud-Barista`를 검색한다.
