# Real-Time Multi-Cloud & Kubernetes Topology Visualization (Weave Scope)

> 🌐 **Language**: **English** | [한국어](../ko/weavescope-topology-monitoring.md) · [📚 All Use Cases](README.md)

**Visualize live hosts, Docker containers, Kubernetes pods, network flows, CPU/memory metrics, and interactive container terminals across multi-cloud VMs or Kubernetes clusters using Weave Scope.**

- **Scripts Directory**: [`scripts/usecases/weavescope/`](../../../scripts/usecases/weavescope/)
- **Key Scripts**: `startServer.sh`, `statusServer.sh`, `stopServer.sh` (VM/Docker mesh mode) and `deploy-weavescope-k8s.sh` (Kubernetes CRI/containerd mode)
- **CB-MapUI Categories**: `📊 Monitoring → Install WeaveScope` (VM mode) and `☸️ Kubernetes` / `🔌 MCP` → `Install Weave Scope (NodePort 30040)` (K8s mode)

---

## Overview

**Weave Scope** automatically discovers and renders an interactive, live **topology graph** of hosts, processes, containers, Kubernetes pods, deployments, services, and real-time TCP connections between them — complete with CPU/RAM sparklines and browser-based container log/exec inspection.

This use case supports **two distinct deployment modes**:
1. **Multi-Cloud VM Host Mode (`startServer.sh` / `statusServer.sh` / `stopServer.sh`)**: Installs Docker + the `scope` CLI on every VM in a CB-Tumblebug Infra and launches a peer-to-peer Weave Scope mesh by passing all public and private IPs automatically (`$$Func(GetPublicIPs)` + `$$Func(GetPrivateIPs)`), exposing the UI on port `4040`.
2. **Self-Contained Kubernetes Mode (`deploy-weavescope-k8s.sh`)**: Because the upstream hosted manifest (`cloud.weave.works`) went offline after Weaveworks' shutdown in 2024, this script embeds complete, self-contained manifests (`weaveworks/scope:1.13.2`) wired for modern **`containerd` CRI** (`/run/containerd/containerd.sock`), deploying a `scope-app` (`NodePort 30040`), host-level `scope-agent` DaemonSet, and cluster-level `scope-cluster-agent` into namespace `weave`.

### Why This Use Case Matters

- **Instant Visual Clarity for Multi-Cloud & K8s Demos**: Makes invisible container-to-container and pod-to-pod interactions immediately tangible during workshops, scale-out demonstrations (such as `MCP` registry web burst scaling), and debugging sessions.
- **Preserved Working Manifests for Modern K8s (`containerd`)**: Bridges the gap left by deprecated upstream YAML links and Docker-shim assumptions by configuring `--probe.cri=true` directly against `containerd`.

> ⚠️ **Important Security Warning**: Weave Scope is an **archived project** (no ongoing security patches) and its UI is **unauthenticated** with interactive container `exec`/stop controls. Use it strictly for short-lived demos/labs and **always restrict Security Group port `4040` / `30040` to your IP (`/32`) only**. For production Kubernetes network observability, prefer Cilium **Hubble UI** (`enable-hubble-ui.sh`).

---

## Architecture

```mermaid
flowchart LR
    Operator["Operator Browser<br/>(CIDR Restricted /32)"]

    subgraph VMMode["Mode A: Multi-Cloud VM Mesh (startServer.sh)"]
        V1["VM 1 (AWS)<br/>scope :4040"] <-->|"Peer Mesh"| V2["VM 2 (GCP)<br/>scope :4040"]
        V2 <-->|"Peer Mesh"| V3["VM 3 (Azure)<br/>scope :4040"]
    end

    subgraph K8sMode["Mode B: Kubernetes Cluster (deploy-weavescope-k8s.sh, ns: weave)"]
        App["scope-app Deployment<br/>NodePort :30040"]
        HostAgent["scope-agent DaemonSet<br/>(CRI: containerd.sock)"]
        ClusterAgent["scope-cluster-agent<br/>(K8s API Watcher)"]
        HostAgent --> App
        ClusterAgent --> App
    end

    Operator -->|"HTTP :4040"| V1
    Operator -->|"HTTP :30040"| App
```

---

## Prerequisites & Security Group Ports

| Mode | Port | Protocol | Security Requirement |
|---|---|---|---|
| **VM Mesh Mode** | `4040` | TCP | Allow peer VMs + **your IP (`/32`) only** |
| **Kubernetes Mode** | `30040` | TCP | **Your IP (`/32`) only** (never `0.0.0.0/0`!) |

---

## How to Run

### Method 1: Automated Execution via CB-MapUI (Recommended)

- **For Multi-Cloud VMs**: Open **Remote Command** → category **`📊 Monitoring`** → **`Install WeaveScope`**.
  CB-MapUI automatically passes `$$Func(GetPublicIPs(separator=' ')) $$Func(GetPrivateIPs(separator=' '))` to `startServer.sh`, prompts you to restrict port `4040/TCP` to **My IP (`/32`)**, and displays clickable `:4040` links.
- **For Kubernetes Clusters**: Open **Remote Command** → category **`☸️ Kubernetes`** (step `19`) or **`🔌 MCP (agentgateway)`** (step `11-opt`) → **`Install Weave Scope (Live Topology Map — NodePort 30040)`** (auto-targets `role=control`). CB-MapUI warns to restrict `30040/TCP` to **My IP (`/32`)**.

### Method 2: Direct Execution (SSH or REST API)

```bash
# Mode A: Multi-Cloud VM Mesh (run on all VMs with the full list of peer IPs)
wget https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/weavescope/startServer.sh
chmod +x startServer.sh
sudo ./startServer.sh <VM1_IP> <VM2_IP> <VM3_IP>
# Stop / status:
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/weavescope/statusServer.sh | sudo bash
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/weavescope/stopServer.sh | sudo bash

# Mode B: Kubernetes Control Plane (containerd cluster)
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/weavescope/deploy-weavescope-k8s.sh | bash
# Access: http://<CONTROL_PLANE_PUBLIC_IP>:30040
# Cleanup:
kubectl delete namespace weave
```

---

## Script Reference

| Script | Mode | Description |
|---|---|---|
| [`startServer.sh`](../../../scripts/usecases/weavescope/startServer.sh) | VM Mesh | Installs Docker + `scope`, launches peer-connected Weave Scope on `:4040`. |
| [`statusServer.sh`](../../../scripts/usecases/weavescope/statusServer.sh) | VM Mesh | Checks Weave Scope running status on the VM. |
| [`stopServer.sh`](../../../scripts/usecases/weavescope/stopServer.sh) | VM Mesh | Stops the Weave Scope daemon/container on the VM. |
| [`deploy-weavescope-k8s.sh`](../../../scripts/usecases/weavescope/deploy-weavescope-k8s.sh) | Kubernetes | Deploys self-contained RBAC, `scope-app` (`NodePort 30040`), CRI `scope-agent` DaemonSet, and `scope-cluster-agent` in namespace `weave` (override `NODEPORT`, `SCOPE_VERSION`). |
