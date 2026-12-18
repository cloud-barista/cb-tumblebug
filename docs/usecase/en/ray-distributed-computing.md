# Multi-Cloud Ray Distributed Computing Cluster

> 🌐 **Language**: **English** | [한국어](../ko/ray-distributed-computing.md) · [📚 All Use Cases](README.md)

**Deploy a multi-cloud [Ray](https://docs.ray.io/) distributed Python/ML computing cluster (Ray Head with embedded Dashboard + Prometheus/Grafana metrics and Ray Workers across heterogeneous cloud nodes) orchestrated by CB-Tumblebug.**

- **Scripts Directory**: [`scripts/usecases/ray/`](../../../scripts/usecases/ray/)
- **Key Scripts**: `ray-head-setup.sh`, `ray-worker-setup.sh`
- **CB-MapUI Category**: `🔬 ML (Ray)`

---

## Overview

**[Ray](https://docs.ray.io/)** is an open-source unified framework for scaling Python and AI/ML workloads — spanning distributed training (`Ray Train`), hyperparameter tuning (`Ray Tune`), reinforcement learning (`Ray RLlib`), data preprocessing (`Ray Data`), and model serving (`Ray Serve`).

This use case bootstraps a **multi-node Ray cluster across cloud VMs** in two automated steps:
1. **Ray Head Node (`ray-head-setup.sh`)**: Installs `ray[all]` (or selected extras), binds the GCS (`:6379`) and Dashboard (`:8265`), optionally launches Ray's built-in Prometheus (`:9090`) and Grafana Enterprise (`:3000`, wired to `RAY_GRAFANA_IFRAME_HOST` so charts render directly inside the Ray Dashboard), and emits clickable CB-MapUI endpoints.
2. **Ray Worker Nodes (`ray-worker-setup.sh`)**: Installs Ray and joins the Head node over public or private IP (`--address=<HEAD_IP>:6379 --node-ip-address=<SELF_IP>`), pooling CPU/GPU resources from multiple cloud providers into a single Python cluster.

### Why This Use Case Matters

- **Elastic Multi-Cloud Compute Pooling**: Harvest spare or low-cost compute across clouds for burst batch processing, hyperparameter sweeps, or distributed RL/inference without tying your code to a proprietary cloud ML service.
- **Label-Targeted Automation**: By tagging nodes with `role=head` and `role=worker`, CB-MapUI and CB-Tumblebug automatically resolve the Head node's public IP via `$$Func(GetPublicIP(...))` and connect every worker in parallel.
- **Built-in Observability**: Out-of-the-box Prometheus + Grafana integration embedded in the Ray Dashboard makes cluster utilization, task scheduling, and memory pressure immediately visible.

---

## Architecture

```mermaid
flowchart LR
    User["ML Engineer (Browser / Ray Client)"]
    User -->|"Dashboard :8265 · Client :10001"| Head
    User -.->|"Grafana :3000 · Prometheus :9090"| Head

    subgraph Head["Ray Head Node (label: role=head)"]
        GCS["Ray GCS :6379<br/>+ Dashboard :8265"]
        Prom["Prometheus :9090"]
        Graf["Grafana :3000<br/>(RAY_GRAFANA_IFRAME_HOST)"]
        GCS --> Prom --> Graf
    end

    subgraph Workers["Multi-Cloud Ray Workers (label: role=worker)"]
        W1["Worker 1 (e.g., AWS)<br/>ray start --address=HEAD:6379"]
        W2["Worker 2 (e.g., GCP)<br/>ray start --address=HEAD:6379"]
        W3["Worker N (e.g., Azure)<br/>ray start --address=HEAD:6379"]
    end

    W1 -->|"GCS :6379 + Worker Ports"| GCS
    W2 -->|"GCS :6379 + Worker Ports"| GCS
    W3 -->|"GCS :6379 + Worker Ports"| GCS
```

---

## Prerequisites & Infrastructure Setup

- **OS**: Ubuntu 22.04 LTS or 24.04 LTS (matching Python versions across Head and Worker nodes are strongly recommended by Ray!)
- **Node Labels**: Label the head node `role=head` and worker nodes `role=worker`.
- **Required Inbound Security Group Ports**:

| Port | Protocol | Service | Notes |
|---|---|---|---|
| `6379` | TCP | **Ray GCS** | Required on Head node for worker registration |
| `8265` | TCP | **Ray Dashboard** | Unauthenticated — **restrict CIDR to trusted IPs** |
| `10001` | TCP | **Ray Client** | For external `ray.init("ray://<HEAD_IP>:10001")` |
| `3000` / `9090` | TCP | **Grafana / Prometheus** *(when `-m yes`)* | Restrict CIDR to your IP (`/32`) |
| `10002-19999` *(internal)* | TCP | Ray worker object manager / node manager | Allow between cluster nodes (or use cross-cloud NAT / WireGuard) |

---

## How to Run

### Method 1: Automated Workflow via CB-MapUI (Recommended)

In CB-MapUI **Remote Command**, select category **`🔬 ML (Ray)`**:

1. **`1. Deploy Ray Head`** *(auto-targets `role=head`)*:
   Downloads and runs `ray-head-setup.sh -i $$Func(GetPublicIP(target=this))`. CB-MapUI checks ports `8265`, `6379`, and `10001` in your Security Group and renders clickable links for **Ray Dashboard**, **Prometheus**, and **Grafana**.
2. **`2. Deploy Ray Worker`** *(auto-targets `role=worker`)*:
   Downloads and runs `ray-worker-setup.sh -i $$Func(GetPublicIP(target=this)) -h $$Func(GetPublicIP(target=<INFRA>.<HEAD_NODE>))`. *(Adjust the `target=` value in Command 3 to match your actual Infra and Head Node ID, e.g., `my-ray.g1-1`, or paste the Head IP directly.)*

### Method 2: CB-Tumblebug REST API

```bash
export TB_ENDPOINT="http://localhost:1323/tumblebug"
export TB_AUTH="default:default"
export NS_ID="default"
export INFRA_ID="mc-ray"

# 1. Deploy Ray Head
curl -sS -u "$TB_AUTH" -X POST \
  "${TB_ENDPOINT}/ns/${NS_ID}/cmd/infra/${INFRA_ID}?labelSelector=role=head&async=true" \
  -H "Content-Type: application/json" \
  -d '{"command":["curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/ray/ray-head-setup.sh -o ~/ray-head-setup.sh && chmod +x ~/ray-head-setup.sh && ~/ray-head-setup.sh -i $$Func(GetPublicIP(target=this))"]}'

# 2. Deploy Ray Workers (replace HEAD_NODE_ID with actual Head node ID)
curl -sS -u "$TB_AUTH" -X POST \
  "${TB_ENDPOINT}/ns/${NS_ID}/cmd/infra/${INFRA_ID}?labelSelector=role=worker&async=true" \
  -H "Content-Type: application/json" \
  -d '{"command":["curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/ray/ray-worker-setup.sh -o ~/ray-worker-setup.sh && chmod +x ~/ray-worker-setup.sh && ~/ray-worker-setup.sh -i $$Func(GetPublicIP(target=this)) -h $$Func(GetPublicIP(target=mc-ray.g1-1))"]}'
```

### Method 3: Direct Execution on VMs (SSH)

```bash
# On Head VM:
wget https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/ray/ray-head-setup.sh
chmod +x ray-head-setup.sh
./ray-head-setup.sh -c all -m yes

# On each Worker VM:
wget https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/ray/ray-worker-setup.sh
chmod +x ray-worker-setup.sh
./ray-worker-setup.sh -h <HEAD_IP>:6379
```

---

## Script Reference

| Script | Options | Default | Description |
|---|---|---|---|
| [`ray-head-setup.sh`](../../../scripts/usecases/ray/ray-head-setup.sh) | `-c/--component` (`core\|air\|tune\|rllib\|serve\|all`), `-i/--ip`, `-m/--metrics` (`yes\|no`) | `all`, auto-IP, `yes` | Installs Ray, starts Head (`:6379`, Dashboard `:8265`), and optionally launches Prometheus (`:9090`) + Grafana (`:3000`). |
| [`ray-worker-setup.sh`](../../../scripts/usecases/ray/ray-worker-setup.sh) | `-h/--head IP[:6379]` *(required)*, `-c/--component`, `-i/--ip` | `all`, auto-IP | Installs Ray and joins the Head GCS address. |

---

## Verification & Troubleshooting

```bash
# On Head or Worker node:
ray status

# Quick distributed Python smoke test on Head node:
python3 -c "import ray; ray.init(address='auto'); print(ray.cluster_resources())"
```

- **Python / Ray version mismatch**: Ray requires the exact same minor Python version (e.g., `3.10` or `3.12`) and Ray version across Head and Worker nodes — use matching Ubuntu releases across your multi-cloud Infra.
- **Security Warning**: Ray Dashboard (`:8265`) and GCS (`:6379`) have **no built-in authentication**; restrict Security Group CIDRs to cluster nodes and your own IP (`/32`).
