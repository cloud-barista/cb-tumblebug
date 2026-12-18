# Multi-Cloud Ceph Distributed Storage Cluster

> 🌐 **Language**: **English** | [한국어](../ko/ceph-distributed-storage.md) · [📚 All Use Cases](README.md)

**Bootstrap a self-managed Ceph (Reef `18.2.0`) distributed storage cluster via `cephadm` across cloud VMs, expand member nodes over SSH, and demonstrate live RADOS object read/write operations with a Flask web application.**

- **Scripts Directory**: [`scripts/usecases/ceph/`](../../../scripts/usecases/ceph/)
- **Key Files**: `1.setupCephMaster.sh`, `2.setupCephMemberWithPubKey.sh`, `3.setupDemoAppDepenancies.sh`, `app.py`

---

## Overview

**[Ceph](https://ceph.io/)** is an open-source, unified software-defined storage platform delivering object (RADOS/RGW), block (RBD), and file (CephFS) storage with no single point of failure.

This use case provisions a containerized **Ceph Reef (`18.2.0`)** cluster using `cephadm` on CB-Tumblebug VMs:
1. **Master (Bootstrap) Node (`1.setupCephMaster.sh`)**: Installs Docker, fetches `cephadm` (Reef), bootstraps the initial MON/MGR/Dashboard (`--ssh-user cb-user`), installs `ceph-common`, and exposes the Ceph Dashboard over HTTPS on port `8443`.
2. **Member Nodes (`2.setupCephMemberWithPubKey.sh`)**: Installs Docker and installs the Ceph cluster SSH public key into `~/.ssh/authorized_keys` so the master's `ceph orch host add` command can adopt each member VM and its attached data disks (OSDs) automatically.
3. **Interactive RADOS Demo App (`3.setupDemoAppDepenancies.sh` + `app.py`)**: A Flask + `python-rados` + `Faker` web application that connects directly to `/etc/ceph/ceph.conf`, creates pool `mypool`, and provides browser controls to stream synthetic object writes, inspect stored objects in real time, and delete data — visually verifying distributed storage resilience.

### Why This Use Case Matters

- **Cloud-Independent Software-Defined Storage**: Avoids proprietary CSP storage lock-in (EBS, Managed Disks, Persistent Disks) by unifying attached cloud DataDisks across VMs into one replicated Ceph pool.
- **Hands-On DataDisk & Multi-Node Validation**: Ideal for testing CB-Tumblebug's multi-cloud VM + DataDisk attachment lifecycle alongside a real stateful workload (`RADOS` pool read/write verification).

---

## Architecture

```mermaid
flowchart TB
    Admin["Operator / Browser"]
    Admin -->|"HTTPS :8443 (Ceph Dashboard)"| Master
    Admin -->|"HTTP :5000 (Flask RADOS Demo)"| DemoApp

    subgraph Cluster["CB-Tumblebug Ceph Reef Cluster (cephadm + Docker)"]
        subgraph Master["Ceph Master Node"]
            MON["MON / MGR / Dashboard :8443"]
            DemoApp["app.py (Flask + python-rados)<br/>Pool: mypool"]
        end

        subgraph Members["Ceph Member Nodes (Storage / OSD Hosts)"]
            M1["Member 1<br/>(Docker + Ceph SSH Key + OSD Disk)"]
            M2["Member 2<br/>(Docker + Ceph SSH Key + OSD Disk)"]
        end

        MON <-->|"cephadm SSH (cb-user) + Ceph Cluster Ports"| M1
        MON <-->|"cephadm SSH (cb-user) + Ceph Cluster Ports"| M2
    end
```

---

## Prerequisites & Infrastructure Setup

- **OS**: **Ubuntu 22.04 LTS** (strictly validated by all three setup scripts).
- **Storage**: Attach at least one unused raw DataDisk (e.g., via CB-Tumblebug DataDisk API) per storage node to provision Ceph OSDs after joining hosts.
- **Required Inbound Security Group Ports**:

| Port | Protocol | Service |
|---|---|---|
| `8443` | TCP | **Ceph Manager Dashboard** (HTTPS) — restrict CIDR to your IP (`/32`) |
| `3300`, `6789` | TCP | Ceph Monitor v2 / v1 (between cluster nodes) |
| `6800-7300` | TCP | Ceph OSD / MGR daemons (between cluster nodes) |
| `5000` | TCP | Flask RADOS Demo App (`app.py`, optional) |

---

## How to Run

### Method 1: Via CB-Tumblebug REST API / CB-MapUI Custom Remote Command

Because `ceph` scripts are run sequentially across master and member roles, execute them via CB-MapUI's custom command fields or CB-Tumblebug's `/cmd/infra/{infraId}` API:

```bash
export TB_ENDPOINT="http://localhost:1323/tumblebug"
export TB_AUTH="default:default"
export NS_ID="default"
export INFRA_ID="mc-ceph"

# 1. Bootstrap Ceph Master on node g1-1
curl -sS -u "$TB_AUTH" -X POST \
  "${TB_ENDPOINT}/ns/${NS_ID}/cmd/infra/${INFRA_ID}?nodeId=g1-1&async=true" \
  -H "Content-Type: application/json" \
  -d '{"command":["curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/ceph/1.setupCephMaster.sh -o ~/1.setupCephMaster.sh && chmod +x ~/1.setupCephMaster.sh && ~/1.setupCephMaster.sh"]}'

# 2. Retrieve Ceph SSH public key from Master
curl -sS -u "$TB_AUTH" -X POST \
  "${TB_ENDPOINT}/ns/${NS_ID}/cmd/infra/${INFRA_ID}?nodeId=g1-1" \
  -H "Content-Type: application/json" \
  -d '{"command":["sudo ceph cephadm get-pub-key"]}'

# 3. Prepare Member nodes with the retrieved public key
curl -sS -u "$TB_AUTH" -X POST \
  "${TB_ENDPOINT}/ns/${NS_ID}/cmd/infra/${INFRA_ID}?labelSelector=role=member" \
  -H "Content-Type: application/json" \
  -d '{"command":["curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/ceph/2.setupCephMemberWithPubKey.sh -o ~/2.setupCephMember.sh && chmod +x ~/2.setupCephMember.sh && ~/2.setupCephMember.sh \"<CEPH_PUB_KEY>\""]}'
```

### Method 2: Direct Execution on Target VMs (SSH)

```bash
# 1. On Ceph Master VM (Ubuntu 22.04):
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/ceph/1.setupCephMaster.sh -o 1.setupCephMaster.sh
chmod +x 1.setupCephMaster.sh && ./1.setupCephMaster.sh
# Note the generated admin dashboard password in stdout, then copy the cluster SSH pubkey:
sudo ceph cephadm get-pub-key

# 2. On each Member VM:
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/ceph/2.setupCephMemberWithPubKey.sh -o 2.setupCephMemberWithPubKey.sh
chmod +x 2.setupCephMemberWithPubKey.sh
./2.setupCephMemberWithPubKey.sh "<PASTE_CEPH_PUB_KEY>"

# 3. Back on Master VM: adopt each member host and register available raw disks as OSDs
sudo ceph orch host add <MEMBER_HOSTNAME> <MEMBER_IP>
sudo ceph orch apply osd --all-available-devices

# 4. (Optional) Launch RADOS read/write demo app on Master VM
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/ceph/3.setupDemoAppDepenancies.sh | bash
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/ceph/app.py -o app.py
sudo python3 app.py
```

---

## Script Reference

| File | Role |
|---|---|
| [`1.setupCephMaster.sh`](../../../scripts/usecases/ceph/1.setupCephMaster.sh) | Verifies Ubuntu 22.04, installs Docker & `cephadm` Reef (`18.2.0`), bootstraps Ceph MON/Dashboard (`:8443`) for `cb-user`, installs `ceph-common`. |
| [`2.setupCephMemberWithPubKey.sh`](../../../scripts/usecases/ceph/2.setupCephMemberWithPubKey.sh) | Installs Docker on a member node and appends the master's Ceph SSH public key (`$1`) to `~/.ssh/authorized_keys`. |
| [`3.setupDemoAppDepenancies.sh`](../../../scripts/usecases/ceph/3.setupDemoAppDepenancies.sh) | Installs `python3-pip`, `Faker`, and `Flask` for `app.py`. |
| [`app.py`](../../../scripts/usecases/ceph/app.py) | Flask web demo writing/reading/deleting synthetic objects in Ceph RADOS pool `mypool`. |

---

## Verification & Troubleshooting

```bash
sudo ceph status
sudo ceph orch host ls --detail
sudo ceph osd tree
```

- **Dashboard Access**: Open `https://<MASTER_PUBLIC_IP>:8443` (accept self-signed cert), username `admin`, password printed during `cephadm bootstrap`.
- **Ubuntu version check fails**: The scripts explicitly check for Ubuntu `22.04` — provision Ubuntu 22.04 LTS images for this use case.
- **No OSDs / `HEALTH_WARN`**: Ensure unused raw DataDisks are attached to nodes and run `sudo ceph orch device ls` followed by `sudo ceph orch apply osd --all-available-devices`.
