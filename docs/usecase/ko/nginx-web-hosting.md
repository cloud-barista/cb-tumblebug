# Nginx 멀티클라우드 웹 서버 및 정적 앱 호스팅

> 🌐 **Language**: **한국어** | [English](../en/nginx-web-hosting.md) · [📚 전체 유스케이스 목록](README.md)

**글로벌 멀티클라우드 노드에 호스트 공인 IP·위치 확인 페이지를 제공하는 Nginx 웹 서버를 일괄 배포하고, CB-MapUI 파일 전송과 결합해 정적 웹사이트·HTML5 게임 센터를 원클릭으로 호스팅하는 유스케이스.**

- **스크립트 디렉토리**: [`scripts/usecases/nginx/`](../../../scripts/usecases/nginx/) (`startServer.sh`, `game/index.html`)
- **CB-MapUI 카테고리**: `🔧 Utility → Install Web Server`, `Move files to web root`, `Extract archive to web root`
- **내장 템플릿**: `infra-usecase-aws-ap-northeast-2-web`, `sg-usecase-web`, `initscript-nginx`

---

## 개요

이 경량 유스케이스는 CB-Tumblebug의 **글로벌 멀티클라우드 웹 배포**와 **원격 파일 전송** 기능을 가장 빠르게 검증할 수 있도록 설계되었다:
1. **`startServer.sh`**: Nginx 설치, IPv6 기본 리스너 충돌 비활성화, 포트 `80` 기동 후 `/var/www/html/index.nginx-debian.html`에 노드의 **호스트 공인 IP**, 2초 자동 새로고침(`<meta http-equiv="refresh" content="2">`), IP 지리 위치 확인 링크를 자동 삽입한다. **글로벌 DNS 지리적 근접 라우팅(Route53)**이나 **NLB 부하 분산** 테스트 시 어떤 클라우드·리전이 응답했는지 즉시 시각적으로 확인할 수 있다.
2. **정적 사이트 아카이브 배포 및 샘플 게임 센터 (`game/index.html`)**: CB-Tumblebug의 SCP 파일 전송 기능으로 `.zip`, `.tar.gz`, `.tgz`, `.tar.bz2` 압축 파일을 `/home/cb-user/`에 업로드한 뒤 CB-MapUI `Install Web Server`를 실행하면 자동으로 `/var/www/html/`에 압축 해제·배포된다. 함께 제공되는 [`game/index.html`](../../../scripts/usecases/nginx/game/index.html)은 **Cloud-Barista Game Center** 데모 페이지로 바로 업로드해 호스팅할 수 있다.

### 이 유스케이스의 의미와 가치

- **멀티클라우드 프로비저닝·글로벌 DNS의 표준 스모크 테스트**: `t3.small` 같은 최소 사양 VM에서 수초 만에 실행되어 10개 CSP의 프로비저닝, 보안 그룹, DNS 라우팅, 장애 조치(Failover)를 즉각 검증할 수 있다.
- **엣지 정적 앱 동시 배포 실증**: Bastion 기반 파일 전송(`POST /file/infra/{infraId}`)과 원격 명령을 결합해 전 세계 수십 개 노드에 정적 프론트엔드를 일괄 배포하는 워크플로우를 보여준다.

---

## 아키텍처

```mermaid
flowchart LR
    User["글로벌 최종 사용자"] -->|"DNS 지리적 근접 라우팅 / NLB / 직접 HTTP :80"| Routing["Route53 글로벌 DNS 또는 직접 IP"]

    Routing --> N1["노드 1 (AWS 서울)<br/>Nginx :80<br/>호스트 IP·위치 표시 / 정적 사이트"]
    Routing --> N2["노드 2 (GCP 유럽)<br/>Nginx :80<br/>호스트 IP·위치 표시 / 정적 사이트"]
    Routing --> N3["노드 3 (Azure 미국)<br/>Nginx :80<br/>호스트 IP·위치 표시 / 정적 사이트"]

    MapUI["CB-MapUI / CB-Tumblebug"] -.->|"1. 파일 전송 (선택: .zip/.tgz)<br/>2. 원격 명령: startServer.sh"| N1
    MapUI -.-> N2
    MapUI -.-> N3
```

---

## 사전 요구사항 및 보안 그룹 포트

- **OS**: Ubuntu / Debian
- **필수 인바운드 포트**: **`80/TCP`** (HTTP 웹). 내장 템플릿 `sg-usecase-web`과 `infra-usecase-aws-ap-northeast-2-web`(및 `initscript-nginx`)에 사전 구성되어 있다.

---

## 실행 방법

### 방법 1: CB-MapUI 자동화 실행 (권장)

1. *(선택)* CB-MapUI의 **File Transfer** 기능으로 정적 웹 아카이브(`.zip`, `.tar.gz`, `.tgz`, `.tar.bz2`) 또는 `scripts/usecases/nginx/game/index.html`을 `/home/cb-user/`에 업로드한다.
2. **Remote Command** → **`🔧 Utility`** → **`Install Web Server`** 선택.
   - `startServer.sh --ip $$Func(GetPublicIP(target=this))` 실행.
   - `/home/cb-user/`에 업로드된 아카이브가 있으면 `/var/www/html/`에 자동 압축 해제.
   - *(단일 HTML 파일 업로드 시 **`Move files to web root (/var/www/html/)`**, 추후 아카이브 해제 시 **`Extract archive to web root`** 사용)*
3. App Readiness 바에서 `80/TCP` 개방을 확인하고 **`Web Server`** 링크(`http://<PUBLIC_IP>`)에 접속한다.

### 방법 2: CB-Tumblebug REST API 및 직접 실행 (SSH)

```bash
# CB-Tumblebug REST API (Infra 전체 노드에 동시 배포):
curl -sS -u "default:default" -X POST \
  "http://localhost:1323/tumblebug/ns/default/cmd/infra/my-web-infra" \
  -H "Content-Type: application/json" \
  -d '{"command":["curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/nginx/startServer.sh | bash -s -- --ip $$Func(GetPublicIP(target=this))"]}'

# 또는 대상 VM 직접 실행:
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/nginx/startServer.sh | bash
```

---

## 스크립트 레퍼런스

| 파일 | 설명 |
|---|---|
| [`startServer.sh`](../../../scripts/usecases/nginx/startServer.sh) | 포트 `80` Nginx 설치·기동, IPv6 충돌 해제, 호스트 IP(`--ip <IP>`, 생략 시 자동 조회) 및 위치 확인 링크가 포함된 2초 자동 새로고침 웹페이지 생성. |
| [`game/index.html`](../../../scripts/usecases/nginx/game/index.html) | 정적 사이트 파일 전송 배포 데모용 **Cloud-Barista Game Center** 단일 HTML5 페이지. |
