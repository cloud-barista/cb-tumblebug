# Multi-Cloud Low-Latency FPS Game Server (Xonotic)

> 🌐 **Language**: **English** | [한국어](../ko/xonotic-game-server.md) · [📚 All Use Cases](README.md)

**Deploy public or private [Xonotic](https://xonotic.org/) (`0.8.6`) dedicated arena FPS game servers with AI bots as `systemd` services across global cloud regions to demonstrate latency-sensitive multi-cloud gaming infrastructure.**

- **Scripts Directory**: [`scripts/usecases/xonotic/`](../../../scripts/usecases/xonotic/)
- **Key Scripts**: `startServer.sh`, `statusServer.sh`, `stopServer.sh`
- **CB-MapUI Category**: `🎮 Game → Xonotic (FPS Game)` (full Start / Status / Stop lifecycle integration)

---

## Overview

**[Xonotic](https://xonotic.org/)** is a fast-paced, open-source arena FPS game where sub-50 ms network latency directly impacts playability.

`scripts/usecases/xonotic/startServer.sh` downloads `xonotic-0.8.6.zip`, configures a dedicated server (`sv_public 1`, `maxplayers 32`, customizable server hostname, UDP/TCP port, bot count, and bot skill level), wraps `xonotic-linux64-dedicated` in a persistent `xonotic.service` systemd unit with logging under `/var/log/xonotic/`, and registers the server so any desktop Xonotic client can join immediately by `<PUBLIC_IP>:<PORT>`.

### Why This Use Case Matters

- **Intuitive Demonstration of Latency-Sensitive Multi-Cloud Placement**: Unlike batch workloads, real-time multiplayer gaming immediately reveals the impact of cloud region placement (e.g., comparing ping to Seoul vs. Tokyo vs. US West nodes deployed in a single CB-Tumblebug Infra).
- **Dynamic Per-Infra Server Naming**: CB-MapUI automatically names each dedicated server `Cloud-Barista-$$Func(GetInfraId())` and prints `<PUBLIC_IP>:26000` so players can spot their cloud nodes right in the Xonotic server browser.

---

## Architecture

```mermaid
flowchart LR
    Players["Desktop Xonotic Clients<br/>(xonotic.org/download)"]
    Players -->|"UDP/TCP :26000 (Lowest Ping Region)"| S1
    Players -.->|"UDP/TCP :26000"| S2

    subgraph MultiCloud["Multi-Cloud Game Infra (CB-Tumblebug)"]
        S1["Region A (e.g., AWS Seoul)<br/>xonotic.service (32 max players + AI bots)"]
        S2["Region B (e.g., GCP Tokyo)<br/>xonotic.service (32 max players + AI bots)"]
    end
```

---

## Prerequisites & Security Group Ports

- **OS**: Ubuntu / Debian (x86_64), ≥ 2 vCPU, ≥ 2 GB RAM, ≥ 5 GB free disk (`xonotic-0.8.6.zip` is ~1.2 GB).
- **Required Inbound Security Group Ports**:

| Port | Protocol | Purpose |
|---|---|---|
| `26000` *(or custom `$2`)* | **UDP** | Real-time gameplay traffic |
| `26000` *(or custom `$2`)* | **TCP** | Server query / info |

---

## How to Run

### Method 1: Automated Execution via CB-MapUI (Recommended)

1. Open **Remote Command** → category **`🎮 Game`** → **`Xonotic (FPS Game)`**.
2. CB-MapUI populates:
   - Download `startServer.sh`
   - `sudo ~/startServer.sh Cloud-Barista-$$Func(GetInfraId()) 26000 8 8` (8 bots, skill level 8)
   - `echo '$$Func(GetPublicIP(target=this,postfix=:26000))'`
3. Click **Open Required Ports** (`UDP 26000` and `TCP 26000`) in the App Readiness bar and execute.
4. Use CB-MapUI's App **Status** / **Stop** actions (`statusServer.sh` / `stopServer.sh`) to inspect or halt servers anytime.

### Method 2: Direct Execution on Target VM (SSH or REST API)

```bash
BASE="https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/xonotic"

# Install & start: startServer.sh [serverName] [port] [numBot] [skillBot]
wget "$BASE/startServer.sh" -O ~/startServer.sh && chmod +x ~/startServer.sh
sudo ~/startServer.sh "Cloud-Barista-Seoul" 26000 8 8

# Check status & stop:
wget "$BASE/statusServer.sh" -O ~/statusServer.sh && chmod +x ~/statusServer.sh && sudo ~/statusServer.sh
wget "$BASE/stopServer.sh"   -O ~/stopServer.sh   && chmod +x ~/stopServer.sh   && sudo ~/stopServer.sh
```

---

## Script Reference & Joining the Game

| Script | Arguments (Positional) | Description |
|---|---|---|
| [`startServer.sh`](../../../scripts/usecases/xonotic/startServer.sh) | `[serverName]` (`Xonotic-0.8.6-Cloud-Barista`), `[port]` (`26000`), `[numBot]` (`2`), `[skillBot]` (`5`) | Downloads Xonotic `0.8.6`, configures `server.cfg`, enables & starts `xonotic.service`. |
| [`statusServer.sh`](../../../scripts/usecases/xonotic/statusServer.sh) | *(none)* | Displays `xonotic.service` status and process info. |
| [`stopServer.sh`](../../../scripts/usecases/xonotic/stopServer.sh) | *(none)* | Stops and disables `xonotic.service`. |

**To play**: Install the free client from [xonotic.org/download](https://xonotic.org/download/), open **Multiplayer → Join**, and connect directly to `<PUBLIC_IP>:26000` (or search for `Cloud-Barista` in the public server list).
