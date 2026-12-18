# Multi-Cloud Web Server & Static App Hosting (Nginx)

> 🌐 **Language**: **English** | [한국어](../ko/nginx-web-hosting.md) · [📚 All Use Cases](README.md)

**Deploy Nginx web servers across global multi-cloud regions with live host-IP geo-location landing pages (ideal for verifying Route53 geoproximity/NLB routing) and one-click static site / HTML5 game-center deployment via CB-MapUI file transfer.**

- **Scripts Directory**: [`scripts/usecases/nginx/`](../../../scripts/usecases/nginx/) (`startServer.sh` and `game/index.html`)
- **CB-MapUI Category**: `🔧 Utility → Install Web Server`, `Move files to web root`, `Extract archive to web root`
- **Built-in Templates**: `infra-usecase-aws-ap-northeast-2-web`, `sg-usecase-web`, `initscript-nginx`

---

## Overview

This lightweight, fast-running use case demonstrates **global multi-cloud web distribution** and **remote file transfer** in CB-Tumblebug:
1. **`startServer.sh`**: Installs `nginx`, disables IPv6 default-server conflicts, starts the service on TCP `80`, and customizes `/var/www/html/index.nginx-debian.html` to display the node's **Host Public IP**, auto-refresh every 2 seconds (`<meta http-equiv="refresh" content="2">`), and link to an IP geo-location lookup — making it immediately obvious *which cloud and region* served each HTTP request when testing **Global DNS Geoproximity Routing** or **Multi-Cloud Network Load Balancers (NLB)**.
2. **Static Site / Archive Deployment & Sample Game Center (`game/index.html`)**: Combined with CB-Tumblebug's SCP file-transfer API (`POST /file/infra/{infraId}`), CB-MapUI's `Install Web Server` preset automatically checks `/home/cb-user/` for uploaded `.zip`, `.tar.gz`, `.tgz`, or `.tar.bz2` archives and extracts them straight into `/var/www/html/`. The bundled [`game/index.html`](../../../scripts/usecases/nginx/game/index.html) provides a self-contained **Cloud-Barista Game Center** HTML5 demo page ready to upload and host across clouds.

### Why This Use Case Matters

- **Canonical Smoke Test for Multi-Cloud Provisioning & Global DNS**: Runs in seconds on minimal VMs (e.g., `t3.small`) to verify end-to-end provisioning, Security Groups, NLB/Route53 routing, and region failover across 10 CSPs.
- **Demonstrates Remote File Transfer + Web Hosting Workflow**: Shows how static frontends or web apps can be pushed and deployed to dozens of global edge nodes simultaneously using CB-Tumblebug's Bastion-tunneled file transfer + remote command APIs.

---

## Architecture

```mermaid
flowchart LR
    User["Global End Users"] -->|"DNS Geoproximity / NLB / Direct HTTP :80"| Routing["Route53 Global DNS or Direct IP"]

    Routing --> N1["Node 1 (AWS Seoul)<br/>Nginx :80<br/>Host IP & Geo-Location / Static Site"]
    Routing --> N2["Node 2 (GCP Europe)<br/>Nginx :80<br/>Host IP & Geo-Location / Static Site"]
    Routing --> N3["Node 3 (Azure US)<br/>Nginx :80<br/>Host IP & Geo-Location / Static Site"]

    MapUI["CB-MapUI / CB-Tumblebug"] -.->|"1. File Transfer (optional .zip/.tgz)<br/>2. Remote Cmd: startServer.sh"| N1
    MapUI -.-> N2
    MapUI -.-> N3
```

---

## Prerequisites & Security Group Ports

- **OS**: Ubuntu / Debian
- **Required Inbound Port**: **`80/TCP`** (HTTP Web). Built-in templates `sg-usecase-web` and `infra-usecase-aws-ap-northeast-2-web` configure this automatically (and `initscript-nginx` can also install Nginx at first boot via cloud-init).

---

## How to Run

### Method 1: Automated Execution via CB-MapUI (Recommended)

1. *(Optional)* Upload a static web archive (`.zip`, `.tar.gz`, `.tgz`, `.tar.bz2`) or `scripts/usecases/nginx/game/index.html` to `/home/cb-user/` via CB-MapUI's **File Transfer** panel.
2. Open **Remote Command** → category **`🔧 Utility`** → **`Install Web Server`**.
   - Runs `startServer.sh --ip $$Func(GetPublicIP(target=this))`.
   - Automatically extracts any uploaded archive in `/home/cb-user/` into `/var/www/html/`.
   - *(If you uploaded loose files like `index.html`, run **`Move files to web root (/var/www/html/)`**; to extract an archive later, run **`Extract archive to web root`**.)*
3. Ensure port `80/TCP` is open via the App Readiness bar and click the **`Web Server`** link (`http://<PUBLIC_IP>`).

### Method 2: CB-Tumblebug REST API & Direct Execution (SSH)

```bash
# Via CB-Tumblebug REST API (deploys to every node in the Infra simultaneously):
curl -sS -u "default:default" -X POST \
  "http://localhost:1323/tumblebug/ns/default/cmd/infra/my-web-infra" \
  -H "Content-Type: application/json" \
  -d '{"command":["curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/nginx/startServer.sh | bash -s -- --ip $$Func(GetPublicIP(target=this))"]}'

# Or directly on a target VM:
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/nginx/startServer.sh | bash
```

---

## Script Reference

| File | Description |
|---|---|
| [`startServer.sh`](../../../scripts/usecases/nginx/startServer.sh) | Installs and starts Nginx on port `80`, disables IPv6 default listener, renders a 2-second auto-refreshing Cloud-Barista landing page showing Host IP (`--ip <IP>`, auto-detected via `api.ipify.org` if omitted). |
| [`game/index.html`](../../../scripts/usecases/nginx/game/index.html) | Standalone **Cloud-Barista Game Center** HTML5 page for static site file-transfer hosting demos. |
