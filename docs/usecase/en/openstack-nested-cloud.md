# Multi-Cloud Nested OpenStack Deployment & Dynamic CSP Registration

> 🌐 **Language**: **English** | [한국어](../ko/openstack-nested-cloud.md) · [📚 All Use Cases](README.md)

**Bootstrap self-hosted OpenStack private clouds (via DevStack or Docker-based Kolla-Ansible) on cloud bare-metal instances across global regions, and dynamically register them back into CB-Tumblebug as live CSPs without restarting the server.**

- **Scripts Directory**: [`scripts/usecases/openstack/`](../../../scripts/usecases/openstack/) (DevStack) & [`scripts/usecases/openstack/kolla/`](../../../scripts/usecases/openstack/kolla/) (Kolla-Ansible)
- **CB-MapUI Categories**: `☁️ OpenStack (Kolla-Ansible)` (recommended for persistence) and `☁️ OpenStack (DevStack)` (lightweight dev/test), plus **Runtime CSP Registration** (`csp-registration.js`)
- **Built-in Infra Template**: `infra-usecase-multi-openstack-base` (9 global AWS `m5.metal` bare-metal regions)

---

## Overview

In a classic multi-cloud federation or sovereign cloud research scenario, teams often need **multiple geographically distributed OpenStack clouds** to test private/hybrid cloud orchestration, multi-OpenStack federation, or 1:N OpenStack-type CSP support in CB-Tumblebug — without waiting weeks to rack physical servers.

This use case turns public-cloud **bare-metal VMs** (e.g., AWS `m5.metal` with hardware KVM) provisioned by CB-Tumblebug into full, working **OpenStack (`2025.2`) clouds** (Keystone, Nova/KVM, Glance with Ubuntu 22.04 cloud image, Neutron, Cinder, Horizon, plus automatic CB-Spider `gophercloud v2` service catalog compatibility), and then **registers those newly built OpenStack clouds back into CB-Tumblebug as new CSPs** — enabling nested VM provisioning right from the same Cloud-Barista map!

### DevStack vs. Kolla-Ansible

| Dimension | **DevStack** (`scripts/usecases/openstack/`) | **Kolla-Ansible** (`scripts/usecases/openstack/kolla/`) |
|---|---|---|
| **Target Purpose** | Quick one-off dev/testing | Persistent / production-grade testing **(Recommended)** |
| **Runtime Architecture** | OS processes (`systemd`/`screen`) + Apache path-based proxy (`/identity`, `/compute/v2.1`) | Docker containers (`kolla_keystone`, `kolla_nova`, ...) on standard OpenStack ports (`:5000`, `:8774`, `:9292`, `:9696`, `:8776`, `:80`) |
| **Survives VM Reboot?** | ❌ No (requires re-running `stack.sh`) | ✅ Yes (Docker restart policies auto-recover services) |
| **Install Time** | ~20–40 min (set remote command timeout to `120` min; auto-set in MapUI) | ~20–40 min |
| **CB-Spider Compatibility** | Auto-creates Keystone placeholder endpoints for `load-balancer` (Octavia) & `shared-file-system` (Manila) | Same automatic placeholder catalog entries |

### Why This Use Case Matters

1. **"Cloud-on-Cloud" Multi-Region OpenStack Lab in Under an Hour**: Using `infra-usecase-multi-openstack-base`, you can spin up bare-metal OpenStack clouds across up to 9 global regions (Seoul, Hong Kong, Stockholm, Canada, US West, São Paulo, Cape Town, Sydney, Milan) in parallel and manage all of them as independent OpenStack CSPs (`openstack-<infraId>-<nodeId>`).
2. **Zero-Downtime Dynamic CSP Registration**: CB-MapUI parses the exact `cloudinfo.yaml` and `credentials.yaml` YAML snippets printed by the install/info scripts and calls CB-Tumblebug's runtime APIs (`POST /cloudInfo/{provider}` → `POST /credential` → `GET /loadAssets?providers={provider}`), making each new OpenStack cloud immediately usable for VM provisioning **without restarting CB-Tumblebug or re-running full `make init`**.
3. **Full Lifecycle & IP-Change Recovery**: Includes dedicated scripts to re-extract registration YAML (`2.getRegistrationInfo.sh`), rewrite Keystone endpoints if the host VM's public IP changes after suspend/resume (`3.updateEndpoints.sh`), and cleanly roll back/reset failed installs (`4.cleanDevStack.sh` / `4.cleanKolla.sh`).

---

## Architecture

```mermaid
flowchart TB
    subgraph ControlPlane["Cloud-Barista Control Plane"]
        MapUI["CB-MapUI (:1324)<br/>1. Deploy OpenStack<br/>2. Paste YAML → Runtime CSP Registration"]
        TB["CB-Tumblebug (:1323)<br/>1:N OpenStack-Type CSP Support"]
        Spider["CB-Spider (:1024)<br/>openstack-driver (gophercloud v2)"]
        MapUI --> TB --> Spider
    end

    subgraph BareMetal["AWS Bare-Metal Node (e.g., m5.metal, KVM)"]
        subgraph OS["Self-Hosted OpenStack 2025.2 (Kolla Containers or DevStack)"]
            Horizon["Horizon Dashboard :80"]
            Keystone["Keystone :5000 (Kolla) / :80/identity (DevStack)"]
            Nova["Nova :8774 + Placement :8780 + noVNC :6080"]
            Glance["Glance :9292 (Ubuntu 22.04 Cloud Image)"]
            Neutron["Neutron :9696"]
            Cinder["Cinder :8776 (50 GiB LVM Loopback)"]
        end
        KVM["Hardware KVM Hypervisor"] --> NestedVMs["Nested OpenStack VMs<br/>(Provisioned via CB-Tumblebug!)"]
        Nova --> KVM
    end

    Spider -->|"OpenStack REST APIs"| OS
```

---

## Prerequisites & Infrastructure Setup

- **Instance Type**: **Bare-metal** VM with hardware KVM support (e.g., AWS `m5.metal`; non-metal instances fall back to slow software QEMU emulation).
  - **Cost Reminder**: `m5.metal` costs ~\$4.6/hour — suspend/terminate when not in use (use Elastic IP or `3.updateEndpoints.sh` after stop/start).
- **OS & Storage**: Ubuntu 22.04 LTS (24.04 also supported for DevStack), **≥ 100 GB** root disk recommended (300 GB in `infra-usecase-multi-openstack-base`; Cinder allocates a 50 GiB loopback LVM volume in Kolla).
- **Built-in Infra Template**: `infra-usecase-multi-openstack-base` (`init/templates/infra-usecase-multi-openstack-base.json`).
- **Required Inbound Security Group Ports**:

| Deployment | Required Inbound TCP Ports |
|---|---|
| **Kolla-Ansible** | `80` (Horizon), `5000` (Keystone), `6080` (noVNC), `8774` (Nova), `8776` (Cinder), `8780` (Placement), `9292` (Glance), `9696` (Neutron), `9876` (Octavia) |
| **DevStack** | `80` (Horizon & Keystone), `6080` (noVNC), `8774` (Nova), `8776` (Cinder), `9292` (Glance), `9696` (Neutron), `9876` (Octavia) |

---

## How to Run

### Method 1: Automated Deployment + Runtime Registration via CB-MapUI (Recommended)

1. **Provision Bare-Metal Infra**: Deploy one or more `m5.metal` nodes (or use `infra-usecase-multi-openstack-base`).
2. **Install OpenStack**:
   - Open **Remote Command** and select **`☁️ OpenStack (Kolla-Ansible)`** *(recommended)* or **`☁️ OpenStack (DevStack)`**.
   - Run **`1. Install Kolla-Ansible`** (or **`1. Install DevStack`**).
   - CB-MapUI automatically injects unique multi-cloud identity and geo-location flags using CB-Tumblebug dynamic functions:
     `--csp-name openstack-$$Func(GetInfraId())-$$Func(GetNodeId()) --latitude $$Func(GetLocationLatitude()) --longitude $$Func(GetLocationLongitude()) --location "$$Func(GetLocationDisplay())"`
   - For DevStack, CB-MapUI automatically raises the remote command timeout to `120` minutes (and `stack.sh` runs detached so SSH disconnects do not abort it).
   - Use the **App Readiness** panel to open the required OpenStack API Security Group ports in one click.
3. **Register Dynamically in CB-MapUI (Zero Restart!)**:
   - Copy the `cloudinfo.yaml` and `credentials.yaml` output printed at the end of Step 1 (or re-fetch anytime with **`2. Get Registration Info`**).
   - Open CB-MapUI's **Register CSP at Runtime** dialog, paste the output — CB-MapUI parses every field automatically and executes:
     1. `POST /cloudInfo/{provider}`
     2. `POST /credential`
     3. `GET /loadAssets?providers={provider}` (loads specs/images for that single OpenStack in seconds!).
   - Your new OpenStack cloud immediately appears on the map at the host VM's latitude/longitude, ready to provision nested VMs!
4. **Day-2 Maintenance Presets**:
   - **`3. Update Endpoints (IP changed)`**: Run after VM stop/start if the public IP changed.
   - **`4. Clean / Rollback`**: Cleanly removes a failed or stale install for re-deployment.

### Method 2: Static File Registration (`make enc-cred && make init`)

If you prefer persisting the OpenStack provider in config files (see also [OpenStack-Type CSP Support](../../feature_guide/openstack-type-csp-support.md)):
1. Append the printed `cloudinfo.yaml` snippet to `assets/cloudinfo.yaml`.
2. Append the printed `credentials.yaml` snippet to `~/.cloud-barista/credentials.yaml`.
3. Run `make enc-cred && make init`.

### Method 3: Direct Execution on Bare-Metal VM (SSH)

```bash
# Kolla-Ansible (Recommended)
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/openstack/kolla/1.installKolla.sh -o /tmp/installKolla.sh
bash /tmp/installKolla.sh \
  --csp-name openstack-seoul-1 \
  --password "YourStrongPassword!" \
  --release 2025.2 \
  --latitude 37.5665 --longitude 126.9780 --location "Seoul, South Korea"

# Or DevStack
curl -fsSL https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/openstack/1.installDevStack.sh -o /tmp/installDevStack.sh
bash /tmp/installDevStack.sh --csp-name openstack-devstack --password "YourStrongPassword!" --branch stable/2025.2
```

---

## Script Reference

| Step | DevStack (`scripts/usecases/openstack/`) | Kolla-Ansible (`scripts/usecases/openstack/kolla/`) | Role & Key Flags |
|---|---|---|---|
| **1. Install** | [`1.installDevStack.sh`](../../../scripts/usecases/openstack/1.installDevStack.sh) | [`1.installKolla.sh`](../../../scripts/usecases/openstack/kolla/1.installKolla.sh) | Installs OpenStack `2025.2`, seeds Ubuntu 22.04 image, adds CB-Spider placeholders, outputs YAML snippets (`--password`, `--branch`/`--release`, `--csp-name`, `--latitude`, `--longitude`, `--location`). |
| **2. Info** | [`2.getRegistrationInfo.sh`](../../../scripts/usecases/openstack/2.getRegistrationInfo.sh) | [`2.getRegistrationInfo.sh`](../../../scripts/usecases/openstack/kolla/2.getRegistrationInfo.sh) | Re-verifies placeholders/endpoints and prints `cloudinfo.yaml` + `credentials.yaml` snippets. |
| **3. Update IP** | [`3.updateEndpoints.sh`](../../../scripts/usecases/openstack/3.updateEndpoints.sh) | [`3.updateEndpoints.sh`](../../../scripts/usecases/openstack/kolla/3.updateEndpoints.sh) | Rewrites Keystone service catalog URLs after a host public IP change. |
| **4. Clean** | [`4.cleanDevStack.sh`](../../../scripts/usecases/openstack/4.cleanDevStack.sh) | [`4.cleanKolla.sh`](../../../scripts/usecases/openstack/kolla/4.cleanKolla.sh) | Tears down services for a clean reinstall (`--full` removes source/Docker images too). |

---

## Verification & Troubleshooting

- **Horizon Dashboard**: `http://<PUBLIC_IP>/` (Kolla) or `http://<PUBLIC_IP>/dashboard` (DevStack), user `admin`, default password `cbtumblebug` *(change for any non-local deployment!)*.
- **"No suitable endpoint could be found in the service catalog"**: CB-Spider's `gophercloud v2` checks for `block-storage`, `load-balancer`, and `shared-file-system`. Run `2.getRegistrationInfo.sh` or `3.updateEndpoints.sh` to auto-repair missing catalog placeholders.
- **Kolla containers stopped after reboot**: `docker ps -a | grep kolla` and `docker restart $(docker ps -a --filter "name=kolla" -q)`.
- **Exposing a nested VM service externally**: Use CB-MapUI's `🌐 Network → Port Forwarding: Add rule` (`iptables DNAT`) on the bare-metal host to forward external ports to an OpenStack Floating IP.
