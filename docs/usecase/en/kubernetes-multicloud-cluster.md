# Multi-Cloud Kubernetes Cluster & Networking

> 🌐 **Language**: **English** | [한국어](../ko/kubernetes-multicloud-cluster.md) · [📚 All Use Cases](README.md)

**Bootstrap self-managed `kubeadm` Kubernetes clusters across cloud VMs with Flannel or Cilium CNI, Hubble UI observability, WireGuard mesh VPN for cross-cloud node connectivity, GPU worker support, and external/NAT kubeconfig generation.**

- **Scripts Directory**: [`scripts/usecases/k8s/`](../../../scripts/usecases/k8s/)
- **Key Scripts**: `k8s-control-plane-setup.sh`, `k8s-worker-setup.sh`, `setup-wireguard-mesh.sh`, `enable-hubble-ui.sh`
- **CB-MapUI Category**: `☸️ Kubernetes` (and `🌐 Network → Setup WireGuard Mesh VPN`)
- **Built-in Infra Templates**: `infra-usecase-k8s-ai`, `infra-usecase-llm-d-high`, `sg-k8s`

---

## Overview

While cloud providers offer managed Kubernetes (EKS, AKS, GKE), those control planes lock clusters inside a single CSP, restrict custom kernel/GPU configurations, and prevent workers from spanning multiple clouds or private OpenStack nodes.

This use case builds a **self-managed, CNCF-standard Kubernetes (`v1.35` default) cluster** directly on top of CB-Tumblebug VMs (`containerd` with `SystemdCgroup=true` + `kubeadm` + Flannel or Cilium CNI). It also serves as the foundational Kubernetes layer for three higher-level Cloud-Barista AI use cases: **[KServe Model Serving](kserve-model-serving.md)**, **[MCP + agentgateway](mcp-agentgateway.md)**, and **[llm-d Distributed Inference](llm-distributed-inference-llmd.md)**.

### Why This Use Case Matters

1. **Unified Foundation for Cloud-Native AI Workloads**: One cluster bootstrap workflow supports plain CPU workloads, NVIDIA GPU workers (auto-preserving `nvidia-ctk` containerd runtime), Cilium eBPF service-map visualization (`Hubble UI`), KServe, MCP, and `llm-d`.
2. **True Cross-Cloud & Nested-Cloud Portability**:
   - `setup-wireguard-mesh.sh` constructs a full-mesh encrypted WireGuard overlay (`10.200.0.0/24`, UDP `51820`) when nodes span separate CSP VPCs without native peering.
   - `k8s-control-plane-setup.sh` automatically includes both Private and Public IPs in the API server certificate SAN list and prints machine-parseable `[K8S_JOIN_COMMAND]` and `[K8S_KUBECONFIG_BASE64]` blocks.
   - CB-MapUI even includes **`3-alt. Get Kubeconfig for a designated IP`** (`K8sGetKubeconfigExternal`) to dynamically re-issue the `apiserver` cert SAN for nested clouds (e.g., OpenStack Floating IPs / DNAT port-forwarding) without rebuilding the cluster!
3. **Zero-Friction Visualization & Demo Toolkit**: Paired with CB-MapUI presets for demo web app scaling (`hello-kubernetes`), Batch Job load tests, Kubernetes Dashboard (`:30443`), Portainer CE (`:30779`), Cilium Hubble UI (`:30012`), and Weave Scope (`:30040`).

---

## Architecture

```mermaid
flowchart TB
    Operator["Operator (kubectl / Browser)"]
    Operator -->|"6443/TCP (kubeconfig-external.yaml)"| CP
    Operator -.->|"30012/TCP Hubble UI · 30443 K8s Dashboard · 30779 Portainer"| CP

    subgraph Cluster["CB-Tumblebug Self-Managed Kubernetes Cluster"]
        subgraph CP["Control Plane Node (label: role=control)"]
            API["kube-apiserver + etcd<br/>(SAN: Private + Public IP)"]
            CNI["CNI: Flannel (default) or Cilium + Hubble"]
            Opt["Optional --llm-d:<br/>Gateway API + LWS + Istio + GPU Operator"]
        end

        subgraph W1["CPU Worker Nodes (label: role=node)"]
            K1["kubelet + containerd"]
        end

        subgraph W2["GPU Worker Nodes (label: role=node, accelerator=gpu)"]
            K2["kubelet + containerd (nvidia runtime)"]
            GPU["NVIDIA / AMD GPU"]
        end
    end

    CP <-->|"Same vNet or WireGuard Mesh (wg0, UDP 51820)"| W1
    CP <-->|"Same vNet or WireGuard Mesh (wg0, UDP 51820)"| W2
```

---

## Prerequisites & Infrastructure Setup

- **OS**: Ubuntu 22.04 LTS or 24.04 LTS (swap is automatically disabled by the scripts)
- **Recommended Node Labels**:
  - Control Plane: `role=control` (≥ 4 vCPU, ≥ 8 GB RAM, ≥ 50 GB disk; ≥ 80 GB for `--llm-d`)
  - CPU Workers: `role=node`
  - GPU Workers: `role=node,accelerator=gpu` (install GPU driver before joining unless using a GPU-ready image)
- **Built-in Templates**: `infra-usecase-k8s-ai` (1 control + 1 GPU worker + 3 CPU workers), `sg-k8s`.
- **Required Inbound Security Group Ports**:

| Port | Protocol | Component | Notes |
|---|---|---|---|
| `6443` | TCP | Kubernetes API Server | Worker join & external `kubectl` |
| `51820` | UDP | WireGuard Mesh VPN *(optional)* | Required only for cross-VPC/cross-cloud mesh |
| `30012` | TCP | Cilium Hubble UI *(optional)* | Restrict CIDR to My IP (`/32`) — unauthenticated |
| `30443` / `30779` | TCP | K8s Dashboard / Portainer CE *(optional)* | Restrict CIDR to My IP (`/32`) |
| `30000-32767` | TCP | NodePort Services *(as needed)* | Open specific ports per deployed app |

---

## How to Run

### Method 1: Automated Step-by-Step Workflow via CB-MapUI (Recommended)

In CB-MapUI **Remote Command**, select category **`☸️ Kubernetes`**:

| Step | CB-MapUI Preset | Target Label | Purpose |
|---|---|---|---|
| **0** *(opt)* | `0. Setup WireGuard VPN` | *(all nodes)* | Builds cross-cloud WireGuard mesh (`--nodes "<NODES_MAPPING>"`). |
| **1** | `1. Deploy Control Plane (Standard; opt CNI=cilium)` | `role=control` | Runs `k8s-control-plane-setup.sh --cni <K8S_CNI>` (`flannel` or `cilium`). Use `1-alt` for `--llm-d`. |
| **2** | `2. Get Join Command` | `role=control` | Outputs `[K8S_JOIN_COMMAND]` (regenerates token via `kubeadm token create` if >24h). |
| **3** | `3. Get Kubeconfig (Base64)` | `role=control` | Outputs `[K8S_KUBECONFIG_BASE64]` (`~/kubeconfig-external.yaml`). Use `3-alt` to add a custom external NAT/port-forward SAN IP. |
| **4–6** *(opt)* | `Install GPU Driver` → `Reboot` → `Check GPU Driver` | `accelerator=gpu` | Prepares GPU drivers before worker join. |
| **7** | `7. Deploy Worker & Join Cluster` | `role=node` | Runs `k8s-worker-setup.sh -j "<PASTE_JOIN_COMMAND_HERE>"` across all workers in parallel. |
| **8** | `8. Check Cluster Status` | `role=control` | Runs `kubectl get nodes -o wide` and `kubectl get pods -A`. |
| **14–20** *(opt)* | Demo Web App / Scale / Load Test / Dashboard / Portainer / Weave Scope / Hubble UI | `role=control` | Interactive demos & live cluster visualization (`enable-hubble-ui.sh` requires `CNI=cilium`). |

### Method 2: CB-Tumblebug REST API

```bash
export TB_ENDPOINT="http://localhost:1323/tumblebug"
export TB_AUTH="default:default"
export NS_ID="default"
export INFRA_ID="my-k8s-infra"

# 1. Initialize Control Plane (with Cilium CNI)
curl -sS -u "$TB_AUTH" -X POST \
  "${TB_ENDPOINT}/ns/${NS_ID}/cmd/infra/${INFRA_ID}?labelSelector=role=control&async=true" \
  -H "Content-Type: application/json" \
  -d '{"command":["curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/k8s/k8s-control-plane-setup.sh | bash -s -- --cni cilium"]}'

# 2. Join all Worker Nodes in parallel (replace JOIN_CMD from control-plane output)
curl -sS -u "$TB_AUTH" -X POST \
  "${TB_ENDPOINT}/ns/${NS_ID}/cmd/infra/${INFRA_ID}?labelSelector=role=node&async=true" \
  -H "Content-Type: application/json" \
  -d '{"command":["curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/k8s/k8s-worker-setup.sh | bash -s -- -j \"kubeadm join <CP_IP>:6443 --token <TOKEN> --discovery-token-ca-cert-hash sha256:<HASH>\""]}'
```

### Method 3: Direct Execution on Target VMs (SSH)

```bash
# On Control Plane:
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/k8s/k8s-control-plane-setup.sh | bash -s -- --cni cilium

# On each Worker Node:
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/k8s/k8s-worker-setup.sh | bash -s -- \
  -j "kubeadm join <CP_IP>:6443 --token <TOKEN> --discovery-token-ca-cert-hash sha256:<HASH>"

# Optional: Enable Cilium Hubble UI (on Control Plane, requires --cni cilium)
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/k8s/enable-hubble-ui.sh | bash

# Optional: Cross-Cloud WireGuard Mesh (run twice on each node: first to generate keys, second after populating /etc/wireguard/peer_keys)
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/k8s/setup-wireguard-mesh.sh -o ~/setup-wireguard-mesh.sh
chmod +x ~/setup-wireguard-mesh.sh
sudo ~/setup-wireguard-mesh.sh --nodes "54.1.1.1:10.200.0.1,35.2.2.2:10.200.0.2"
```

---

## Script Reference

| Script | Role | Key Options |
|---|---|---|
| [`k8s-control-plane-setup.sh`](../../../scripts/usecases/k8s/k8s-control-plane-setup.sh) | Installs `containerd`, `kubeadm`/`kubelet`/`kubectl`, initializes cluster, installs CNI (`flannel` or `cilium`), generates `~/kubeconfig-external.yaml` and `~/k8s-worker-join-command.txt`. | `-i/--ip`, `-e/--external-ip`, `-p/--pod-cidr` (`10.244.0.0/16`), `-v/--version` (`1.35`), `--cni flannel\|cilium`, `--llm-d` |
| [`k8s-worker-setup.sh`](../../../scripts/usecases/k8s/k8s-worker-setup.sh) | Prepares OS + `containerd` (preserving `nvidia-ctk` runtime when GPU detected), installs K8s binaries, and executes `kubeadm join`. | `-j/--join-command`, `-c/--control-plane`, `-t/--token`, `--hash`, `-v/--version`, `-i/--ip` |
| [`setup-wireguard-mesh.sh`](../../../scripts/usecases/k8s/setup-wireguard-mesh.sh) | Configures full-mesh WireGuard (`wg0`, `10.200.0.0/24`) with key exchange via `/etc/wireguard/peer_keys` and IP forwarding rules. | `-n/--nodes "pub1:wg1,pub2:wg2"`, `-p/--port` (`51820`), `-i/--interface` (`wg0`) |
| [`enable-hubble-ui.sh`](../../../scripts/usecases/k8s/enable-hubble-ui.sh) | Installs `cilium` CLI if needed, runs `cilium hubble enable --ui`, and exposes `hubble-ui` on NodePort `30012`. | Env var `NODEPORT` (default `30012`) |

---

## Verification & Troubleshooting

```bash
# Decode kubeconfig on your local workstation
echo "<BASE64_FROM_STEP_3>" | base64 -d > ~/.kube/cb-k8s.yaml
kubectl --kubeconfig ~/.kube/cb-k8s.yaml get nodes -o wide

# Verify WireGuard mesh peers (if used)
sudo wg show
```

- **Join token expired after 24 hours**: Run `sudo kubeadm token create --print-join-command` (or CB-MapUI step `2. Get Join Command`) to mint a fresh token.
- **Hubble UI fails with "not running Cilium"**: `enable-hubble-ui.sh` requires deploying the control plane with `--cni cilium` (`K8S_CNI=cilium` in CB-MapUI).
- **Security Warning**: Hubble UI (`:30012`) has no built-in authentication — restrict inbound access in the Security Group to your IP (`/32`).
