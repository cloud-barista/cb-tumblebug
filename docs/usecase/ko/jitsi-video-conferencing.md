# Jitsi Meet 멀티클라우드 자체 호스팅 화상회의

> 🌐 **Language**: **한국어** | [English](../en/jitsi-video-conferencing.md) · [📚 전체 유스케이스 목록](README.md)

**참가자와 가장 가까운 클라우드 리전에 고화질(1080p AV1/VP9)·자동 HTTPS(Let's Encrypt)·대규모 회의 최적화 커널 튜닝이 적용된 [Jitsi Meet](https://jitsi.org/) 자체 호스팅 화상회의 서버를 자동 구축하는 유스케이스.**

- **스크립트 디렉토리**: [`scripts/usecases/jitsi/`](../../../scripts/usecases/jitsi/)
- **핵심 스크립트**: `startServer.sh`, `statusServer.sh`, `stopServer.sh`
- **CB-MapUI 카테고리**: `🔧 Utility → Install Jitsi (Video Conf)`

---

## 개요

**[Jitsi Meet](https://jitsi.org/)**는 **Prosody**(XMPP 시그널링), **Jicofo**(회의 세션 제어), **Jitsi Videobridge 2(`jvb`)**(UDP `10000` 기반 SFU 미디어 라우터), **Jitsi Meet Web**(nginx 웹 클라이언트)으로 구성된 오픈소스 WebRTC 화상회의 플랫폼이다.

`scripts/usecases/jitsi/startServer.sh`는 총 11단계의 비대화형 고품질 배포 파이프라인을 수행한다:
1. 사전 CPU·RAM·디스크 점검 및 입력된 DNS A 레코드(`dig +short`)에서 공인 IP 자동 해석.
2. ICE 후보 수집이 루프백(`127.0.0.1`)으로 꼬이지 않도록 호스트명 및 `/etc/hosts` 설정.
3. Prosody·Jitsi 공식 저장소 등록 및 `debconf` 기반 비대화형 `jitsi-meet` 설치.
4. `certbot`과 `install-letsencrypt-cert.sh`를 통해 Let's Encrypt HTTPS 인증서 자동 발급.
5. **고화질 미디어 튜닝 (`config.js` 및 `jvb.conf`)**: 1080p/30fps, `AV1 > VP9 > VP8 > H264` 코덱 우선순위, 최대 8 Mbps 비트레이트 티어, `enableLayerSuspension: true`, `maxFullResolutionParticipants: -1`, P2P AV1, 128 kbps 스테레오 Opus 오디오, JVB 720p 온스테이지 설정 적용.
6. **커널 및 대규모 회의 최적화**: WebRTC 패킷 드롭 방지를 위해 UDP 커널 버퍼(`rmem_max=100 MB`, `wmem_max=100 MB`, `netdev_max_backlog=100000`)를 상향하고, 100명 이상 회의를 위해 `systemd` 파일·프로세스·태스크 한도를 `65000`으로 설정.

### 이 유스케이스의 의미와 가치

- **지리적 근접성 기반 초저지연 화상회의**: CB-Tumblebug으로 참가자들이 위치한 리전(서울·프랑크푸르트·미 서부 등)에 즉시 화상회의 서버를 생성하고, [글로벌 DNS 관리(Route53)](../../feature_guide/ko/global-dns-management.md) 기능과 연계해 도메인까지 빠르게 연결할 수 있다.
- **구독료 없는 프라이빗·소버린 화상회의**: 기밀 회의나 단기 워크숍 시 영상·음성 트래픽을 완전히 통제 가능한 자체 클라우드 VM에 유지하고, 회의 종료 후 VM을 삭제해 비용을 최소화한다.

---

## 아키텍처

```mermaid
flowchart TB
    DNS["DNS A 레코드<br/>(예: CB-Tumblebug 글로벌 DNS Route53)<br/>meet.example.com → 노드 공인 IP"]
    Participants["회의 참가자 (웹 브라우저 / 모바일)"]
    LE["Let's Encrypt ACME"]

    subgraph CloudVM["멀티클라우드 VM (Ubuntu 22.04, 4~8 GB RAM)"]
        Web["nginx + Jitsi Meet Web<br/>HTTPS :443 / HTTP :80<br/>(AV1/VP9 1080p, 128 kbps 스테레오)"]
        Prosody["Prosody (XMPP 시그널링)"]
        Jicofo["Jicofo (회의 포커스)"]
        JVB["Jitsi Videobridge 2 (SFU)<br/>UDP :10000 + 100 MB 커널 버퍼"]
        TURN["STUN/TURN<br/>UDP :3478 / TCP :5349"]
        Web --> Prosody --> Jicofo --> JVB
    end

    Participants -->|"DNS 조회"| DNS
    Participants -->|"HTTPS :443 (웹/시그널링)"| Web
    Participants <-->|"WebRTC 미디어 UDP :10000"| JVB
    Participants -.->|"NAT 폴백 :3478/:5349"| TURN
    LE -.->|"HTTP-01 인증 :80"| Web
```

---

## 사전 요구사항 및 인프라 구성

- **DNS A 레코드 사전 설정 (필수)**: 스크립트 실행 전에 `<DNS_DOMAIN>`(예: `meet.example.com`)의 A 레코드가 대상 VM 공인 IP를 가리켜야 한다(CB-Tumblebug 글로벌 DNS API로 자동 등록 가능).
- **권장 VM 사양**: Ubuntu 22.04 LTS, **2 vCPU 이상**, **4 GB RAM 이상 (8 GB 권장** — Java 기반 `jitsi-videobridge2` OOM 방지), **디스크 30 GB 이상**.
- **필요한 인바운드 보안 그룹 포트**:

| 포트 | 프로토콜 | 용도 |
|---|---|---|
| `80` | TCP | HTTP 리다이렉트 및 Let's Encrypt 인증 |
| `443` | TCP | HTTPS Jitsi Meet 웹 UI 및 시그널링 |
| `10000` | UDP | **JVB WebRTC 미디어(RTP/RTCP)** — 음성/영상 필수 |
| `3478` | UDP | STUN / TURN |
| `5349` | TCP | TURN over TLS |

---

## 실행 방법

### 방법 1: CB-MapUI 자동화 실행 (권장)

1. Ubuntu 22.04 VM(4 GB RAM+)을 프로비저닝하고 도메인 A 레코드를 해당 VM 공인 IP로 연결한다.
2. **Remote Command** → **`🔧 Utility`** → **`Install Jitsi (Video Conf)`** 선택.
3. 통합 파라미터 폼에 입력:
   - `DNS_DOMAIN`: 예) `meet.example.com`
   - `EMAIL_ADDRESS`: Let's Encrypt 인증서 알림용 이메일
4. App Readiness 바에서 필수 포트(`80/TCP`, `443/TCP`, `5349/TCP`, `3478/UDP`, `10000/UDP`)를 원클릭 개방하고 실행한다.
5. 완료 후 표시되는 **`Jitsi Video`** 링크(`https://<DNS_DOMAIN>`)를 클릭해 회의를 시작한다.

### 방법 2: CB-Tumblebug REST API / 직접 실행 (SSH)

```bash
# 대상 VM에서 실행 (또는 POST /ns/{nsId}/cmd/infra/{infraId}?nodeId=<id>&async=true):
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/jitsi/startServer.sh \
  | sudo bash -s -- meet.example.com admin@example.com

# 상태 확인 및 중지:
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/jitsi/statusServer.sh | sudo bash
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/jitsi/stopServer.sh | sudo bash
```

---

## 검증 및 트러블슈팅

- **Let's Encrypt 발급 실패 (자체 서명 인증서로 폴백)**: `80/TCP` 개방과 DNS 전파를 확인한 뒤 아래 명령으로 재시도한다:
  `echo 'admin@example.com' | sudo /usr/share/jitsi-meet/scripts/install-letsencrypt-cert.sh`
- **영상/음성이 연결되지 않음**: 보안 그룹에 `10000/UDP`가 열려 있는지 확인하고 `sudo systemctl status prosody jicofo jitsi-videobridge2`로 데몬 상태를 점검한다.
- **스피커 에코 발생 시**: 스테레오 Opus(`128 kbps`)는 헤드셋 환경에서 고음질을 제공하나 에코 캔슬레이션이 비활성화되므로, 스피커 사용 시 `/etc/jitsi/meet/<DNS>-config.js`에서 `stereo: true`를 비활성화한다.
