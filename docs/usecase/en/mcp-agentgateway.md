# Federated MCP & AI-Operated Model Registry (`agentgateway`)

> 🌐 **Language**: **English** | [한국어](../ko/mcp-agentgateway.md) · [📚 All Use Cases](README.md)

**Deploy a Hugging Face-style AI model catalog on Kubernetes exposed through governed Model Context Protocol (MCP) adapters and federated behind [agentgateway](https://agentgateway.dev) with per-consumer route views, live web updates, and optional KServe integration.**

- **Scripts Directory**: [`scripts/usecases/mcp/`](../../../scripts/usecases/mcp/)
- **Key Scripts**: `deploy-registry-db.sh`, `deploy-registry-backend.sh`, `deploy-registry-web.sh`, `deploy-mcp-servers.sh`, `deploy-mcp-serving-adapter.sh`, `deploy-agentgateway.sh`, `test-mcp-e2e.sh`
- **CB-MapUI Category**: `🔌 MCP (agentgateway)` (steps 1–11 + scale-out & topology visualization options)

---

## Overview

As organizations connect AI agents (Claude Code, VS Code Copilot, Hermes Agent, custom agents) to internal databases, REST services, and MLOps clusters via **MCP (Model Context Protocol)**, two architectural challenges arise immediately:
1. **Governance (Read vs. Write Paths)**: Giving an LLM raw write SQL access is dangerous, yet blocking ad-hoc analytics is overly restrictive.
2. **Tool Sprawl & Federation**: Connecting every client directly to 5–20 separate MCP servers breaks client ergonomics and bloats context windows with irrelevant tools.

This use case solves both problems in a complete, CPU-only Kubernetes demo (`namespace: mcp-demo`):
- **Model Registry Application**: PostgreSQL 16 seeded with a Hugging Face-style agriculture/livestock & LLM model catalog (`model-registry-db`), a FastAPI CRUD API (`model-registry-backend`), and a live-updating nginx web catalog (`model-registry-web`, NodePort `30902`) with a 5-second live change feed, `NEW` glow badges, and A/B/C serving-method classification badges.
- **Governed Stateless MCP Adapters (FastMCP 2.x)**:
  - `mcp-model-registry-backend`: Curated **write-capable** API wrappers (`registry_search_models`, `registry_register_model`, `registry_delete_model`, `registry_get_serving_guide`) enforcing validation and duplicate checks.
  - `mcp-model-registry-db`: **Read-only SQL** adapter (`db_query`, `db_list_tables`) enabling rich analytical queries safely.
  - `mcp-kserve-serving` *(optional)*: Queries live KServe `InferenceService` objects in the same cluster (`serving_list_served_models`, `serving_get_served_model`) so an AI agent can join catalog metadata with live serving status (*"Which catalog models are currently not deployed?"*).
- **Federated MCP Gateway (`agentgateway v1.3.1`)**: Unifies all adapters behind one external Streamable HTTP endpoint (`:30900`) and exposes **per-consumer route views** (`/mcp` full view, `/mcp-registry` catalog-only view, `/mcp-serving` monitoring-only view) plus an Admin UI (`:30901/ui/`).

### Why This Use Case Matters

1. **Blueprint for Enterprise Agentic Architectures**: Demonstrates the production pattern of **MCP Federation + Least-Privilege Route Views + Curated Write API vs. Read-Only Analytics** on cloud-neutral Kubernetes infrastructure.
2. **Stateless, Horizontally Scalable MCP**: Both FastMCP adapters (`stateless_http=True`, zero container image builds via ConfigMaps) and `agentgateway` (token-encoded backend session routing) scale cleanly across replicas without sticky sessions — demonstrated visually via CB-MapUI's `Scale OUT / Scale IN` burst presets.
3. **End-to-End Multi-Layer Demo**: Connects natural-language AI clients directly to live web UI updates and KServe MLOps state — ideal for architecture workshops, PoCs, and AI-platform evaluations on CPU-only multi-cloud VMs.

---

## Architecture

```mermaid
flowchart TB
    Browser["Web Browser"] -->|"HTTP :30902"| Web
    AIClient["AI Clients<br/>(Claude Code / VS Code Copilot / MCP Inspector)"] -->|"Streamable HTTP :30900<br/>/mcp · /mcp-registry · /mcp-serving"| AGW
    Admin["Operator"] -.->|"Admin UI :30901/ui/"| AGW

    subgraph K8s["Kubernetes namespace: mcp-demo"]
        Web["model-registry-web (nginx)<br/>Live Feed + Serving Badges"]
        AGW["agentgateway v1.3.1<br/>Federated MCP Gateway"]

        Backend["model-registry-backend<br/>(FastAPI CRUD API)"]
        DB["model-registry-db<br/>(PostgreSQL 16 + Seeded Catalog)"]

        MCPReg["mcp-model-registry-backend<br/>(Curated Write/Read Tools)"]
        MCPDB["mcp-model-registry-db<br/>(Read-Only SQL Tools)"]
        MCPServ["mcp-kserve-serving (Optional)<br/>(Live KServe Read-Only Tools)"]

        Web -->|"/api proxy"| Backend
        Backend --> DB

        AGW -->|"target: registry"| MCPReg
        AGW -->|"target: db"| MCPDB
        AGW -.->|"target: serving (auto-detected)"| MCPServ

        MCPReg --> Backend
        MCPDB -->|"SELECT only"| DB
    end

    MCPServ -.->|"K8s API"| KServe["KServe InferenceServices<br/>(Same Cluster)"]
```

### Per-Consumer Route Views on `agentgateway` (`:30900`)

| Route | Exposed Tools | Intended Consumer |
|---|---|---|
| `/mcp` | All federated tools (up to 10) | Admin / full-capability AI agent |
| `/mcp-registry` | `registry_*` + `db_*` (8 tools) | Catalog operations & analytics agent |
| `/mcp-serving` | `list_served_models`, `get_served_model` (2 tools, unprefixed) | Read-only serving monitor agent |

---

## Prerequisites & Infrastructure Setup

- **Compute**: **No GPU required** — CPU-only Kubernetes cluster (control plane + 1+ worker via [Multi-Cloud Kubernetes](kubernetes-multicloud-cluster.md)). Optionally deploy on the same cluster as [KServe](kserve-model-serving.md) to enable the `serving` adapter.
- **Required Inbound Security Group Ports**:

| Port | Protocol | Service | Security Guidance |
|---|---|---|---|
| `30900` | TCP | **agentgateway Federated MCP** (`/mcp`, `/mcp-registry`, `/mcp-serving`) | Restrict CIDR to trusted client IPs (`demo has no auth`) |
| `30901` | TCP | **agentgateway Admin UI** (`/ui/`) | **Restrict CIDR to My IP (`/32`)** |
| `30902` | TCP | **Model Registry Web Catalog** | Open for browser demo |

---

## How to Run

### Method 1: Automated 11-Step Workflow via CB-MapUI (Recommended)

In CB-MapUI **Remote Command**, select category **`🔌 MCP (agentgateway)`**:

1. **Steps 1–4**: Build/verify K8s cluster (`Deploy Control Plane` → `Get Join Command` → `Deploy Worker` → `Check Cluster Status`).
2. **Step 5**: `5. Deploy Model Registry DB` — PostgreSQL 16 + seeded catalog (`deploy-registry-db.sh`).
3. **Step 6**: `6. Deploy Model Registry Backend` — FastAPI REST service (`deploy-registry-backend.sh`).
4. **Step 7**: `7. Deploy Model Registry Web (NodePort 30902)` — live catalog browser (`deploy-registry-web.sh`). *(Optional `7-opt` presets scale the web deployment out to 30 replicas and back to 1 for burst visualization!)*
5. **Step 8**: `8. Deploy MCP Adapters` — deploys both `registry` and `db` FastMCP adapters (`deploy-mcp-servers.sh`).
6. **Step 8-opt** *(optional, if KServe is installed)*: `8-opt. Deploy KServe Serving Adapter` (`deploy-mcp-serving-adapter.sh`).
7. **Step 9**: `9. Deploy agentgateway` — auto-detects installed adapters, exposes `:30900` & `:30901`, and prints ready-to-copy `claude mcp add` and VS Code Copilot commands!
8. **Step 10**: `10. Run E2E Demo` — executes `test-mcp-e2e.sh` through the gateway (tool listing, SQL analytics, register/delete governance verification).
9. **Step 11**: `11. Check MCP Stack Status` — inspects pods, services, external URLs, and gateway logs. *(Optional `11-opt` adds Weave Scope or Cilium Hubble UI to watch live traffic!)*

### Method 2: Direct Execution on Control Plane (SSH or CB-Tumblebug REST API)

```bash
BASE="https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/scripts/usecases/mcp"
curl -fsSL "$BASE/deploy-registry-db.sh" | bash
curl -fsSL "$BASE/deploy-registry-backend.sh" | bash
curl -fsSL "$BASE/deploy-registry-web.sh" | bash
curl -fsSL "$BASE/deploy-mcp-servers.sh" | bash
# Optional if KServe runs on the same cluster:
# curl -fsSL "$BASE/deploy-mcp-serving-adapter.sh" | bash
curl -fsSL "$BASE/deploy-agentgateway.sh" | bash
curl -fsSL "$BASE/test-mcp-e2e.sh" | bash
```

### Connecting AI Clients

```bash
# 1. Open the live web catalog
open "http://<CONTROL_PLANE_PUBLIC_IP>:30902"

# 2. Register in Claude Code
claude mcp add --transport http model-registry "http://<CONTROL_PLANE_PUBLIC_IP>:30900/mcp"
# Sample prompt:
#   "Find CPU-only agriculture models, then register a new onnx model called
#    tomato-ripeness-cnn and explain how it would be served on KServe."

# 3. Or inspect interactively with MCP Inspector
npx @modelcontextprotocol/inspector
# Select Transport: Streamable HTTP → URL: http://<CONTROL_PLANE_PUBLIC_IP>:30900/mcp
```

---

## Script Reference

| Script | Role |
|---|---|
| [`deploy-registry-db.sh`](../../../scripts/usecases/mcp/deploy-registry-db.sh) | Deploys PostgreSQL 16 in `mcp-demo` seeded with KServe-compatible ML & LLM models. |
| [`deploy-registry-backend.sh`](../../../scripts/usecases/mcp/deploy-registry-backend.sh) | Deploys FastAPI catalog CRUD API (`search`, `get`, `register`, `delete`). |
| [`deploy-registry-web.sh`](../../../scripts/usecases/mcp/deploy-registry-web.sh) | Deploys nginx web UI (NodePort `30902`) with live change feed and A/B/C serving badges. |
| [`deploy-mcp-servers.sh`](../../../scripts/usecases/mcp/deploy-mcp-servers.sh) | Deploys stateless FastMCP adapters for curated catalog API (`registry`) and read-only SQL (`db`). |
| [`deploy-mcp-serving-adapter.sh`](../../../scripts/usecases/mcp/deploy-mcp-serving-adapter.sh) | Optional 3rd MCP adapter querying live KServe `InferenceService` status (re-run `deploy-agentgateway.sh` after installing). |
| [`deploy-agentgateway.sh`](../../../scripts/usecases/mcp/deploy-agentgateway.sh) | Deploys `agentgateway v1.3.1` federating active adapters under `/mcp`, `/mcp-registry`, and `/mcp-serving` (`:30900`) + Admin UI (`:30901`). |
| [`test-mcp-e2e.sh`](../../../scripts/usecases/mcp/test-mcp-e2e.sh) | Automated end-to-end Streamable HTTP MCP test verifying discovery, SQL queries, and register/delete round-trips. |

---

## Verification, Security & Cleanup

- **Admin UI Note**: With static config (`-f`), `agentgateway`'s Admin UI (`:30901/ui/`) runs in read-only inspection mode (**Traffic → Routes** shows the federated routes). Use **MCP Inspector** for interactive browser tool invocations.
- **Security**: Demo endpoints intentionally have **no authentication**. Restrict Security Group CIDRs to your IP (`/32`) or add JWT/TLS policies to `agentgateway` before exposing beyond a demo.
- **Cleanup**: `kubectl delete namespace mcp-demo`.
