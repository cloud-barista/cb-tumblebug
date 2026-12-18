# Multi-Cloud Self-Hosted Video Conferencing (Jitsi Meet)

> 🌐 **Language**: **English** | [한국어](../ko/jitsi-video-conferencing.md) · [📚 All Use Cases](README.md)

**Deploy a high-definition, TLS-encrypted, self-hosted [Jitsi Meet](https://jitsi.org/) video conferencing server on any cloud region closest to your participants — complete with automated Let's Encrypt HTTPS, AV1/VP9 1080p video tuning, 100 MB UDP kernel buffers, and large-meeting OS limits.**

- **Scripts Directory**: [`scripts/usecases/jitsi/`](../../../scripts/usecases/jitsi/)
- **Key Scripts**: `startServer.sh`, `statusServer.sh`, `stopServer.sh`
- **CB-MapUI Category**: `🔧 Utility → Install Jitsi (Video Conf)`

---

## Overview

**[Jitsi Meet](https://jitsi.org/)** is an open-source WebRTC video conferencing platform composed of **Prosody** (XMPP signaling), **Jicofo** (conference focus), **Jitsi Videobridge 2 (`jvb`)** (SFU media router over UDP `10000`), and **Jitsi Meet Web** (browser client served via nginx).

`scripts/usecases/jitsi/startServer.sh` performs an unattended, production-tuned 11-step deployment:
1. Pre-flight RAM/CPU/disk checks and public IP resolution directly from the supplied DNS A record (`dig +short`).
2. Configures hostname and `/etc/hosts` so ICE candidate gathering resolves to the public IP rather than loopback.
3. Adds official Prosody and Jitsi repositories and installs `jitsi-meet` non-interactively via `debconf`.
4. Runs `certbot` + `/usr/share/jitsi-meet/scripts/install-letsencrypt-cert.sh` to issue a valid Let's Encrypt HTTPS certificate automatically.
5. **High-Definition Media Tuning (`config.js` & `jvb.conf`)**: Enables 1080p/30fps, codec preference `AV1 > VP9 > VP8 > H264`, up to 8 Mbps bitrate tiers, `enableLayerSuspension: true`, `maxFullResolutionParticipants: -1`, P2P AV1, 128 kbps stereo Opus audio, and 720p onstage/default JVB settings.
6. **Kernel & Scale Tuning**: Raises Linux UDP socket buffers (`rmem_max=100 MB`, `wmem_max=100 MB`, `netdev_max_backlog=100000`) to prevent WebRTC packet drops and configures `systemd` file/process/task limits to `65000` for >100-participant meetings.

### Why This Use Case Matters

- **Proximity-Driven Low Latency**: Using CB-Tumblebug, spin up a private meeting server in the exact cloud region closest to distributed attendees (e.g., Seoul, Frankfurt, or US West) — optionally paired with CB-Tumblebug's [Global DNS Management](../../feature_guide/global-dns-management.md) to map a Route53 DNS A record to your Infra Node in seconds.
- **Sovereign, Zero-Subscription Video Conferencing**: Ideal for confidential meetings, workshops, or ephemeral event rooms where media streams stay strictly on infrastructure you control, then terminate the VM immediately afterward to pay only pennies per hour.

---

## Architecture

```mermaid
flowchart TB
    DNS["DNS A Record<br/>(e.g., Route53 via CB-Tumblebug Global DNS)<br/>meet.example.com → Node Public IP"]
    Participants["Meeting Participants (Web Browser / Mobile)"]
    LE["Let's Encrypt ACME"]

    subgraph CloudVM["Multi-Cloud VM (Ubuntu 22.04, 4–8 GB RAM)"]
        Web["nginx + Jitsi Meet Web<br/>HTTPS :443 / HTTP :80<br/>(AV1/VP9 1080p, 128 kbps Stereo)"]
        Prosody["Prosody (XMPP Signaling)"]
        Jicofo["Jicofo (Conference Focus)"]
        JVB["Jitsi Videobridge 2 (SFU)<br/>UDP :10000 + 100 MB Kernel Buffers"]
        TURN["STUN/TURN<br/>UDP :3478 / TCP :5349"]
        Web --> Prosody --> Jicofo --> JVB
    end

    Participants -->|"DNS Lookup"| DNS
    Participants -->|"HTTPS :443 (Web/Signaling)"| Web
    Participants <-->|"WebRTC Media UDP :10000"| JVB
    Participants -.->|"NAT Fallback :3478/:5349"| TURN
    LE -.->|"HTTP-01 Challenge :80"| Web
```

---

## Prerequisites & Infrastructure Setup

- **DNS Prerequisite (Required Before Running)**: Point an `A` record (`<DNS_DOMAIN>`, e.g., `meet.example.com`) to the VM's public IP before executing the script — `startServer.sh` resolves the public IP from DNS and requests a Let's Encrypt certificate for that domain. You can automate this with CB-Tumblebug's Route53 Global DNS API.
- **VM Spec**: Ubuntu 22.04 LTS, **≥ 2 vCPU**, **≥ 4 GB RAM (8 GB recommended** so `jitsi-videobridge2` JVM is never OOM-killed), **≥ 30 GB disk**.
- **Required Inbound Security Group Ports**:

| Port | Protocol | Purpose |
|---|---|---|
| `80` | TCP | HTTP redirect & Let's Encrypt ACME challenge |
| `443` | TCP | HTTPS Jitsi Meet web UI & signaling |
| `10000` | UDP | **JVB WebRTC Media (RTP/RTCP)** — essential for audio/video |
| `3478` | UDP | STUN / TURN |
| `5349` | TCP | TURN over TLS |

---

## How to Run

### Method 1: Automated Execution via CB-MapUI (Recommended)

1. Provision an Ubuntu 22.04 VM (≥ 4 GB RAM) and point your DNS A record to its public IP (can be created via CB-MapUI / CB-Tumblebug Global DNS).
2. Open **Remote Command** → category **`🔧 Utility`** → **`Install Jitsi (Video Conf)`**.
3. Fill in the consolidated Parameters panel:
   - `DNS_DOMAIN`: e.g., `meet.example.com`
   - `EMAIL_ADDRESS`: Admin email for Let's Encrypt certificate expiry notices
4. Click **Open Required Ports** in the App Readiness bar (`80/TCP`, `443/TCP`, `5349/TCP`, `3478/UDP`, `10000/UDP`) and execute.
5. Click the emitted **`Jitsi Video`** link (`https://<DNS_DOMAIN>`) to start a meeting immediately!

### Method 2: CB-Tumblebug REST API / Direct Execution (SSH)

```bash
# Direct on target VM (or via POST /ns/{nsId}/cmd/infra/{infraId}?nodeId=<id>&async=true):
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/jitsi/startServer.sh \
  | sudo bash -s -- meet.example.com admin@example.com

# Check status or stop services:
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/jitsi/statusServer.sh | sudo bash
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/jitsi/stopServer.sh | sudo bash
```

---

## Verification & Troubleshooting

- **Let's Encrypt issuance failed (self-signed fallback active)**: Confirm port `80/TCP` is open globally and DNS A record has propagated, then re-run:
  `echo 'admin@example.com' | sudo /usr/share/jitsi-meet/scripts/install-letsencrypt-cert.sh`
- **Video freezes or participants cannot see/hear each other**: Verify `10000/UDP` is open in the cloud Security Group and check `sudo systemctl status prosody jicofo jitsi-videobridge2`.
- **Echo/noise suppression note**: Stereo Opus (`128 kbps`) gives crisp studio-grade audio for headsets; if participants use open speakers and hear echo, disable `stereo: true` in `/etc/jitsi/meet/<DNS>-config.js`.
