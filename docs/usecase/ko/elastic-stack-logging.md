# Elastic Stack (ELK + Filebeat) 중앙 집중식 로그 파이프라인

> 🌐 **Language**: **한국어** | [English](../en/elastic-stack-logging.md) · [📚 전체 유스케이스 목록](README.md)

**멀티클라우드 환경에 Elastic Stack `8.3.0`(Elasticsearch, Logstash, Kibana) 중앙 로그 분석 서버를 구축하고, 분산 워크로드 노드에 Filebeat 수집기를 배포·관리하는 유스케이스.**

- **스크립트 디렉토리**: [`scripts/usecases/elastic-stack/`](../../../scripts/usecases/elastic-stack/)
- **핵심 스크립트**: `startELK.sh`, `statusELK.sh`, `stopELK.sh`, `removeELK.sh`, `startFilebeat.sh`, `statusFilebeat.sh`, `stopFilebeat.sh`, `removeFilebeat.sh`
- **CB-MapUI 연계**: `ELK` 앱 생명주기 및 보안 그룹/디스크 사전 점검 (`5601`, `9200`, `≥ 50 GB`)

---

## 개요

여러 클라우드(AWS, Azure, GCP, Alibaba, OpenStack)에 분산된 VM에 문제가 생겼을 때 각 노드에 개별 SSH 접속해 로그를 확인하는 방식은 운영 규모가 커질수록 한계에 부딪힌다.

이 유스케이스는 Ubuntu/Debian(`.deb`)과 CentOS/Rocky/RHEL/Fedora(`.rpm`) 양쪽을 모두 지원하는 완전한 생명주기 스크립트(`start` / `status` / `stop` / `remove`)로 **Filebeat → Logstash → Elasticsearch → Kibana** 중앙 로그 파이프라인을 자동 구축한다:
- **ELK 중앙 서버**: OpenJDK 11과 Elasticsearch·Logstash·Kibana `8.3.0`을 설치하고, TCP `5044` Beats 입력 파이프라인(`filebeat-8.3.0-YYYY.MM.dd` 인덱스)과 외부 접속용 Kibana(`0.0.0.0:5601`)를 `systemd` 서비스로 활성화한다.
- **워크로드 노드 (Filebeat)**: Filebeat `8.3.0`을 설치해 `/var/log/tumblebug/*.log`(설정 파일에서 확장 가능)의 로그를 `<LOGSTASH_IP>:5044`로 실시간 전송한다.

### 이 유스케이스의 의미와 가치

- **이기종 멀티클라우드 통합 로그 수집**: 서로 다른 CSP와 리눅스 배포판(`.deb`/`.rpm`)의 로그를 하나의 Kibana 타임라인으로 통합 검색·시각화한다.
- **설치부터 완전 제거까지의 대칭적 생명주기 관리**: ELK 서버와 Filebeat 에이전트 모두 `start`, `status`, `stop`, `remove` 스크립트를 갖춰 반복 실험과 정리가 용이하다.

> 💡 **참고**: CB-Tumblebug에 내장된 최신 OpenTelemetry 기반 메트릭·로그 파이프라인(Prometheus + Loki + Grafana)은 [관측성 (OpenTelemetry) 가이드](../../feature_guide/ko/observability-otel.md)를 함께 참조하라.

---

## 아키텍처

```mermaid
flowchart LR
    subgraph MultiCloudNodes["멀티클라우드 워크로드 노드 (AWS / Azure / GCP / OpenStack)"]
        FB1["노드 1: Filebeat 8.3.0<br/>(/var/log/tumblebug/*.log)"]
        FB2["노드 2: Filebeat 8.3.0<br/>(/var/log/tumblebug/*.log)"]
        FB3["노드 N: Filebeat 8.3.0"]
    end

    subgraph ELKNode["중앙 ELK 서버 노드"]
        LS["Logstash 8.3.0<br/>TCP :5044 (Beats 입력)"]
        ES["Elasticsearch 8.3.0<br/>HTTP :9200 (인덱스 저장)"]
        KB["Kibana 8.3.0<br/>HTTP :5601 (웹 UI)"]
        LS --> ES --> KB
    end

    FB1 -->|"Beats TCP :5044"| LS
    FB2 -->|"Beats TCP :5044"| LS
    FB3 -->|"Beats TCP :5044"| LS
    Operator["운영자 브라우저"] -->|"HTTP :5601"| KB
```

---

## 사전 요구사항 및 인프라 구성

- **OS**: Ubuntu/Debian (`.deb`) 또는 CentOS/Rocky/RHEL/Fedora (`.rpm`)
- **ELK 서버 권장 사양**: 4 vCPU+, **8 GB RAM 이상**(JVM 기반 프로세스 동시 실행), 디스크 **50 GB 이상**.
- **필요한 인바운드 보안 그룹 포트 (ELK 서버 기준)**:

| 포트 | 프로토콜 | 서비스 | 보안 주의 |
|---|---|---|---|
| `5601` | TCP | **Kibana 웹 UI** | X-Pack 보안이 비활성화된 데모 구성 — **내 IP(`/32`)로 CIDR 제한 필수** |
| `9200` | TCP | **Elasticsearch HTTP API** | **내 IP(`/32`)로 제한** 또는 내부 전용 유지 |
| `5044` | TCP | **Logstash Beats 입력** | Filebeat 워크로드 노드 IP 대역 허용 |

---

## 실행 방법

### 방법 1: CB-Tumblebug REST API / CB-MapUI 원격 명령

`$$Func(GetPublicIP(...))`를 사용하면 워크로드 노드의 Filebeat에 ELK 서버의 공인 IP를 자동으로 주입할 수 있다:

```bash
export TB_ENDPOINT="http://localhost:1323/tumblebug"
export TB_AUTH="default:default"
export NS_ID="default"
export INFRA_ID="mc-logging"

# 1. 지정 로그 노드(elk-1)에 ELK 스택 배포
curl -sS -u "$TB_AUTH" -X POST \
  "${TB_ENDPOINT}/ns/${NS_ID}/cmd/infra/${INFRA_ID}?nodeId=elk-1&async=true" \
  -H "Content-Type: application/json" \
  -d '{"command":["curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/elastic-stack/startELK.sh -o ~/startELK.sh && chmod +x ~/startELK.sh && sudo ~/startELK.sh"]}'

# 2. 워크로드 노드 전체에 Filebeat 병렬 배포 (elk-1 공인 IP 자동 해석)
curl -sS -u "$TB_AUTH" -X POST \
  "${TB_ENDPOINT}/ns/${NS_ID}/cmd/infra/${INFRA_ID}?labelSelector=role=app" \
  -H "Content-Type: application/json" \
  -d '{"command":["curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/elastic-stack/startFilebeat.sh -o ~/startFilebeat.sh && chmod +x ~/startFilebeat.sh && sudo ~/startFilebeat.sh $$Func(GetPublicIP(target=mc-logging.elk-1))"]}'
```

### 방법 2: 대상 VM 직접 실행 (SSH)

```bash
BASE="https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/elastic-stack"

# ELK 서버 VM에서 실행:
curl -fsSL "$BASE/startELK.sh" -o startELK.sh && chmod +x startELK.sh
sudo ./startELK.sh

# ELK 서버 상태 조회 / 중지 / 삭제:
sudo ./statusELK.sh
sudo ./stopELK.sh
sudo ./removeELK.sh

# 각 워크로드 VM에서 실행 (ELK/Logstash IP 전달):
curl -fsSL "$BASE/startFilebeat.sh" -o startFilebeat.sh && chmod +x startFilebeat.sh
sudo ./startFilebeat.sh "<ELK_SERVER_IP>"

# Filebeat 상태 조회 / 중지 / 삭제:
sudo ./statusFilebeat.sh
sudo ./stopFilebeat.sh
sudo ./removeFilebeat.sh
```

---

## 스크립트 레퍼런스

| 구성 요소 | 시작 | 상태 조회 | 중지 | 완전 삭제 |
|---|---|---|---|---|
| **ELK Stack (`8.3.0`)** | [`startELK.sh`](../../../scripts/usecases/elastic-stack/startELK.sh) | [`statusELK.sh`](../../../scripts/usecases/elastic-stack/statusELK.sh) | [`stopELK.sh`](../../../scripts/usecases/elastic-stack/stopELK.sh) | [`removeELK.sh`](../../../scripts/usecases/elastic-stack/removeELK.sh) |
| **Filebeat (`8.3.0`)** | [`startFilebeat.sh`](../../../scripts/usecases/elastic-stack/startFilebeat.sh) | [`statusFilebeat.sh`](../../../scripts/usecases/elastic-stack/statusFilebeat.sh) | [`stopFilebeat.sh`](../../../scripts/usecases/elastic-stack/stopFilebeat.sh) | [`removeFilebeat.sh`](../../../scripts/usecases/elastic-stack/removeFilebeat.sh) |

---

## 검증 및 보안 주의사항

```bash
# ELK 노드에서 Elasticsearch 클러스터 상태 확인
curl -s http://localhost:9200/_cluster/health?pretty
sudo systemctl status elasticsearch logstash kibana --no-pager

# 워크로드 노드에서 테스트 로그 생성
sudo mkdir -p /var/log/tumblebug
echo "$(date -Iseconds) INFO hello from $(hostname)" | sudo tee -a /var/log/tumblebug/demo.log
```

- **보안 주의**: 데모 편의를 위해 `startELK.sh`는 `xpack.security.enabled`와 TLS를 비활성화한다. 포트 `5601`, `9200`을 절대 `0.0.0.0/0`으로 개방하지 말고 내 IP(`/32`)로 제한하거나 운영 시 Elastic 보안 기능을 활성화해야 한다.
- **수집 대상 로그 경로 변경**: `/etc/filebeat/filebeat.yml`의 기본 경로(`/var/log/tumblebug/*.log`)를 수정한 뒤 `sudo systemctl restart filebeat`를 실행한다.
