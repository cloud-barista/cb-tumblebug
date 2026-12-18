# Multi-Cloud Centralized Logging with Elastic Stack (ELK + Filebeat)

> 🌐 **Language**: **English** | [한국어](../ko/elastic-stack-logging.md) · [📚 All Use Cases](README.md)

**Deploy a centralized Elastic Stack `8.3.0` (Elasticsearch, Logstash, Kibana) log analytics server and distribute Filebeat log shippers across multi-cloud workload nodes using CB-Tumblebug.**

- **Scripts Directory**: [`scripts/usecases/elastic-stack/`](../../../scripts/usecases/elastic-stack/)
- **Key Scripts**: `startELK.sh`, `statusELK.sh`, `stopELK.sh`, `removeELK.sh`, `startFilebeat.sh`, `statusFilebeat.sh`, `stopFilebeat.sh`, `removeFilebeat.sh`
- **CB-MapUI Integration**: App lifecycle (`ELK` start/stop/status) + Security Group readiness (`5601`, `9200`, `≥ 50 GB` disk)

---

## Overview

When workloads run across multiple clouds (AWS, Azure, GCP, Alibaba, OpenStack), troubleshooting incidents by SSH-ing into individual VMs across different providers quickly breaks down.

This use case provides full-lifecycle scripts (`start` / `status` / `stop` / `remove`) for both Ubuntu/Debian (`.deb`) and RHEL/CentOS/Rocky/Fedora (`.rpm`) to build a classic **Filebeat → Logstash → Elasticsearch → Kibana** centralized log pipeline across a multi-cloud Infra:
- **ELK Server Node**: Installs OpenJDK 11 + Elasticsearch, Logstash, and Kibana `8.3.0`, configures a Beats input pipeline on TCP `5044` indexing into `filebeat-8.3.0-YYYY.MM.dd`, binds Kibana to `0.0.0.0:5601`, enables all three `systemd` services, and emits CB-MapUI clickable links (`Kibana` & `Elasticsearch`).
- **Workload Nodes (Filebeat)**: Installs Filebeat `8.3.0`, configures log harvesting from `/var/log/tumblebug/*.log` (easily customizable in `/etc/filebeat/filebeat.yml`), and forwards structured log streams to `<LOGSTASH_IP>:5044`.

### Why This Use Case Matters

- **Unified Cross-Cloud Log Aggregation**: Consolidates application and infrastructure logs from heterogeneous CSPs and Linux distributions (`.deb` and `.rpm`) into one searchable Kibana timeline.
- **Complete Lifecycle Management**: Unlike one-shot install snippets, provides symmetric `start`, `status`, `stop`, and `remove` scripts for both the ELK server and Filebeat agents.

> 💡 **Note**: For modern OpenTelemetry-native metrics and logs (`OTLP` + Prometheus + Loki + Grafana) integrated directly into CB-Tumblebug, see also [Observability (OpenTelemetry)](../../feature_guide/observability-otel.md).

---

## Architecture

```mermaid
flowchart LR
    subgraph MultiCloudNodes["Multi-Cloud Workload Nodes (AWS / Azure / GCP / OpenStack)"]
        FB1["Node 1: Filebeat 8.3.0<br/>(/var/log/tumblebug/*.log)"]
        FB2["Node 2: Filebeat 8.3.0<br/>(/var/log/tumblebug/*.log)"]
        FB3["Node N: Filebeat 8.3.0"]
    end

    subgraph ELKNode["Central ELK Server Node"]
        LS["Logstash 8.3.0<br/>TCP :5044 (Beats Input)"]
        ES["Elasticsearch 8.3.0<br/>HTTP :9200 (Index Storage)"]
        KB["Kibana 8.3.0<br/>HTTP :5601 (Web UI)"]
        LS --> ES --> KB
    end

    FB1 -->|"Beats TCP :5044"| LS
    FB2 -->|"Beats TCP :5044"| LS
    FB3 -->|"Beats TCP :5044"| LS
    Operator["Operator Browser"] -->|"HTTP :5601"| KB
```

---

## Prerequisites & Infrastructure Setup

- **OS**: Ubuntu/Debian (`.deb`) or CentOS/Rocky/RHEL/Fedora (`.rpm`)
- **ELK Server Sizing**: ≥ 4 vCPU, **≥ 8 GB RAM** recommended (Elasticsearch + Logstash + Kibana all run Java/Node processes), **≥ 50 GB** disk.
- **Required Inbound Security Group Ports (on ELK Server)**:

| Port | Protocol | Service | Security Note |
|---|---|---|---|
| `5601` | TCP | **Kibana Web UI** | **Restrict CIDR to your IP (`/32`)** — X-Pack security is disabled in demo scripts |
| `9200` | TCP | **Elasticsearch HTTP API** | **Restrict CIDR to your IP (`/32`)** or keep internal |
| `5044` | TCP | **Logstash Beats Input** | Allow from Filebeat workload nodes |

---

## How to Run

### Method 1: Via CB-MapUI / CB-Tumblebug REST API

CB-MapUI includes `ELK` Security Group/disk readiness (`5601`, `9200`, `50 GB`) and lifecycle support. Using CB-Tumblebug's Remote Command API with `$$Func(GetPublicIP(...))` connects Filebeat agents to the ELK node automatically:

```bash
export TB_ENDPOINT="http://localhost:1323/tumblebug"
export TB_AUTH="default:default"
export NS_ID="default"
export INFRA_ID="mc-logging"

# 1. Deploy ELK Stack on the designated logging node (e.g., nodeId=elk-1)
curl -sS -u "$TB_AUTH" -X POST \
  "${TB_ENDPOINT}/ns/${NS_ID}/cmd/infra/${INFRA_ID}?nodeId=elk-1&async=true" \
  -H "Content-Type: application/json" \
  -d '{"command":["curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/elastic-stack/startELK.sh -o ~/startELK.sh && chmod +x ~/startELK.sh && sudo ~/startELK.sh"]}'

# 2. Deploy Filebeat on all workload nodes pointing to elk-1's Public IP
curl -sS -u "$TB_AUTH" -X POST \
  "${TB_ENDPOINT}/ns/${NS_ID}/cmd/infra/${INFRA_ID}?labelSelector=role=app" \
  -H "Content-Type: application/json" \
  -d '{"command":["curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/elastic-stack/startFilebeat.sh -o ~/startFilebeat.sh && chmod +x ~/startFilebeat.sh && sudo ~/startFilebeat.sh $$Func(GetPublicIP(target=mc-logging.elk-1))"]}'
```

### Method 2: Direct Execution on Target VMs (SSH)

```bash
BASE="https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/elastic-stack"

# On ELK Server VM:
curl -fsSL "$BASE/startELK.sh" -o startELK.sh && chmod +x startELK.sh
sudo ./startELK.sh

# Lifecycle management on ELK Server:
sudo ./statusELK.sh
sudo ./stopELK.sh
sudo ./removeELK.sh

# On each Workload VM (pass ELK/Logstash IP):
curl -fsSL "$BASE/startFilebeat.sh" -o startFilebeat.sh && chmod +x startFilebeat.sh
sudo ./startFilebeat.sh "<ELK_SERVER_IP>"

# Lifecycle management on Filebeat VM:
sudo ./statusFilebeat.sh
sudo ./stopFilebeat.sh
sudo ./removeFilebeat.sh
```

---

## Script Reference

| Component | Start | Status | Stop | Remove |
|---|---|---|---|---|
| **ELK Stack (`8.3.0`)** | [`startELK.sh`](../../../scripts/usecases/elastic-stack/startELK.sh) | [`statusELK.sh`](../../../scripts/usecases/elastic-stack/statusELK.sh) | [`stopELK.sh`](../../../scripts/usecases/elastic-stack/stopELK.sh) | [`removeELK.sh`](../../../scripts/usecases/elastic-stack/removeELK.sh) |
| **Filebeat (`8.3.0`)** | [`startFilebeat.sh`](../../../scripts/usecases/elastic-stack/startFilebeat.sh) | [`statusFilebeat.sh`](../../../scripts/usecases/elastic-stack/statusFilebeat.sh) | [`stopFilebeat.sh`](../../../scripts/usecases/elastic-stack/stopFilebeat.sh) | [`removeFilebeat.sh`](../../../scripts/usecases/elastic-stack/removeFilebeat.sh) |

---

## Verification & Security Notes

```bash
# Verify Elasticsearch & Kibana on ELK node
curl -s http://localhost:9200/_cluster/health?pretty
sudo systemctl status elasticsearch logstash kibana --no-pager

# Test Filebeat log ingestion on a workload node
sudo mkdir -p /var/log/tumblebug
echo "$(date -Iseconds) INFO hello from $(hostname)" | sudo tee -a /var/log/tumblebug/demo.log
```

- **Security Notice**: `startELK.sh` disables `xpack.security.enabled` and TLS for demo simplicity. Never expose ports `5601` or `9200` to `0.0.0.0/0` — restrict Security Group CIDRs to your IP (`/32`) or re-enable Elastic Security + TLS for production use.
- **Customizing Log Paths**: Edit `/etc/filebeat/filebeat.yml` (default path `/var/log/tumblebug/*.log`) and run `sudo systemctl restart filebeat`.
