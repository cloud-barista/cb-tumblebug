(() => {
  "use strict";

  const REPO_TB = "https://github.com/cloud-barista/cb-tumblebug/blob/main/";
  const REPO_SP = "https://github.com/cloud-barista/cb-spider";
  const REPO_TERRARIUM = "https://github.com/cloud-barista/mc-terrarium";
  const REPO_MAPUI = "https://github.com/cloud-barista/cb-mapui";
  const SWAGGER_LIVE =
    "https://cloud-barista.github.io/api/?url=https://raw.githubusercontent.com/cloud-barista/cb-tumblebug/main/src/interface/rest/docs/swagger.yaml";

  /* =========================================================================
   * 0. Fallback Live Stats (overridden at runtime by ./stats.json generated
   *    automatically in .github/workflows/deploy-pages.yaml)
   * ========================================================================= */
  const DEFAULT_STATS = {
    firstCommitDate: "2019-06-18",
    versions: {
      tumblebug: "v0.14.1",
      spider: "v0.14.1",
      terrarium: "v0.1.4",
      mapui: "v0.14.0"
    },
    tumblebug: { commits: 5544, tags: 211, latestTag: "v0.14.1" },
    spider: { commits: 6188, tags: 231, latestTag: "v0.14.1" },
    combined: { commits: 11732, tags: 442 },
    apis: { openapiOps: 384, mcpTools: 67 },
    coverage: {
      cspCount: 10,
      totalRegions: 194,
      regionsByCsp: {
        aws: 33, azure: 48, gcp: 43, alibaba: 32, tencent: 17,
        ibm: 13, ncp: 3, nhn: 3, kt: 1, openstack: 1
      },
      managedK8sCsps: ["alibaba", "aws", "azure", "gcp", "ibm", "ncp", "nhn", "tencent"],
      csiProviders: ["alibaba", "aws", "azure", "gcp", "ibm", "ncp", "nhn", "onprem", "tencent"],
      rdbmsCsps: ["alibaba", "aws", "azure", "gcp", "ibm", "ncp", "nhn", "openstack", "tencent"]
    },
    catalog: {
      specs: 98960,
      images: 234602,
      pricedPct: 94,
      gpuSpecs: 2807,
      arm64Specs: 11583,
      latencyPairs: 10890,
      snapshotDate: "2026-10-30",
      analytics: {
        totalGpuSpecs: 2807,
        totalArm64Specs: 11583,
        latencyPairs: 10890,
        osBreakdown: {
          linux: 208212,
          windows: 25936,
          other: 454,
          gpuImages: 90954,
          basicImages: 11258
        },
        specsByCsp: [
          { csp: "azure", name: "Azure", specs: 49954, priced: 46006, pricedPct: 92, gpu: 795, arm64: 2848, images: 906, minHr: 0.0052, medHr: 1.925, maxHr: 274.46 },
          { csp: "aws", name: "AWS", specs: 22001, priced: 21576, pricedPct: 98, gpu: 756, arm64: 7068, images: 231722, minHr: 0.0028, medHr: 1.997, maxHr: 431.88 },
          { csp: "gcp", name: "GCP", specs: 12388, priced: 11573, pricedPct: 93, gpu: 334, arm64: 1346, images: 273, minHr: 0.0076, medHr: 1.715, maxHr: 134.76 },
          { csp: "alibaba", name: "Alibaba", specs: 8861, priced: 8444, pricedPct: 95, gpu: 484, arm64: 321, images: 432, minHr: 0.0039, medHr: 0.648, maxHr: 144.97 },
          { csp: "tencent", name: "Tencent", specs: 3049, priced: 3047, pricedPct: 100, gpu: 132, arm64: 0, images: 248, minHr: 0.0100, medHr: 0.670, maxHr: 41.07 },
          { csp: "ibm", name: "IBM", specs: 2003, priced: 1985, pricedPct: 99, gpu: 111, arm64: 0, images: 820, minHr: 0.0380, medHr: 1.907, maxHr: 118.50 },
          { csp: "ncp", name: "NCP", specs: 407, priced: 393, pricedPct: 97, gpu: 105, arm64: 0, images: 84, minHr: 0.0110, medHr: 0.719, maxHr: 36.76 },
          { csp: "kt", name: "KT Cloud", specs: 220, priced: 77, pricedPct: 35, gpu: 81, arm64: 0, images: 24, minHr: 0.0185, medHr: 0.615, maxHr: 8.95 },
          { csp: "nhn", name: "NHN", specs: 71, priced: 71, pricedPct: 100, gpu: 9, arm64: 0, images: 85, minHr: 0.0099, medHr: 0.295, maxHr: 35.41 },
          { csp: "openstack", name: "OpenStack", specs: 6, priced: 0, pricedPct: 0, gpu: 0, arm64: 0, images: 8, minHr: null, medHr: null, maxHr: null }
        ],
        gpuModels: [
          { model: "NVIDIA T4", specs: 480, csps: ["AWS", "Azure", "Alibaba", "Tencent", "NCP", "NHN", "KT"], minHr: 0.46, medHr: 1.85 },
          { model: "NVIDIA L4", specs: 385, csps: ["AWS", "GCP", "IBM", "NCP"], minHr: 0.20, medHr: 1.81 },
          { model: "NVIDIA A10", specs: 356, csps: ["Alibaba", "Azure"], minHr: 0.25, medHr: 2.29 },
          { model: "NVIDIA RTX PRO 6000", specs: 168, csps: ["Azure", "GCP"], minHr: 0.32, medHr: 4.50 },
          { model: "NVIDIA A100", specs: 152, csps: ["AWS", "Azure", "GCP", "Tencent", "NHN", "KT"], minHr: 3.67, medHr: 14.69 },
          { model: "NVIDIA V100", specs: 146, csps: ["AWS", "Alibaba", "IBM", "Tencent", "KT"], minHr: 1.72, medHr: 6.28 },
          { model: "NVIDIA A10G", specs: 144, csps: ["AWS"], minHr: 1.01, medHr: 4.10 },
          { model: "NVIDIA H100", specs: 142, csps: ["AWS", "Azure", "GCP", "IBM"], minHr: 6.88, medHr: 22.12 },
          { model: "NVIDIA L40S", specs: 98, csps: ["AWS", "IBM"], minHr: 1.86, medHr: 6.50 },
          { model: "NVIDIA L20", specs: 81, csps: ["Alibaba", "Tencent"], minHr: 0.17, medHr: 3.01 }
        ],
        priceTiers: [
          { tier: "<$0.10/h", count: 5185 },
          { tier: "$0.10–$0.50/h", count: 21171 },
          { tier: "$0.50–$2/h", count: 24096 },
          { tier: "$2–$10/h", count: 34362 },
          { tier: "$10+/h", count: 8358 },
          { tier: "Unpriced", count: 5788 }
        ],
        bench4v16g: [
          { csp: "AWS", specs: 720, minHr: 0.0896, medHr: 0.2342 },
          { csp: "Azure", specs: 1434, minHr: 0.0896, medHr: 0.2400 },
          { csp: "Tencent", specs: 136, minHr: 0.0900, medHr: 0.2000 },
          { csp: "Alibaba", specs: 397, minHr: 0.0940, medHr: 0.1816 },
          { csp: "GCP", specs: 466, minHr: 0.1115, medHr: 0.2141 },
          { csp: "NHN", specs: 3, minHr: 0.1615, medHr: 0.1954 },
          { csp: "KT Cloud", specs: 2, minHr: 0.1621, medHr: 0.1824 },
          { csp: "NCP", specs: 17, minHr: 0.1745, medHr: 0.1892 },
          { csp: "IBM", specs: 35, minHr: 0.1930, medHr: 0.2330 }
        ]
      }
    },
    docs: {
      featureGuides: 22,
      useCaseGuides: 15,
      testingGuides: 6,
      designAndUseCases: 7
    }
  };

  let liveStats = DEFAULT_STATS;

  function calcYearsSince(isoDate) {
    const parts = String(isoDate || "2019-06-18").split("-").map(Number);
    const startYear = parts[0] || 2019;
    const startMonth = (parts[1] || 6) - 1;
    const startDay = parts[2] || 18;
    const now = new Date();
    let years = now.getFullYear() - startYear;
    if (now.getMonth() < startMonth || (now.getMonth() === startMonth && now.getDate() < startDay)) {
      years -= 1;
    }
    return Math.max(1, years);
  }

  function formatShortK(n) {
    if (n >= 1000) {
      const val = Math.floor((n / 1000) * 10) / 10;
      return `${val.toFixed(val % 1 === 0 ? 0 : 1)}k`;
    }
    return String(n);
  }

  function formatComma(n) {
    return Number(n || 0).toLocaleString("en-US");
  }

  function buildTokens() {
    const s = liveStats;
    const now = new Date();
    const years = calcYearsSince(s.firstCommitDate);
    const currentYear = now.getFullYear();
    const cov = s.coverage || DEFAULT_STATS.coverage;
    const cat = s.catalog || DEFAULT_STATS.catalog;
    const apis = s.apis || DEFAULT_STATS.apis;
    const docs = s.docs || DEFAULT_STATS.docs;
    const vers = s.versions || DEFAULT_STATS.versions;
    const comb = s.combined || DEFAULT_STATS.combined;
    const sp = s.spider || DEFAULT_STATS.spider;

    return {
      years: String(years),
      currentYear: String(currentYear),
      tbVersion: vers.tumblebug || "v0.14.1",
      spVersion: vers.spider || "v0.14.1",
      terrariumVersion: vers.terrarium || "v0.1.4",
      combinedCommits: formatComma(comb.commits),
      combinedCommitsShort: formatShortK(comb.commits),
      combinedTags: formatComma(comb.tags),
      spCommits: formatComma(sp.commits),
      openapiOps: String(apis.openapiOps),
      mcpTools: String(apis.mcpTools),
      cspCount: String(cov.cspCount),
      totalRegions: String(cov.totalRegions),
      managedK8sCount: String((cov.managedK8sCsps || []).length),
      rdbmsCount: String((cov.rdbmsCsps || []).length),
      specs: formatComma(cat.specs),
      specsShort: formatShortK(cat.specs),
      images: formatComma(cat.images),
      imagesShort: formatShortK(cat.images),
      gpuSpecs: formatComma(cat.gpuSpecs),
      arm64Specs: formatComma(cat.arm64Specs || DEFAULT_STATS.catalog.arm64Specs),
      latencyPairs: formatComma(cat.latencyPairs || DEFAULT_STATS.catalog.latencyPairs),
      pricedPct: String(cat.pricedPct),
      snapshotDate: cat.snapshotDate || "2026-10-30",
      featureDocs: String(docs.featureGuides),
      useCaseDocs: String(docs.useCaseGuides || 15),
      testDocs: String(docs.testingGuides),
      designDocs: String((DOCS_HUB && DOCS_HUB.design ? DOCS_HUB.design.length : docs.designAndUseCases) || 6)
    };
  }

  function interpolate(text, tokens) {
    if (typeof text !== "string" || !text.includes("{{")) return text;
    return text.replace(/\{\{(\w+)\}\}/g, (_, key) => (key in tokens ? tokens[key] : `{{${key}}}`));
  }

  /* =========================================================================
   * 1. Static UI Translations (EN default / KR toggle)
   * ========================================================================= */
  const I18N = {
    en: {
      "nav.demos": "Use Cases",
      "nav.arch": "Architecture",
      "nav.catalog": "Asset Catalog",
      "nav.cn": "Ecosystem",
      "nav.coverage": "Capabilities",
      "nav.docs": "Docs",
      "nav.adopters": "Adopters",

      "hero.badge": "Open Source Since 2019 · Apache-2.0 · Release {{tbVersion}}",
      "hero.title1": "Multi-Cloud Infrastructure",
      "hero.title2": "Orchestration",
      "hero.title3": "at Scale",
      "hero.desc":
        "Cloud-Barista unites CB-Tumblebug (multi-cloud infrastructure orchestrator, live asset catalog, and MCP server) with CB-Spider (universal cloud driver) and OpenTofu to provision, scale, and operate heterogeneous IaaS (compute, GPU, networking, storage, and managed platforms) across {{cspCount}}+ global, regional, and OpenStack clouds through one API.",
      "hero.cta.start": "Get Started in 5 Minutes",
      "hero.cta.arch": "Explore Architecture",
      "hero.p.gpu": "AI GPU Farm",
      "hero.p.scale": "10k Global Fleet",
      "hero.p.hybrid": "Hybrid + OpenStack",

      "metric.csps": "Global & regional CSPs and private OpenStack",
      "metric.catalog": "Validated VM specs & images ({{gpuSpecs}} GPU, {{pricedPct}}% priced)",
      "metric.scale": "Cloud regions & 10,000-VM lifecycle scale validated",
      "metric.longevity": "Combined commits & {{combinedTags}}+ releases since June 2019",
      "metric.apis": "OpenAPI REST endpoints & production-hardened MCP tools",

      "demo.eyebrow": "USE CASE WALKTHROUGHS",
      "demo.title": "Multi-Cloud Use Cases, Step by Step",
      "demo.desc":
        "Step-by-step screen recordings of representative multi-cloud workflows. Click any step to inspect, slow down to 0.5×, or expand to fullscreen.",
      "demo.t1.t": "Multi-Cloud LLM Fleet",
      "demo.t1.s": "7 Steps · make init → AWS + GCP + Azure",
      "demo.t2.t": "MCP AI-Driven GPU Farm",
      "demo.t2.s": "6 Steps · Claude Code → 8× L4 + WebUI",
      "demo.t3.t": "10,372 VMs Global Scale",
      "demo.t3.s": "5 Steps · 9+ CSPs · 145 NodeGroups",
      "demo.t4.t": "Clouds on Clouds (OSS '26)",
      "demo.t4.s": "7 Steps · Bare-Metal → OpenStack → K8s",
      "demo.t5.t": "K8s + KServe & AI MCP",
      "demo.t5.s": "7 Steps · IaaS → K8s/OTel → KServe → MCP",
      "demo.zoom": "⛶ Fullscreen",

      "arch.eyebrow": "INTERACTIVE KUBERNETES ARCHITECTURE (make k-up)",
      "arch.title": "Single Gateway · AI MCP Governance · 3-Path Multi-Cloud Execution",
      "arch.desc":
        "Filter any colored data flow or click any Kubernetes pod, store, or cloud channel below to inspect how CB-Tumblebug orchestrates {{cspCount}} CSPs through Direct SDK, CB-Spider, and MC-Terrarium (OpenTofu).",
      "arch.flow.all": "All Flows",
      "arch.flow.rest": "Ingress / REST",
      "arch.flow.mcp": "MCP (JWT)",
      "arch.flow.direct": "Direct SDK",
      "arch.flow.secret": "Secrets",
      "arch.clickhint": "Click any node to inspect design rationale →",

      "scale.eyebrow": "PROVEN STABILITY & ULTRA-LARGE-SCALE VERIFICATION",
      "scale.title": "10,456-VM Full Lifecycle Verified on Kubernetes Across 10 CSPs & 146 Regions",
      "scale.badge": "0 POD RESTARTS · 0 OOMS · 0 ORPHANS",
      "scale.k1": "Running VMs (99.60%) across 10 CSPs & 146 regions; 438/438 shared VPC/SG/Keys created",
      "scale.k2": "Median 10,456-node status query (>152× faster access info via in-memory status store)",
      "scale.k3": "Dual ntfy (:443 KR / :9443 CN, no inbound port) + 1/8-size otelcol-tb mirror & OTel/Loki/Grafana",
      "scale.k4": "Steady TB RAM (SP 63–385 MiB, etcd 380–1,427 MiB) across 43m 45s 8-stage run",
      "scale.foot":
        "Bulk Suspend 184 s · Bulk Resume (+0.0 s Public IP lag) 184 s · 100% Bulk Terminate 271 s · 438/438 single-pass shared resource cleanup via Direct CSP SDK batch sweeping & #2461 architecture.",
      "scale.link.rep": "10k-VM Test Report ↗",
      "scale.link.arch": "High-Scale Architecture Guide ↗",

      "cat.eyebrow": "ONE-COMMAND ASSET INTELLIGENCE (make init)",
      "cat.title": "Explore the Live Multi-Cloud Spec, GPU, Image & Price Dataset",
      "cat.desc":
        "Running make init or make k-init automatically hydrates PostgreSQL with a normalized, production-grade catalog across {{cspCount}} CSPs, eliminating weeks of manual SKU, AMI, pricing, and latency discovery.",
      "cat.k1": "Normalized Specs ({{pricedPct}}% priced · {{arm64Specs}} ARM64)",
      "cat.k2": "GPU Specs (NVIDIA H100/A100/L4/T4 & AMD)",
      "cat.k3": "OS Images (90,954 GPU-ready · 11,258 curated)",
      "cat.k4": "Inter-Region Latency Pairs (Cross-Cloud RTT)",
      "cat.v.csp": "1. Specs & GPUs by CSP",
      "cat.v.gpu": "2. GPU Models & Pricing",
      "cat.v.price": "3. Cross-Cloud Price Benchmark",
      "cat.v.images": "4. OS Images & Latency",

      "cn.eyebrow": "ECOSYSTEM POSITION",
      "cn.title": "Where It Fits in the Infrastructure Stack",
      "cn.desc":
        "Cloud-Barista adds a multi-cloud layer above individual clouds. It works alongside tools such as OpenTofu, Crossplane, and Cluster API rather than replacing them.",
      "cn.abs1.step": "01 · SERVER LAYER",
      "cn.abs1.arrow": "Abstracts Servers → Hands you a VM",
      "cn.abs1.desc": "Turns bare-metal hardware into private cloud compute, storage, and network pools.",
      "cn.abs2.step": "02 · NODE LAYER",
      "cn.abs2.arrow": "Abstracts Nodes → Hands you a Pod",
      "cn.abs2.desc": "Schedules and self-heals containerized workloads across compute nodes.",
      "cn.abs3.step": "03 · MULTI-CLOUD LAYER",
      "cn.abs3.arrow": "Abstracts Clouds → Hands you Multi-Cloud Infra",
      "cn.abs3.desc":
        "Unifies {{cspCount}}+ public & private clouds so Kubernetes, VMs, GPUs, and nested clouds deploy anywhere via one API.",



      "cmp.col.cap": "Design Focus",
      "cmp.r1.c": "Primary Focus",
      "cmp.r1.cb": "Unified Multi-Cloud IaaS",
      "cmp.r1.tf": "Declarative IaC (Broadest CSP Depth)",
      "cmp.r1.xp": "K8s-Native Control Planes",
      "cmp.r1.capi": "Declarative K8s Lifecycle",
      "cmp.r2.c": "Multi-Cloud Abstraction",
      "cmp.r2.cb": "Built-in Normalized API ({{cspCount}}+ CSPs)",
      "cmp.r2.tf": "Per-CSP Schemas + Modules",
      "cmp.r2.xp": "Custom XRDs & Compositions",
      "cmp.r2.capi": "K8s Cluster & Machine CRDs",
      "cmp.r3.c": "Live Spec, GPU & Price Catalog",
      "cmp.r3.cb": "Built-in ({{specsShort}} Specs · {{imagesShort}} Img)",
      "cmp.r3.tf": "External Tools (e.g. Infracost)",
      "cmp.r3.xp": "External / Custom Providers",
      "cmp.r3.capi": "Outside Scope (K8s Nodes)",
      "cmp.r4.c": "AI Agent (MCP) & Cost Guardrails",
      "cmp.r4.cb": "Built-in ({{mcpTools}} Tools · Cost Cap)",
      "cmp.r4.tf": "Composable (MCP · OPA · Infracost)",
      "cmp.r4.xp": "Composable (K8s RBAC · Kyverno)",
      "cmp.r4.capi": "K8s RBAC & Admission Policies",
      "cmp.r5.c": "Relationship with Cloud-Barista",
      "cmp.r5.cb": "Multi-Cloud Orchestrator",
      "cmp.r5.tf": "Embedded via MC-Terrarium",
      "cmp.r5.xp": "Complementary (GitOps)",
      "cmp.r5.capi": "Complementary (K8s Lifecycle)",

      "gpu.eyebrow": "MULTI-CLOUD GPU, NEOCLOUD & AIDC FABRIC",
      "gpu.title": "Beat GPU Scarcity: Pool Hyperscalers, Neoclouds & AIDCs Under One Control Plane",
      "gpu.desc":
        "AI workloads rarely fit inside a single cloud's GPU quota. Cloud-Barista unifies NVIDIA & AMD GPU capacity across hyperscalers, regional clouds, federated AI Data Centers (AIDCs), and OpenStack-based Neoclouds with live pricing, cross-cloud VPN, and ready-to-run AI stacks.",
      "gpu.c1.b": "{{gpuSpecs}}+ GPU SKUs",
      "gpu.c1.t": "Cross-Cloud GPU Discovery & Price Arbitrage",
      "gpu.c1.d":
        "Search and rank NVIDIA (AWS, Azure, GCP, Alibaba, IBM, NCP, Tencent, NHN, OpenStack) and AMD (Azure) GPU instances by GPU model, VRAM, region, and hourly price, bypassing single-cloud stockouts and quota walls in one query.",
      "gpu.c2.b": "OpenStack & AIDC",
      "gpu.c2.t": "Bridge for Neoclouds, Federated AIDCs & Sovereign AI Clouds",
      "gpu.c2.d":
        "Many specialized GPU Neoclouds, regional AI Data Centers (AIDCs), and sovereign clouds run on OpenStack. Register any OpenStack endpoint dynamically at runtime and pool distributed AI clusters alongside AWS, Azure, and GCP through one API.",
      "gpu.c3.b": "Autopilot & Golden Images",
      "gpu.c3.t": "Autopilot Provision & Cloud-Agnostic Image Builder",
      "gpu.c3.d":
        "Beat GPU InsufficientInstanceCapacity errors (20+ retries on a single AZ) with Autopilot Provision (declarative spread & review-first), and build reusable CUDA/ROCm golden images across clouds via buildAgnosticImage.",
      "gpu.c4.b": "AI Agents & MCP",
      "gpu.c4.t": "Autonomous Agentic AI, Hermes Agent PoC & FinOps MCP",
      "gpu.c4.d":
        "Run reproducible multi-cloud Hermes Agent sandboxes, KServe + vLLM/Ollama serving, and Federated MCP (agentgateway) across clouds under 3-tier FinOps guardrails ($10/h create · $50/h concurrent · $100/h daily + HITL).",
      "gpu.link.hermes": "Hermes Agent Multi-Cloud PoC ↗",
      "gpu.link.llm": "Multi-Cloud LLM Serving Guide ↗",
      "gpu.link.kserve": "KServe & GPU Sharing Guide ↗",
      "gpu.link.os": "OpenStack / Neocloud Support Guide ↗",
      "gpu.link.alluc": "All {{useCaseDocs}} Use Case Guides →",

      "cov.eyebrow": "MULTI-CLOUD RESOURCE COVERAGE MATRIX",
      "cov.title": "Transparent Resource & Development Status Across {{cspCount}} CSPs",
      "cov.desc":
        "Full 14-resource × {{cspCount}}-CSP matrix spanning CPU/GPU compute, networking, VPN, storage, Kubernetes, and managed RDBMS, with honest engineering maturity levels (YES, Partial, WIP, TBD, NA).",
      "cov.f.all": "All 14 Resources",
      "cov.f.compute": "Compute & GPU (3)",
      "cov.f.network": "Network, VPN & DNS (6)",
      "cov.f.storage": "Storage (2)",
      "cov.f.platform": "Kubernetes & RDBMS (3)",
      "cov.note": "Aligned with CB-Tumblebug README Support Matrix",
      "cov.h.res": "Resource Type",
      "cov.leg.yes": "Supported",
      "cov.leg.partial": "Subset / Region-dependent",
      "cov.leg.wip": "Work in Progress",
      "cov.leg.tbd": "Planned / Under Evaluation",
      "cov.leg.na": "Not Applicable / Unsupported by CSP",
      "cov.dev.label": "Development Status & Reference Note:",
      "cov.dev.text":
        "Pre-1.0 active development ({{tbVersion}}). Matrix is for reference only and regularly updated as CSP drivers and OpenTofu modules evolve. Managed Kubernetes support is actively progressing with limited features (VM-based Kubernetes works on all {{cspCount}} CSPs).",
      "cov.dev.sheet": "Live Support Matrix Sheet ↗",

      "qs.eyebrow": "DEVELOPER EXPERIENCE",
      "qs.title": "From Zero to Multi-Cloud in Minutes",
      "qs.desc":
        "Launch the full Cloud-Barista control plane on Kubernetes, provision multi-cloud VMs/K8s via REST or 1-click templates, or connect your AI agent through MCP.",
      "qs.t.k8s": "1. Kubernetes / Helm",
      "qs.t.api": "2. Multi-CSP REST API",
      "qs.t.tpl": "3. 1-Click Templates",
      "qs.t.mcp": "4. AI Agent (MCP)",
      "qs.copy": "Copy",

      "docs.eyebrow": "ENGINEERING DOCUMENTATION HUB",
      "docs.title": "Deep Feature Guides, Use Cases, Benchmarks & Architecture",
      "docs.desc":
        "Every capability is backed by bilingual English/Korean feature guides, multi-cloud use cases, and reproducible test reports directly inside the repository. Switching EN/KR automatically routes documentation links to the matching language.",
      "docs.tab.feat": "Feature Guides ({{featureDocs}})",
      "docs.tab.usecases": "Use Case Guides ({{useCaseDocs}})",
      "docs.tab.test": "Multi-Cloud Testing ({{testDocs}})",
      "docs.tab.design": "Architecture & Deploy ({{designDocs}})",
      "docs.swagger": "Live Swagger UI ↗",
      "docs.browse": "Browse All Docs on GitHub →",

      "rec.eyebrow": "GLOBAL RECOGNITION & TRACK RECORD",
      "rec.title": "{{years}}+ Years of Open Engineering & Global Conference Talks",
      "rec.desc":
        "Continuously developed in the open since June 2019 ({{combinedCommits}}+ combined commits, 14 codenamed releases, and 12 semi-annual open conferences), Cloud-Barista shares real-world multi-cloud, Kubernetes, and MCP architecture lessons on global open-source stages.",

      "talk1.badge": "Linux Foundation · Live Demo",
      "talk1.title": "Clouds on Clouds: OpenStack and Kubernetes With Cloud-Barista",
      "talk1.speaker": "Ph.D. Seokho Son · ETRI Special Fellow & CNCF Ambassador",
      "talk1.desc":
        "Demonstrated a live 7-step nested cloud architecture: provisioning a Public Cloud Bare-Metal VM, deploying OpenStack via a single API call, registering the live OpenStack cloud back into Cloud-Barista at runtime, launching 3 OpenStack VMs, and bootstrapping Kubernetes + Headlamp + Open WebUI through a Bastion hop.",
      "talk1.h1.t": "3-Layer Abstraction",
      "talk1.h1.d": "OpenStack (VM) → K8s (Pod) → Cloud-Barista (Multi-Cloud)",
      "talk1.h2.t": "Runtime Cloud Registration",
      "talk1.h2.d": "Dynamically onboard newly created OpenStack into CB-TB",
      "talk1.link": "Read Nested Cloud Use Case Guide →",

      "talk2.badge": "AI Infra · 6 Production Patterns",
      "talk2.title": "Building and Taming an MCP Server for Multi-Cloud Vibe Computing",
      "talk2.speaker": "Ph.D. Seokho Son · ETRI Special Fellow & CNCF Ambassador",
      "talk2.desc":
        "Showcased a live multi-cloud GPU farm (4× NVIDIA L4 on AWS + 4× L4 on GCP + Open WebUI on Azure) deployed through MCP, detailing six production engineering guardrails that make AI-driven cloud provisioning safe and repeatable.",
      "talk2.h1.t": "FinOps & Token Economy",
      "talk2.h1.d": "$10/h server cost cap; 88→{{mcpTools}} tools; summary-by-default",
      "talk2.h2.t": "Zero-Trust & Replayability",
      "talk2.h2.d": "agentgateway.dev, RSA key redaction & etcd mutation log",
      "talk2.link": "Explore MCP Server Architecture →",

      "tl.1.t": "Project Launch",
      "tl.1.d": "First commits in CB-Tumblebug (Jun 2019) & CB-Spider (Sep 2019) under Apache-2.0. Initial v0.1 Americano release.",
      "tl.2.t": "Coffee Releases (v0.2–v0.7)",
      "tl.2.d": "Cappuccino, Espresso, Café Mocha, Affogato, Café Latte & Cortado. Core multi-cloud VM, NLB, and remote command engines matured.",
      "tl.3.t": "Tea Releases & 10 CSPs (v0.8–v0.13)",
      "tl.3.d": "Chamomile through Hibiscus. Expanded to 10 CSPs, Managed K8s, OpenTofu/MC-Terrarium, CB-MapUI, CM-Beetle & live price/spec catalog.",
      "tl.4.t": "10k-VM Scale, AIDC & AI-Native",
      "tl.4.d": "10,000-VM lifecycle architecture, Object Storage & K8s CSI, OTel/ntfy observability, Federated AIDC/GPU & hardened MCP server.",

      "cmap.eyebrow": "CAPABILITY MAP",
      "cmap.title": "Multi-Cloud Infra, Layer by Layer",
      "cmap.desc":
        "Through one API, CB-Tumblebug builds what a service needs across clouds: base network resources, VM and GPU nodes, Kubernetes clusters, load balancing and DNS, and managed storage and databases. Pick a scenario or click a block to see how each part is provided and where it is available.",
      "cmap.clickhint": "Click any block for details →",

      "adp.eyebrow": "ADOPTION & JOINT R&D",
      "adp.title": "Adopters and R&D Collaborators",
      "adp.desc":
        "Organizations that have applied CB-Tumblebug to their own platforms, services, or use cases, and organizations that have taken part in its joint research and development.",
      "adp.group.adopters": "Adopters",
      "adp.group.collab": "R&D Collaborators",
      "adp.cta.text":
        "Using CB-Tumblebug in production, research, or your own platform? Add your organization to the adopters list.",
      "adp.cta.btn": "Add Your Organization →",

      "foot.sub": "Open Multi-Cloud Community",
      "foot.desc":
        "Open-source multi-cloud infrastructure framework (CB-Tumblebug & CB-Spider) licensed under Apache-2.0. Built in the open since 2019.",
      "foot.c1": "Core & Ecosystem",
      "foot.c2": "Documentation & API",
      "foot.c3": "CB-Tumblebug Channels",
      "foot.d0": "Live Swagger / OpenAPI UI",
      "foot.d1": "Feature Guides",
      "foot.d_uc": "Use Case Guides ({{useCaseDocs}})",
      "foot.d2": "Multi-Cloud Benchmarks",
      "foot.d3": "MCP Server Guide",
      "foot.d4": "Releases ({{tbVersion}})",
      "foot.parent": "Parent Community Mailing List"
    },

    ko: {
      "nav.demos": "유스케이스",
      "nav.arch": "아키텍처",
      "nav.catalog": "에셋 카탈로그",
      "nav.cn": "생태계",
      "nav.coverage": "제공 기능",
      "nav.docs": "기술 문서",
      "nav.adopters": "활용 기관",

      "hero.badge": "2019년부터 오픈소스 개발 · Apache-2.0 · 릴리스 {{tbVersion}}",
      "hero.title1": "통합 멀티클라우드",
      "hero.title2": "인프라",
      "hero.title3": "오케스트레이션",
      "hero.desc":
        "Cloud-Barista는 CB-Tumblebug(멀티클라우드 인프라 오케스트레이터·실시간 에셋 카탈로그·MCP 서버), CB-Spider(범용 클라우드 드라이버), OpenTofu를 결합해 {{cspCount}}개 이상의 글로벌·국내 CSP 및 OpenStack 클라우드의 이기종 IaaS(컴퓨트·GPU·네트워크·스토리지·관리형 플랫폼)를 단일 API로 프로비저닝하고 운영합니다.",
      "hero.cta.start": "5분 만에 시작하기",
      "hero.cta.arch": "아키텍처 살펴보기",
      "hero.p.gpu": "AI GPU 팜",
      "hero.p.scale": "10k 글로벌 인프라",
      "hero.p.hybrid": "하이브리드 · OpenStack",

      "metric.csps": "글로벌·국내 CSP 및 프라이빗 OpenStack",
      "metric.catalog": "검증된 VM 스펙·이미지 ({{gpuSpecs}} GPU · {{pricedPct}}% 요금 포함)",
      "metric.scale": "지원 클라우드 리전 및 10,000 VM 전주기 검증 완료",
      "metric.longevity": "누적 통합 커밋 및 {{combinedTags}}+ 릴리스 (2019년 6월~)",
      "metric.apis": "OpenAPI REST 엔드포인트 및 프로덕션 검증 MCP 도구",

      "demo.eyebrow": "주요 유스케이스",
      "demo.title": "주요 멀티클라우드 유스케이스 살펴보기",
      "demo.desc":
        "대표 멀티클라우드 유스케이스의 동작 화면을 단계별로 정리했습니다. 원하는 단계를 클릭하거나 0.5배속·전체화면으로 살펴볼 수 있습니다.",
      "demo.t1.t": "멀티클라우드 LLM 배포",
      "demo.t1.s": "7단계 · make init → AWS + GCP + Azure",
      "demo.t2.t": "MCP AI 기반 GPU 팜",
      "demo.t2.s": "6단계 · Claude Code → 8× L4 + WebUI",
      "demo.t3.t": "10,372 VM 글로벌 스케일",
      "demo.t3.s": "5단계 · 9+ CSP · 145 NodeGroups",
      "demo.t4.t": "Clouds on Clouds (OSS '26)",
      "demo.t4.s": "7단계 · 베어메탈 → OpenStack → K8s",
      "demo.t5.t": "K8s + KServe & AI MCP",
      "demo.t5.s": "7단계 · IaaS → K8s/OTel → KServe → MCP",
      "demo.zoom": "⛶ 전체화면",

      "arch.eyebrow": "인터랙티브 KUBERNETES 아키텍처 (make k-up)",
      "arch.title": "단일 게이트웨이 · AI MCP 거버넌스 · 3-Path 멀티클라우드 실행",
      "arch.desc":
        "상단의 색상별 데이터 흐름 필터를 선택하거나 아래 Kubernetes Pod·저장소·클라우드 채널을 클릭해, CB-Tumblebug가 Direct SDK·CB-Spider·MC-Terrarium(OpenTofu)으로 {{cspCount}}개 CSP를 어떻게 오케스트레이션하는지 살펴보세요.",
      "arch.flow.all": "전체 흐름",
      "arch.flow.rest": "인그레스 / REST",
      "arch.flow.mcp": "MCP (JWT)",
      "arch.flow.direct": "Direct SDK",
      "arch.flow.secret": "시크릿",
      "arch.clickhint": "각 노드를 클릭해 설계 의도 확인 →",

      "scale.eyebrow": "검증된 안정성 · 초대규모 라이프사이클 테스트",
      "scale.title": "Kubernetes 환경에서 10개 CSP · 146개 리전 · 10,456 VM 전주기 검증 완료",
      "scale.badge": "Pod 재시작 0회 · OOM 0건 · 고아 자원 0개",
      "scale.k1": "10개 CSP · 146개 리전 정상 구동(99.60%) · 공용 VPC/SG/SSH 키 438/438 생성 완료",
      "scale.k2": "10,456노드 상태 조회 중앙값 (인메모리 상태 저장소로 접속 정보 조회 152배+ 가속)",
      "scale.k3": "이원화 ntfy(한국 :443 · 중국 :9443, 인바운드 포트 불필요) + 1/8 크기 otelcol-tb 미러 및 OTel/Loki/Grafana",
      "scale.k4": "43분 45초 8단계 전주기 수행 중 TB 안정 메모리 유지 (SP 63–385 MiB, etcd 380–1,427 MiB)",
      "scale.foot":
        "일괄 중지 184초 · 일괄 재개 184초(공인 IP 갱신 지연 +0.0초) · 100% 일괄 종료 271초 · Direct CSP SDK 배치 스위핑 및 #2461 아키텍처 기반 공용 자원 438/438 단일 패스 정리 완료.",
      "scale.link.rep": "10k VM 테스트 리포트 ↗",
      "scale.link.arch": "대규모 아키텍처 가이드 ↗",

      "cat.eyebrow": "단일 명령 에셋 인텔리전스 (make init)",
      "cat.title": "실시간 멀티클라우드 스펙·GPU·이미지·요금 데이터 탐색",
      "cat.desc":
        "make init 또는 make k-init을 실행하면 {{cspCount}}개 CSP의 정규화된 프로덕션급 카탈로그가 PostgreSQL에 자동 적재되어, 수 주가 걸리던 수동 SKU·AMI·요금·지연시간 조사 작업을 없애줍니다.",
      "cat.k1": "정규화 VM 스펙 ({{pricedPct}}% 요금 포함 · ARM64 {{arm64Specs}})",
      "cat.k2": "GPU 스펙 (NVIDIA H100/A100/L4/T4 및 AMD)",
      "cat.k3": "OS 이미지 (GPU 지원 90,954 · 주요 기본 이미지 11,258)",
      "cat.k4": "리전 간 지연시간 페어 (크로스클라우드 RTT)",
      "cat.v.csp": "1. CSP별 스펙·GPU 분포",
      "cat.v.gpu": "2. GPU 모델 & 요금",
      "cat.v.price": "3. 크로스클라우드 가격 비교",
      "cat.v.images": "4. OS 이미지 & 지연시간",

      "cn.eyebrow": "생태계에서의 위치",
      "cn.title": "인프라 스택에서의 위치와 역할",
      "cn.desc":
        "Cloud-Barista는 개별 클라우드 위에 멀티클라우드 계층을 더합니다. OpenTofu, Crossplane, Cluster API 같은 도구를 대체하기보다 함께 쓰이도록 설계했습니다.",
      "cn.abs1.step": "01 · 서버 계층",
      "cn.abs1.arrow": "서버 추상화 → VM 제공",
      "cn.abs1.desc": "베어메탈 물리 하드웨어를 프라이빗 클라우드의 컴퓨트·스토리지·네트워크 풀로 전환합니다.",
      "cn.abs2.step": "02 · 노드 계층",
      "cn.abs2.arrow": "노드 추상화 → Pod 제공",
      "cn.abs2.desc": "컴퓨트 노드 전반에 걸쳐 컨테이너 워크로드를 스케줄링하고 자가 치유합니다.",
      "cn.abs3.step": "03 · 멀티클라우드 계층",
      "cn.abs3.arrow": "클라우드 추상화 → 멀티클라우드 인프라 제공",
      "cn.abs3.desc":
        "{{cspCount}}개 이상의 퍼블릭·프라이빗 클라우드를 통합해 Kubernetes, VM, GPU, 중첩 클라우드를 단일 API로 어디서나 배포합니다.",



      "cmp.col.cap": "설계 초점",
      "cmp.r1.c": "핵심 영역",
      "cmp.r1.cb": "통합 멀티클라우드 IaaS",
      "cmp.r1.tf": "범용 선언형 IaC (최대 CSP 리소스)",
      "cmp.r1.xp": "K8s 네이티브 컨트롤 플레인",
      "cmp.r1.capi": "선언형 K8s 클러스터 수명주기",
      "cmp.r2.c": "멀티클라우드 추상화",
      "cmp.r2.cb": "내장 정규화 API ({{cspCount}}+ CSP)",
      "cmp.r2.tf": "CSP별 스키마 + 모듈",
      "cmp.r2.xp": "맞춤형 XRD · Composition",
      "cmp.r2.capi": "K8s 클러스터 · 머신 CRD",
      "cmp.r3.c": "실시간 스펙·GPU·요금 카탈로그",
      "cmp.r3.cb": "기본 내장 ({{specsShort}} 스펙 · {{imagesShort}} 이미지)",
      "cmp.r3.tf": "외부 도구 연계 (Infracost 등)",
      "cmp.r3.xp": "외부 도구 · 커스텀 프로바이더",
      "cmp.r3.capi": "범위 외 (K8s 노드 집중)",
      "cmp.r4.c": "AI 에이전트(MCP) · 비용 통제",
      "cmp.r4.cb": "기본 내장 ({{mcpTools}} 도구 · 비용 상한)",
      "cmp.r4.tf": "외부 조합 (MCP · OPA · Infracost)",
      "cmp.r4.xp": "외부 조합 (K8s RBAC · Kyverno)",
      "cmp.r4.capi": "K8s RBAC · Admission 정책",
      "cmp.r5.c": "Cloud-Barista와의 관계",
      "cmp.r5.cb": "멀티클라우드 오케스트레이터",
      "cmp.r5.tf": "MC-Terrarium으로 내장 연동",
      "cmp.r5.xp": "상호 보완 (GitOps)",
      "cmp.r5.capi": "상호 보완 (K8s 수명주기)",

      "gpu.eyebrow": "멀티클라우드 GPU · 네오클라우드 · AIDC 패브릭",
      "gpu.title": "GPU 수급 제약 극복: 하이퍼스케일러·네오클라우드·분산 AIDC를 단일 제어 평면으로 통합",
      "gpu.desc":
        "AI 워크로드는 단일 클라우드의 GPU 쿼터만으로 감당하기 어렵습니다. Cloud-Barista는 하이퍼스케일러, 권역별 클라우드, 분산 AI 데이터센터(AIDC), OpenStack 기반 네오클라우드의 NVIDIA·AMD GPU 자원을 실시간 요금·크로스클라우드 VPN·AI 스택과 함께 통합합니다.",
      "gpu.c1.b": "{{gpuSpecs}}+ GPU SKU",
      "gpu.c1.t": "크로스클라우드 GPU 탐색 및 가격 최적화",
      "gpu.c1.d":
        "AWS·Azure·GCP·Alibaba·IBM·NCP·Tencent·NHN·OpenStack의 NVIDIA GPU와 Azure AMD GPU 인스턴스를 모델·VRAM·리전·시간당 요금 기준으로 한 번에 검색·비교해, 단일 클라우드의 재고 부족과 쿼터 제약을 해소합니다.",
      "gpu.c2.b": "OpenStack & AIDC",
      "gpu.c2.t": "네오클라우드·분산 AIDC 및 소버린 AI 클라우드 연동",
      "gpu.c2.d":
        "다수의 GPU 특화 네오클라우드, 권역별 AI 데이터센터(AIDC), 소버린 클라우드는 OpenStack 기반으로 운영됩니다. 어떤 OpenStack 엔드포인트든 런타임에 동적 등록해 AWS·Azure·GCP와 동일한 API로 분산 AI 클러스터를 통합 운영할 수 있습니다.",
      "gpu.c3.b": "Autopilot & 골든 이미지",
      "gpu.c3.t": "Autopilot 프로비저닝 & 클라우드 중립 이미지 빌더",
      "gpu.c3.d":
        "단일 가용 영역에서 20회 이상 재시도가 발생하는 GPU 용량 부족(InsufficientInstanceCapacity) 오류를 선언형 분산 배치·사전 검증(Autopilot Provision)으로 해소하고, buildAgnosticImage로 멀티클라우드에서 재사용 가능한 CUDA/ROCm 골든 이미지를 빌드합니다.",
      "gpu.c4.b": "AI 에이전트 & MCP",
      "gpu.c4.t": "자율 에이전틱 AI, Hermes Agent PoC & FinOps MCP",
      "gpu.c4.d":
        "3단계 FinOps 가드레일(생성당 $10/h · 동시 실행 $50/h · 일일 $100/h + 관리자 승인 HITL) 하에서 재현 가능한 멀티클라우드 Hermes Agent 샌드박스, KServe·vLLM/Ollama 서빙, 연합 MCP(agentgateway)를 배포·운영합니다.",
      "gpu.link.hermes": "Hermes Agent 멀티클라우드 PoC ↗",
      "gpu.link.llm": "멀티클라우드 LLM 서빙 가이드 ↗",
      "gpu.link.kserve": "KServe · GPU 공유 가이드 ↗",
      "gpu.link.os": "OpenStack / 네오클라우드 연동 가이드 ↗",
      "gpu.link.alluc": "전체 {{useCaseDocs}}종 유스케이스 가이드 →",

      "cov.eyebrow": "멀티클라우드 리소스 지원 매트릭스",
      "cov.title": "{{cspCount}}개 CSP별 14종 리소스 지원 및 개발 현황",
      "cov.desc":
        "CPU/GPU 컴퓨트, 네트워크·VPN·DNS, 스토리지, Kubernetes, 관리형 RDBMS에 걸친 14종 리소스 × {{cspCount}}개 CSP의 실제 성숙도(YES, Partial, WIP, TBD, NA)를 투명하게 공개합니다.",
      "cov.f.all": "전체 14종 리소스",
      "cov.f.compute": "컴퓨트 & GPU (3)",
      "cov.f.network": "네트워크·VPN·DNS (6)",
      "cov.f.storage": "스토리지 (2)",
      "cov.f.platform": "Kubernetes & RDBMS (3)",
      "cov.note": "CB-Tumblebug README 공식 지원 매트릭스 기준",
      "cov.h.res": "리소스 유형",
      "cov.leg.yes": "정식 지원",
      "cov.leg.partial": "부분 지원 (리전·기능 의존)",
      "cov.leg.wip": "개발 진행 중 (WIP)",
      "cov.leg.tbd": "검토·추진 예정 (TBD)",
      "cov.leg.na": "해당 없음 / CSP 미지원 (NA)",
      "cov.dev.label": "개발 현황 및 참고 안내:",
      "cov.dev.text":
        "현재 v1.0 이전의 활발한 개발 단계({{tbVersion}})입니다. 본 매트릭스는 참고용이며 CSP 드라이버와 OpenTofu 모듈 고도화에 따라 수시로 업데이트됩니다. 관리형 Kubernetes는 제한된 기능을 중심으로 지속 확장 중이며, VM 기반 Kubernetes는 전체 {{cspCount}}개 CSP에서 동작합니다.",
      "cov.dev.sheet": "실시간 지원 현황 시트 보기 ↗",

      "qs.eyebrow": "개발자 경험 (빠른 시작)",
      "qs.title": "몇 분 만에 시작하는 멀티클라우드 운영",
      "qs.desc":
        "Kubernetes에 Cloud-Barista 컨트롤 플레인을 배포하고, REST API·원클릭 템플릿·AI 에이전트(MCP)로 멀티클라우드 VM과 Kubernetes를 즉시 프로비저닝해 보세요.",
      "qs.t.k8s": "1. Kubernetes / Helm",
      "qs.t.api": "2. 멀티CSP REST API",
      "qs.t.tpl": "3. 원클릭 템플릿",
      "qs.t.mcp": "4. AI 에이전트 (MCP)",
      "qs.copy": "복사",

      "docs.eyebrow": "엔지니어링 기술 문서 허브",
      "docs.title": "상세 기능 가이드, 유스케이스, 벤치마크 및 아키텍처 문서",
      "docs.desc":
        "모든 주요 기능은 저장소 내 영문·국문 기능 가이드, 멀티클라우드 유스케이스, 재현 가능한 테스트 리포트로 뒷받침됩니다. 상단 EN/KR 전환 시 문서 링크도 해당 언어로 자동 연결됩니다.",
      "docs.tab.feat": "기능 가이드 ({{featureDocs}})",
      "docs.tab.usecases": "유스케이스 가이드 ({{useCaseDocs}})",
      "docs.tab.test": "멀티클라우드 테스트 ({{testDocs}})",
      "docs.tab.design": "아키텍처 및 배포 ({{designDocs}})",
      "docs.swagger": "라이브 Swagger UI ↗",
      "docs.browse": "GitHub에서 전체 문서 보기 →",

      "rec.eyebrow": "글로벌 발표 및 개발 이력",
      "rec.title": "{{years}}년 이상의 오픈소스 엔지니어링과 글로벌 컨퍼런스 발표",
      "rec.desc":
        "2019년 6월부터 공개적으로 지속 개발되어 온 Cloud-Barista(통합 커밋 {{combinedCommits}}+, 14회 코드네임 릴리스, 12회 반기 오픈 컨퍼런스)는 글로벌 오픈소스 무대에서 실전 멀티클라우드·Kubernetes·MCP 아키텍처 경험을 공유하고 있습니다.",

      "talk1.badge": "Linux Foundation · 라이브 데모",
      "talk1.title": "Clouds on Clouds: OpenStack and Kubernetes With Cloud-Barista",
      "talk1.speaker": "손석호 박사 · ETRI 전문위원 & CNCF Ambassador",
      "talk1.desc":
        "퍼블릭 클라우드 베어메탈 VM 생성 → 단일 API 호출로 OpenStack 배포 → 구축된 OpenStack을 Cloud-Barista에 런타임 동적 등록 → OpenStack VM 3대 생성 → Bastion 경유 Kubernetes + Headlamp + Open WebUI 부트스트랩까지 7단계 중첩 클라우드를 라이브 시연했습니다.",
      "talk1.h1.t": "3계층 추상화",
      "talk1.h1.d": "OpenStack (VM) → K8s (Pod) → Cloud-Barista (멀티클라우드)",
      "talk1.h2.t": "런타임 클라우드 동적 등록",
      "talk1.h2.d": "신규 구축한 OpenStack을 CB-TB에 실시간으로 즉시 편입",
      "talk1.link": "중첩 클라우드 유스케이스 가이드 보기 →",

      "talk2.badge": "AI 인프라 · 6대 프로덕션 패턴",
      "talk2.title": "Building and Taming an MCP Server for Multi-Cloud Vibe Computing",
      "talk2.speaker": "손석호 박사 · ETRI 전문위원 & CNCF Ambassador",
      "talk2.desc":
        "MCP를 통해 멀티클라우드 GPU 팜(AWS NVIDIA L4 4대 + GCP L4 4대 + Azure Open WebUI)을 라이브로 배포하고, AI 기반 클라우드 프로비저닝을 안전하고 재현 가능하게 만드는 6가지 프로덕션 엔지니어링 가드레일을 발표했습니다.",
      "talk2.h1.t": "FinOps & 토큰 최적화",
      "talk2.h1.d": "서버 비용 상한 $10/h · 도구 88→{{mcpTools}}개 축소 · 요약 응답 기본 적용",
      "talk2.h2.t": "제로트러스트 & 재현성",
      "talk2.h2.d": "agentgateway.dev · RSA 키 마스킹 · etcd 변경 저널링",
      "talk2.link": "MCP 서버 아키텍처 살펴보기 →",

      "tl.1.t": "프로젝트 출범",
      "tl.1.d": "Apache-2.0 라이선스로 CB-Tumblebug(2019년 6월) · CB-Spider(2019년 9월) 첫 커밋. 초기 v0.1 Americano 릴리스.",
      "tl.2.t": "커피 릴리스 (v0.2–v0.7)",
      "tl.2.d": "Cappuccino, Espresso, Café Mocha, Affogato, Café Latte, Cortado 릴리스. 핵심 멀티클라우드 VM·NLB·원격 명령 실행 엔진 고도화.",
      "tl.3.t": "티 릴리스 & 10개 CSP (v0.8–v0.13)",
      "tl.3.d": "Chamomile부터 Hibiscus까지. 10개 CSP 확대, 관리형 K8s, OpenTofu/MC-Terrarium, CB-MapUI, CM-Beetle 및 실시간 스펙·요금 카탈로그 구축.",
      "tl.4.t": "10k VM 스케일 · AIDC · AI 네이티브",
      "tl.4.d": "10,000 VM 라이프사이클 아키텍처, Object Storage 및 K8s CSI, OTel/ntfy 관측성, 분산 AIDC/GPU 및 프로덕션 MCP 서버 구현.",

      "cmap.eyebrow": "기능 구성도",
      "cmap.title": "층별로 보는 멀티클라우드 인프라",
      "cmap.desc":
        "CB-Tumblebug은 단일 API로 여러 클라우드에 서비스에 필요한 구성을 만듭니다. 기반 네트워크 자원, VM·GPU 노드, Kubernetes 클러스터, 로드밸런싱과 DNS, 관리형 스토리지와 데이터베이스까지 포함합니다. 시나리오를 고르거나 블록을 누르면 제공 방식과 지원 현황을 볼 수 있습니다.",
      "cmap.clickhint": "블록을 누르면 상세 설명이 나옵니다 →",

      "adp.eyebrow": "활용 및 공동 연구",
      "adp.title": "활용 기관 및 공동 연구 기관",
      "adp.desc":
        "CB-Tumblebug을 자사 플랫폼, 서비스, 활용 사례에 적용한 기관과 공동 연구개발에 참여한 기관입니다.",
      "adp.group.adopters": "활용 기관",
      "adp.group.collab": "공동 연구 기관",
      "adp.cta.text":
        "프로덕션, 연구, 자체 플랫폼에서 CB-Tumblebug을 활용하고 계신가요? 활용 기관 목록에 추가해 주세요.",
      "adp.cta.btn": "활용 기관 추가하기 →",

      "foot.sub": "오픈 멀티클라우드 커뮤니티",
      "foot.desc":
        "Apache-2.0 라이선스 기반 오픈소스 멀티클라우드 인프라 프레임워크(CB-Tumblebug & CB-Spider). 2019년부터 공개적으로 개발되고 있습니다.",
      "foot.c1": "코어 & 확장 생태계",
      "foot.c2": "기술 문서 & API",
      "foot.c3": "CB-Tumblebug 채널",
      "foot.d0": "라이브 Swagger / OpenAPI UI",
      "foot.d1": "기능 가이드",
      "foot.d_uc": "유스케이스 가이드 ({{useCaseDocs}})",
      "foot.d2": "멀티클라우드 벤치마크",
      "foot.d3": "MCP 서버 가이드",
      "foot.d4": "릴리스 ({{tbVersion}})",
      "foot.parent": "커뮤니티 메일링 리스트"
    }
  };

  /* =========================================================================
   * 1B. Story-Aligned 30fps Live Demo Clips (25 Steps Across 4 Flagship Demos)
   *     Order: 1. llm (7 steps) → 2. mcp (6 steps) → 3. scale10k (5) → 4. clouds (7)
   * ========================================================================= */
  const DEMO_DATA = {
    llm: {
      title: {
        en: "End-to-End Multi-Cloud GPU & LLM Deployment (7 Steps)",
        ko: "엔드투엔드 멀티클라우드 GPU · LLM 배포 (7단계)"
      },
      desc: {
        en: "Complete end-to-end flow: 1-minute make init → cross-cloud GPU discovery → 4× AWS L4 + 4× GCP L4 + Azure NodeGroups → pre-flight review → 10 nodes live → GPU-only Ollama/8-model deploy → Open WebUI.",
        ko: "1분 make init → 멀티클라우드 GPU 탐색 → AWS L4 4대 + GCP L4 4대 + Azure NodeGroup 구성 → 사전 검증 → 10노드 구동 → GPU 전용 Ollama·8모델 배포 → Open WebUI 채팅까지 전 과정을 담았습니다."
      },
      linkLabel: { en: "Read LLM Serving Use-Case Guide", ko: "LLM 서빙 유스케이스 가이드 보기" },
      linkEn: REPO_TB + "docs/usecase/en/llm-serving.md",
      linkKo: REPO_TB + "docs/usecase/ko/llm-serving.md",
      chapters: [
        {
          img: "media/steps/llm-1.jpg",
          ts: "Step 1/7",
          metric: "10 CSPs · 194 Regions (~1 min)",
          title: { en: "1. 1-Minute make init Catalog Restore", ko: "1. 1분 만에 make init 카탈로그 복원" },
          sub: { en: "Restores 10 CSPs, 194 regions, specs, images, pricing & 22 built-in templates automatically", ko: "10개 CSP, 194개 리전, 스펙·이미지·요금 및 22개 기본 템플릿 자동 복원" }
        },
        {
          img: "media/steps/llm-2.jpg",
          ts: "Step 2/7",
          metric: "H100: AWS $6.88 vs Azure $6.98/h",
          title: { en: "2. Cross-Cloud GPU Spec & Price Discovery", ko: "2. 멀티클라우드 GPU 스펙·요금 비교" },
          sub: { en: "Compare NVIDIA H100 & L4 specs and live hourly costs side-by-side across AWS, Azure, GCP & IBM", ko: "AWS·Azure·GCP·IBM의 NVIDIA H100·L4 스펙과 실시간 시간당 요금 비교" }
        },
        {
          img: "media/steps/llm-3.jpg",
          ts: "Step 3/7",
          metric: "g2-standard-4 · g6.xlarge (24GB)",
          title: { en: "3. Multi-Cloud NodeGroup Configuration", ko: "3. 멀티클라우드 NodeGroup 구성" },
          sub: { en: "Select GCP & AWS NVIDIA L4 (24GB) specs with pre-installed GPU driver images (4 nodes each)", ko: "GPU 드라이버가 사전 설치된 이미지와 함께 GCP·AWS NVIDIA L4(24GB) 각 4노드 선택" }
        },
        {
          img: "media/steps/llm-4.jpg",
          ts: "Step 4/7",
          metric: "Review Ready · $7.88/h",
          title: { en: "4. Pre-Flight Validation & Create Infra", ko: "4. 사전 검증 및 인프라 생성" },
          sub: { en: "Validates AWS 4×L4 + GCP 4×L4 + Azure GUI/O11y availability & cost before provisioning", ko: "프로비저닝 전 AWS 4× L4 + GCP 4× L4 + Azure UI/O11y 가용성과 비용 사전 검증" }
        },
        {
          img: "media/steps/llm-5.jpg",
          ts: "Step 5/7",
          metric: "mc-llm · 10 Nodes Running ($7.96/h)",
          title: { en: "5. Infra Ready: 10 Multi-Cloud Nodes Live", ko: "5. 인프라 준비 완료: 멀티클라우드 10노드 구동" },
          sub: { en: "All 10 nodes across 4 NodeGroups reach Running with Public IPs and SSH access ready", ko: "4개 NodeGroup의 10개 노드 전체가 Running 상태에 도달하고 공인 IP·SSH 접속 준비 완료" }
        },
        {
          img: "media/steps/llm-6.jpg",
          ts: "Step 6/7",
          metric: "GPU-Only Ollama + 8 Models",
          title: { en: "6. Selective GPU Deploy (Ollama & 8 Models)", ko: "6. GPU 노드 선별 배포 (Ollama & 8개 모델)" },
          sub: { en: "Install Ollama/vLLM selectively on GPU nodes via Label Selector & pull 1 distinct LLM per node", ko: "Label Selector로 GPU 노드에만 Ollama/vLLM을 설치하고 노드별 서로 다른 LLM 모델 1종씩 배포" }
        },
        {
          img: "media/steps/llm-7.jpg",
          ts: "Step 7/7",
          metric: "Open WebUI · 8 Multi-Cloud Backends",
          title: { en: "7. Live Open WebUI Serving 8 Multi-Cloud LLMs", ko: "7. Open WebUI에서 8종 멀티클라우드 LLM 서빙" },
          sub: { en: "Azure Open WebUI wired to all 8 AWS/GCP Ollama endpoints for instant multi-model chat", ko: "Azure Open WebUI가 8개 AWS·GCP Ollama 엔드포인트에 연결되어 즉시 멀티 모델 채팅 제공" }
        }
      ]
    },
    mcp: {
      title: {
        en: "MCP Server Automated Multi-Cloud LLM Farm (6 Steps)",
        ko: "MCP 서버 기반 멀티클라우드 LLM 팜 자동화 (6단계)"
      },
      desc: {
        en: "Split-screen Claude Code + CB-MapUI session: inventory query → 9-step plan → FinOps budget gate (HITL) → 9 nodes running → automated firewall & Ollama → end-to-end tool-calling & Arena chat.",
        ko: "Claude Code와 CB-MapUI 분할 화면 시연: 인벤토리 조회 → 9단계 계획 수립 → FinOps 예산 게이트(HITL) → 9노드 구동 → 방화벽·Ollama 자동 배포 → E2E Tool-Calling 검증 및 Arena 채팅까지 이어집니다."
      },
      linkLabel: { en: "Explore MCP Architecture", ko: "MCP 아키텍처 살펴보기" },
      linkEn: REPO_TB + "src/interface/mcp/architecture.md",
      linkKo: REPO_TB + "src/interface/mcp/architecture.md",
      chapters: [
        {
          img: "media/steps/mcp-1.jpg",
          ts: "Step 1/6",
          metric: "10 CSPs · 160 GPU Images",
          title: { en: "1. Natural-Language Prompt & MCP Plan", ko: "1. 자연어 프롬프트 & MCP 실행 계획 수립" },
          sub: { en: "Claude inspects live inventory and builds a 9-step todo list (specs, review, Ollama, DNS, E2E test)", ko: "Claude가 실시간 인벤토리를 조회해 스펙 선정·사전 검토·Ollama·DNS·E2E 테스트까지 9단계 계획 수립" }
        },
        {
          img: "media/steps/mcp-2.jpg",
          ts: "Step 2/6",
          metric: "BUDGET_EXCEEDED → HITL Approved",
          title: { en: "2. FinOps Budget Guard & Out-of-Band Approval", ko: "2. FinOps 예산 가드 & 대역 외 관리자 승인" },
          sub: { en: "create_infra_dynamic blocked by server cap → request_budget_increase → make mcp-budget-approve", ko: "서버 예산 상한으로 create_infra_dynamic 차단 → 증액 요청 → 관리자 승인(make mcp-budget-approve) 후 재개" }
        },
        {
          img: "media/steps/mcp-3.jpg",
          ts: "Step 3/6",
          metric: "llm-gpu-farm Running: 9/9 ($6.99/h)",
          title: { en: "3. 9 Nodes Live Across US & Seoul ($6.99/h)", ko: "3. 미국·서울 9개 노드 구동 완료 ($6.99/h)" },
          sub: { en: "AWS 4×L4 + GCP 4×L4 + Azure WebUI reach Running simultaneously on live CB-MapUI", ko: "AWS 4× L4 + GCP 4× L4 + Azure WebUI 총 9개 노드가 CB-MapUI에서 동시에 Running 상태로 전환" }
        },
        {
          img: "media/steps/mcp-4.jpg",
          ts: "Step 4/6",
          metric: "Firewall + Parallel Ollama (MCP POST)",
          title: { en: "4. Automated Firewall & Parallel Ollama Deploy", ko: "4. 방화벽 자동 개방 & 병렬 Ollama 배포" },
          sub: { en: "add_security_group_rules & cascading MCP POST Success toasts as execute_command_infra runs", ko: "add_security_group_rules 적용 및 execute_command_infra 실행 시 MCP POST 성공 알림과 함께 병렬 배포" }
        },
        {
          img: "media/steps/mcp-5.jpg",
          ts: "Step 5/6",
          metric: "E2E Passed · Tool-Calling Verified",
          title: { en: "5. Automated End-to-End & Tool-Calling Verification", ko: "5. E2E 및 Tool-Calling 자동 검증" },
          sub: { en: "Verifies all 8 Ollama endpoints, live get_weather tool-calling on llama3.1:8b & Route53 DNS", ko: "8개 Ollama 엔드포인트, llama3.1:8b의 get_weather Tool-Calling, Route53 DNS 응답까지 자동 검증" }
        },
        {
          img: "media/steps/mcp-6.jpg",
          ts: "Step 6/6",
          metric: "webui.mc-ai.net · Arena Mode",
          title: { en: "6. Multi-Model Arena Chat on webui.mc-ai.net", ko: "6. webui.mc-ai.net 멀티 모델 Arena 채팅" },
          sub: { en: "Live Open WebUI chatting across 8 distinct models deployed in ~8 minutes at ~$7/h", ko: "약 8분 만에 시간당 ~$7 비용으로 배포된 8개 모델로 실시간 Open WebUI 멀티 모델 채팅" }
        }
      ]
    },
    scale10k: {
      title: {
        en: "10,372-Node Planet-Scale Provisioning (5 Steps)",
        ko: "10,372노드 초거대 글로벌 스케일 프로비저닝 (5단계)"
      },
      desc: {
        en: "Single logical multi-cloud Infra spanning 9+ CSPs, 145 NodeGroups, and 100+ global regions across 6 continents, provisioned, monitored, and cleanly terminated on CB-MapUI.",
        ko: "6대륙 9개+ CSP · 145개 NodeGroup · 100개 이상 글로벌 리전에 걸친 10,372개 VM을 단일 논리 인프라로 생성·모니터링·완전 종료하는 실제 CB-MapUI 시연 영상입니다."
      },
      linkLabel: { en: "Read 10k-VM Test Report", ko: "10k VM 테스트 리포트 보기" },
      linkEn: REPO_TB + "docs/testing/en/06-large-scale-multicloud-vm-lifecycle.md",
      linkKo: REPO_TB + "docs/testing/ko/06-large-scale-multicloud-vm-lifecycle.md",
      chapters: [
        {
          img: "media/steps/scale10k-1.jpg",
          ts: "Step 1/5",
          metric: "145 NodeGroups · 438 Shared",
          title: { en: "1. Preparing 145 Global NodeGroups", ko: "1. 145개 글로벌 NodeGroup 준비" },
          sub: { en: "mc-extream Preparing: 438 shared VPCs, SGs & SSH keys created simultaneously across 6 continents", ko: "mc-extream 준비 단계: 6대륙 전역에 공용 VPC·SG·SSH 키 438개 동시 생성" }
        },
        {
          img: "media/steps/scale10k-2.jpg",
          ts: "Step 2/5",
          metric: "5,550 Running · $38.81/h",
          title: { en: "2. Massive Parallel Ramp-Up (5,550 Running)", ko: "2. 대규모 병렬 생성 진행 (5,550 Running)" },
          sub: { en: "Thousands of VMs booting concurrently across AWS, Azure, GCP, Alibaba, Tencent, IBM, NCP, NHN & KT", ko: "AWS·Azure·GCP·Alibaba·Tencent·IBM·NCP·NHN·KT 전역에서 수천 대의 VM이 동시에 부팅" }
        },
        {
          img: "media/steps/scale10k-3.jpg",
          ts: "Step 3/5",
          metric: "10,371 / 10,414 · $68.21/h",
          title: { en: "3. Peak Planet-Scale: 10,371 VMs Running", ko: "3. 최대 규모 도달: 10,371 VM 동시 Running" },
          sub: { en: "Global green topology polygon with live (500)/(192)/(128) regional clusters and real-time cost", ko: "전 세계 리전별 클러스터(500/192/128)가 글로벌 토폴로지 폴리곤과 실시간 비용으로 표시" }
        },
        {
          img: "media/steps/scale10k-4.jpg",
          ts: "Step 4/5",
          metric: "Bulk Terminating · 9,001 → 0",
          title: { en: "4. High-Speed Bulk Terminate via Direct SDK", ko: "4. Direct SDK 기반 고속 일괄 종료" },
          sub: { en: "Single control command sweeps all 145 NodeGroups concurrently with real-time MapUI tracking", ko: "단일 제어 명령으로 145개 NodeGroup 전체를 동시 정리하며 CB-MapUI에서 실시간 상태 추적" }
        },
        {
          img: "media/steps/scale10k-5.jpg",
          ts: "Step 5/5",
          metric: "Terminated: 10,371 · 0 Orphans",
          title: { en: "5. 100% Clean Teardown (0 Orphans)", ko: "5. 100% 완전 정리 완료 (고아 자원 0개)" },
          sub: { en: "All 10,371 VMs cleanly reach Terminated (R:0/10371) with zero leaked cloud resources", ko: "10,371개 VM 전량 정상 종료(R:0/10371) 및 미삭제 클라우드 고아 자원 0개 달성" }
        }
      ]
    },
    clouds: {
      title: {
        en: "Clouds on Clouds: OpenStack + Kubernetes (7 Steps · OSS '26)",
        ko: "Clouds on Clouds: OpenStack + Kubernetes (7단계 · OSS '26)"
      },
      desc: {
        en: "Complete 7-step nested-cloud demo from Open Source Summit Korea 2026: Bare-Metal VM → OpenStack Horizon → runtime CSP registration → Net topology → kubeadm K8s → Bastion DNAT → live Open WebUI.",
        ko: "Open Source Summit Korea 2026 7단계 시연: 베어메탈 VM → OpenStack Horizon → 런타임 CSP 등록 → 네트워크 토폴로지 → kubeadm K8s → Bastion DNAT → 중첩 K8s 내 Open WebUI 접속까지 전 과정을 보여줍니다."
      },
      linkLabel: { en: "Read Nested Cloud Use-Case Guide", ko: "중첩 클라우드 유스케이스 가이드 보기" },
      linkEn: REPO_TB + "docs/usecase/en/openstack-nested-cloud.md",
      linkKo: REPO_TB + "docs/usecase/ko/openstack-nested-cloud.md",
      chapters: [
        {
          img: "media/steps/clouds-1.jpg",
          ts: "Step 1/7",
          metric: "host-openstack-metal · AWS Bare-Metal",
          title: { en: "1. Provision Public-Cloud Bare-Metal Host", ko: "1. 퍼블릭 클라우드 베어메탈 호스트 생성" },
          sub: { en: "Launch an AWS bare-metal VM (host-openstack-metal) on CB-MapUI to host a nested private cloud", ko: "중첩 프라이빗 클라우드를 호스팅할 AWS 베어메탈 VM(host-openstack-metal)을 CB-MapUI에서 프로비저닝" }
        },
        {
          img: "media/steps/clouds-2.jpg",
          ts: "Step 2/7",
          metric: "OpenStack Horizon · Keystone/Nova/Neutron",
          title: { en: "2. Live Nested OpenStack API & Dashboard", ko: "2. 중첩 OpenStack API & 대시보드 구동 확인" },
          sub: { en: "Single CB-TB command deploys OpenStack; verify Keystone, Nova, Neutron & Glance API endpoints", ko: "단일 CB-TB 명령으로 OpenStack을 배포하고 Keystone·Nova·Neutron·Glance API 엔드포인트 확인" }
        },
        {
          img: "media/steps/clouds-3.jpg",
          ts: "Step 3/7",
          metric: "OPENSTACK-METAL · m1.xlarge",
          title: { en: "3. Runtime CSP Onboarding & Spec Recommender", ko: "3. 런타임 CSP 등록 & 스펙 추천" },
          sub: { en: "Register OPENSTACK-HOST-OPENSTACK-METAL-G1-1 live and select m1.xlarge (8 vCPU · 16 GiB)", ko: "OPENSTACK-HOST-OPENSTACK-METAL-G1-1을 실시간 등록하고 m1.xlarge(8 vCPU · 16 GiB) 스펙 선택" }
        },
        {
          img: "media/steps/clouds-4.jpg",
          ts: "Step 4/7",
          metric: "AWS Bare-Metal ↔ Nested OpenStack Net",
          title: { en: "4. Cross-Layer Network Topology Visualization", ko: "4. 계층 간 네트워크 토폴로지 시각화" },
          sub: { en: "CB-MapUI Net view maps CB-TB Command → AWS Bastion → 3 nested OpenStack VMs (host-k8s)", ko: "CB-MapUI Net 뷰에서 CB-TB → AWS Bastion → 중첩 OpenStack VM 3대(host-k8s) 연결 경로 시각화" }
        },
        {
          img: "media/steps/clouds-5.jpg",
          ts: "Step 5/7",
          metric: "host-k8s Running: 3/3 · K8s v1.35",
          title: { en: "5. Streaming kubeadm Bootstrap on OpenStack VMs", ko: "5. OpenStack VM 3대에 kubeadm 스트리밍 구축" },
          sub: { en: "Bootstrap Kubernetes v1.35 control-plane & workers through Bastion SSH with live log streaming", ko: "Bastion SSH 경유 실시간 로그 스트리밍으로 Kubernetes v1.35 컨트롤 플레인 및 워커 노드 구축" }
        },
        {
          img: "media/steps/clouds-6.jpg",
          ts: "Step 6/7",
          metric: "Label Selector · iptables DNAT",
          title: { en: "6. Automated Bastion Port-Forwarding Connectivity", ko: "6. Bastion 포트포워딩 자동 연결" },
          sub: { en: "Apply iptables DNAT/MASQUERADE on the bare-metal gateway to expose nested K8s NodePorts", ko: "베어메탈 게이트웨이에 iptables DNAT/MASQUERADE를 적용해 중첩 K8s NodePort 외부 개방" }
        },
        {
          img: "media/steps/clouds-7.jpg",
          ts: "Step 7/7",
          metric: "Live Open WebUI (:30080) on Nested K8s",
          title: { en: "7. Live Open WebUI Running on Clouds-on-Clouds", ko: "7. 중첩 클라우드 위 Open WebUI 최종 구동 확인" },
          sub: { en: "End-to-end working AI WebUI on Kubernetes on OpenStack on AWS Bare-Metal", ko: "AWS 베어메탈 → OpenStack → Kubernetes 위에서 정상 동작하는 AI WebUI 최종 확인" }
        }
      ]
    },
    k8sserve: {
      title: {
        en: "IaaS to K8s, KServe LLM Serving & Smart Farm AI MCP (7 Steps)",
        ko: "IaaS 기반 K8s · KServe LLM 서빙 및 스마트팜 AI MCP 제어 (7단계)"
      },
      desc: {
        en: "End-to-end cloud-native AI workflow: provision K8s-ready IaaS via CB-Tumblebug → deploy K8s control plane, workers & OTel tooling via remote commands → deploy KServe & LLM inference → attach MCP servers to register, recommend, and control Smart Farm AI models.",
        ko: "CB-Tumblebug로 K8s용 IaaS 인프라를 생성한 뒤, 원격 명령으로 K8s 컨트롤 플레인·워커·OTel 등 필수 도구를 자동 배포하고, KServe LLM 추론 서비스와 MCP 서버를 올려 AI가 스마트팜 분석 모델을 등록·추천·제어하는 전체 시나리오입니다."
      },
      linkLabel: { en: "Read KServe & GPU Sharing Guide", ko: "KServe · GPU 공유 유스케이스 가이드 보기" },
      linkEn: REPO_TB + "docs/usecase/en/kserve-model-serving.md",
      linkKo: REPO_TB + "docs/usecase/ko/kserve-model-serving.md",
      chapters: [
        {
          img: "media/steps/k8sserve-1.jpg",
          ts: "Step 1/7",
          metric: "5 Nodes Running · 3 NodeGroups",
          title: { en: "1. Provision K8s-Ready IaaS Infrastructure", ko: "1. CB-Tumblebug로 K8s용 IaaS 인프라 생성 및 확인" },
          sub: { en: "Create multi-node IaaS (control-plane + CPU/GPU workers) via CB-Tumblebug and inspect the live network topology", ko: "컨트롤 플레인·CPU/GPU 워커로 구성된 멀티노드 IaaS 인프라를 생성하고 네트워크 구성을 확인" }
        },
        {
          img: "media/steps/k8sserve-2.jpg",
          ts: "Step 2/7",
          metric: "Remote Cmd · K8s + Cilium + OTel",
          title: { en: "2. Automated K8s, CNI & OTel Tooling Deploy", ko: "2. 원격 명령으로 K8s · OTel 등 필수 도구 자동 배포" },
          sub: { en: "Bootstrap Kubernetes control-plane and worker nodes alongside Cilium, GPU support, and OTel observability via remote commands", ko: "원격 명령 실행으로 K8s 컨트롤 플레인·워커 노드와 Cilium, GPU, OTel 관측성 도구를 일괄 설치" }
        },
        {
          img: "media/steps/k8sserve-3.jpg",
          ts: "Step 3/7",
          metric: "K8s v1.35 · 5/5 Ready · 80 vCPU",
          title: { en: "3. Inspect Live Kubernetes Cluster & Resource Map", ko: "3. Kubernetes 클러스터 노드 및 워크로드 토폴로지 확인" },
          sub: { en: "Verify all 5 Kubernetes nodes Ready (80 vCPU, 353 GiB RAM) and live cluster resources in Headlamp", ko: "Headlamp에서 5/5 Ready 노드(80 vCPU · 353 GiB RAM)와 클러스터 워크로드 구성을 실시간 확인" }
        },
        {
          img: "media/steps/k8sserve-4.jpg",
          ts: "Step 4/7",
          metric: "KServe + Qwen3-8B + Open WebUI",
          title: { en: "4. Automated KServe & LLM Inference Serving", ko: "4. K8s 위 KServe 및 LLM 추론 서비스 자동 배포" },
          sub: { en: "Deploy KServe controllers, Model Registry, and Qwen3-8B LLM inference service connected to live Open WebUI", ko: "KServe 컨트롤러, 모델 레지스트리, Qwen3-8B LLM 추론 서비스를 자동 배포하고 Open WebUI에서 실시간 추론 확인" }
        },
        {
          img: "media/steps/k8sserve-5.jpg",
          ts: "Step 5/7",
          metric: "Cilium Hubble · Live L7 Service Map",
          title: { en: "5. Live Inference Traffic & Service Observability", ko: "5. Cilium Hubble 기반 실시간 추론 트래픽 관측" },
          sub: { en: "Trace live service-to-service traffic across Open WebUI, LLM predictors, and KServe inference endpoints", ko: "Open WebUI와 KServe LLM·모델 예측기 간의 실시간 L7 서비스 호출 흐름을 Hubble 서비스 맵으로 확인" }
        },
        {
          img: "media/steps/k8sserve-6.jpg",
          ts: "Step 6/7",
          metric: "MCP Live Sync · Smart Farm Models",
          title: { en: "6. Deploy MCP & Register Smart Farm AI Models", ko: "6. MCP 서버 탑재 및 스마트팜 분석 모델 등록" },
          sub: { en: "Attach MCP servers on K8s so an AI assistant uploads and registers Smart Farm models (crop ripeness & disease) with live registry updates", ko: "K8s에 MCP 서버를 탑재해 AI가 토마토 숙성도·사과 병충해 등 스마트팜 분석 모델을 레지스트리에 실시간 등록" }
        },
        {
          img: "media/steps/k8sserve-7.jpg",
          ts: "Step 7/7",
          metric: "MCP → KServe InferenceService Ready",
          title: { en: "7. AI-Driven Model Recommendation & KServe Control", ko: "7. MCP 기반 스마트팜 모델 추천 및 KServe 서빙 제어" },
          sub: { en: "AI queries MCP tools to recommend serving specs and verify live Ready KServe InferenceServices on the cluster", ko: "AI가 MCP 도구로 최적 서빙 구성을 추천하고 클러스터 내 Ready 상태의 KServe InferenceService를 직접 조회·제어" }
        }
      ]
    }
  };

  /* =========================================================================
   * 2. Interactive Kubernetes & 3-Path CSP Architecture Inspector Data
   * ========================================================================= */
  const ARCH_NODES = {
    gateway: {
      eyebrow: { en: "K8S INGRESS · HELM GATEWAY API", ko: "K8S 인그레스 · HELM GATEWAY API" },
      title: { en: "Envoy Gateway (:80/:443) & CB-MapUI (:1324)", ko: "Envoy Gateway (:80/:443) & CB-MapUI (:1324)" },
      why: {
        en: "Replaces ad-hoc reverse proxies with standard Kubernetes Gateway API (HTTPRoute + Client/BackendTrafficPolicy), exposing REST API, MapUI, and MCP through one TLS-ready edge.",
        ko: "개별 리버스 프록시 대신 표준 Kubernetes Gateway API(HTTPRoute·Client/BackendTrafficPolicy)를 채택해 REST API, MapUI, MCP를 단일 TLS 엣지로 노출합니다."
      },
      desc: {
        en: "Routes external HTTPS/HTTP traffic cleanly to cb-tumblebug (:1323), cb-mapui (:1324), and agentgateway (:3000), backed by 384 OpenAPI endpoints and a visual global map console.",
        ko: "외부 HTTPS/HTTP 요청을 cb-tumblebug(:1323), cb-mapui(:1324), agentgateway(:3000)로 분리 라우팅하며 384개 OpenAPI와 멀티클라우드 맵 콘솔을 제공합니다."
      },
      bullets: {
        en: [
          "Helm resources: Gateway (cb-tumblebug-gateway), HTTPRoutes (cb-tumblebug-api, cb-mapui, cb-mcp)",
          "{{openapiOps}} standardized OpenAPI endpoints with live Swagger UI & 1-click infra templates",
          "CB-MapUI interactive map console with live async operation tracker & Object Storage tester"
        ],
        ko: [
          "Helm 리소스: Gateway(cb-tumblebug-gateway), HTTPRoute(cb-tumblebug-api, cb-mapui, cb-mcp)",
          "{{openapiOps}}개 표준 OpenAPI 엔드포인트, 라이브 Swagger UI 및 원클릭 템플릿 지원",
          "비동기 작업 실시간 추적 및 Object Storage 검증을 내장한 CB-MapUI 글로벌 맵 콘솔"
        ]
      },
      pills: ["Envoy Gateway", "Gateway API", "HTTPRoute", "CB-MapUI :1324", "{{openapiOps}} OpenAPI"],
      links: [
        { label: { en: "Live Swagger UI", ko: "라이브 Swagger UI" }, url: SWAGGER_LIVE },
        { label: { en: "Helm Chart README", ko: "Helm 차트 가이드" }, url: REPO_TB + "deployments/helm/cb-tumblebug/README.md" },
        { label: { en: "CB-MapUI Repo", ko: "CB-MapUI 저장소" }, url: REPO_MAPUI }
      ]
    },
    mcp: {
      eyebrow: { en: "K8S AI EDGE · ZERO-TRUST MCP", ko: "K8S AI 엣지 · 제로트러스트 MCP" },
      title: { en: "AgentGateway (:3000) → CB-Tumblebug MCP Server (:8000)", ko: "AgentGateway (:3000) → CB-Tumblebug MCP 서버 (:8000)" },
      why: {
        en: "Separates authentication/rate-limiting (agentgateway with JWKS/JWT) from AI tool orchestration (mcp-server), enforcing FinOps ceilings and secret redaction before anything reaches an LLM.",
        ko: "인증·트래픽 제어(JWKS 기반 agentgateway)와 AI 도구 오케스트레이션(mcp-server)을 분리해 LLM에 도달하기 전에 FinOps 비용 상한과 시크릿 마스킹을 강제합니다."
      },
      desc: {
        en: "Exposes {{mcpTools}} production-hardened MCP tools over Streamable HTTP so Claude, Gemini, or Cursor can safely search specs, pre-validate plans, and provision multi-cloud GPU/K8s fleets.",
        ko: "{{mcpTools}}개의 실전 검증 MCP 도구를 Streamable HTTP로 제공해 Claude·Gemini·Cursor가 스펙 검색, 사전 검증, 멀티클라우드 GPU·K8s 배포를 안전하게 수행합니다."
      },
      bullets: {
        en: [
          "Helm pods: agentgateway (:3000 MCP, :15000 admin, JWKS ConfigMap) → cb-tumblebug-mcp-server (:8000)",
          "Server-enforced 3-tier FinOps caps ($10/h create · $50/h concurrent · $100/h daily) with out-of-band HITL approval",
          "Token economy (88 → {{mcpTools}} tools, summary-by-default), RSA key redaction & etcd mutation log"
        ],
        ko: [
          "Helm Pod: agentgateway(:3000 MCP, :15000 admin, JWKS) → cb-tumblebug-mcp-server(:8000)",
          "모델이 우회할 수 없는 서버 강제 3단계 FinOps 상한(생성당 $10/h · 동시 $50/h · 일일 $100/h + HITL 승인)",
          "토큰 최적화(88 → {{mcpTools}}개, 요약 기본 응답), RSA 비밀키 자동 마스킹 및 etcd 변경 저널링"
        ]
      },
      pills: ["agentgateway :3000", "MCP :8000", "JWKS / Zero-Trust", "FinOps Cap", "5 LLMs Verified"],
      links: [
        { label: { en: "MCP Architecture", ko: "MCP 아키텍처" }, url: REPO_TB + "src/interface/mcp/architecture.md" },
        { label: { en: "MCP README", ko: "MCP 사용 가이드" }, url: REPO_TB + "src/interface/mcp/README.md" }
      ]
    },
    tb: {
      eyebrow: { en: "K8S CORE POD · CONTROL PLANE", ko: "K8S 코어 POD · 컨트롤 플레인" },
      title: { en: "CB-Tumblebug Core Pod (:1323)", ko: "CB-Tumblebug 코어 Pod (:1323)" },
      why: {
        en: "Unifies multi-cloud orchestration, NodeGroup blueprints, an in-memory status store, and smart routing across all 3 CSP paths (CB-Spider, OpenTofu, Direct SDK) while keeping steady RAM under 1 GiB even at 10,456 VMs.",
        ko: "멀티클라우드 오케스트레이션, NodeGroup 블루프린트, 인메모리 상태 저장소, 3-Path CSP 라우팅을 통합해 10,456 VM 규모에서도 상시 1 GiB 미만 메모리로 동작합니다."
      },
      desc: {
        en: "Runs with /tumblebug/livez & /tumblebug/readyz (verifying etcd + PostgreSQL readiness) and coordinates parallel provisioning, Bastion SSH execution, and live spec/image recommendation.",
        ko: "/tumblebug/livez·/readyz 헬스체크(etcd·PostgreSQL 연결 포함)와 함께 대규모 병렬 프로비저닝, Bastion SSH 원격 실행, 실시간 스펙·이미지 추천을 수행합니다."
      },
      bullets: {
        en: [
          "In-memory status store serves 10,456-node status queries in 131 ms median (>152× faster access info)",
          "NodeGroup blueprint hydration cuts etcd payload overhead & supports 50-worker parallel cleanup",
          "Bastion-hop SSH command/file distribution, async initScript (ntfy), and Tombstone-safe deletion"
        ],
        ko: [
          "인메모리 상태 저장소로 10,456노드 상태 조회 중앙값 131ms 달성 (접속정보 152배+ 가속)",
          "NodeGroup 블루프린트 분리로 etcd 부하 절감 및 50-워커 병렬 정리 지원",
          "Bastion 경유 SSH 명령·파일 배포, 비동기 initScript(ntfy) 및 Tombstone 안전 삭제"
        ]
      },
      pills: ["Go", "CB-Tumblebug {{tbVersion}}", "livez / readyz", "In-Memory Status", "Bastion SSH"],
      links: [
        {
          label: { en: "10k-Scale Architecture", ko: "대규모 프로비저닝 아키텍처" },
          urlEn: REPO_TB + "docs/feature_guide/high-scale-provisioning-architecture.md",
          urlKo: REPO_TB + "docs/feature_guide/ko/high-scale-provisioning-architecture.md"
        },
        { label: { en: "Helm & K8s Guide", ko: "Helm · K8s 배포 가이드" }, url: REPO_TB + "deployments/helm/cb-tumblebug/README.md" }
      ]
    },
    backing: {
      eyebrow: { en: "K8S STATEFUL & SECURITY STACK", ko: "K8S 상태관리·보안·관측성 스택" },
      title: { en: "etcd · PostgreSQL · OpenBao · OTel · NetworkPolicy", ko: "etcd · PostgreSQL · OpenBao · OTel · NetworkPolicy" },
      why: {
        en: "Splits hot operational KV state (etcd) from large relational catalog queries (PostgreSQL) and isolates encrypted CSP credentials inside an auto-unsealing OpenBao vault.",
        ko: "실시간 운영 KV 상태(etcd)와 대규모 카탈로그 쿼리(PostgreSQL)를 분리하고, 민감한 CSP 자격증명은 자동 언실되는 OpenBao 볼트에 격리해 성능과 보안을 동시에 확보합니다."
      },
      desc: {
        en: "All stateful backing services deploy inside the same Helm chart with PVCs, an automated OpenBao init Job + unsealer sidecar, Kubernetes NetworkPolicy, and OpenTelemetry/ntfy hooks.",
        ko: "모든 상태 저장 컴포넌트가 단일 Helm 차트로 배포되며 PVC, OpenBao 자동 초기화 Job + unsealer 사이드카, NetworkPolicy, OTel/ntfy 연동을 기본 포함합니다."
      },
      bullets: {
        en: [
          "etcd StatefulSet (:2379): Namespace, Infra/NodeGroup metadata & MCP mutation journaling",
          "tumblebug-postgres (:5432): Indexes {{specs}} specs, {{images}} images, {{gpuSpecs}} GPU SKUs ({{pricedPct}}% priced)",
          "OpenBao (:8200 + unsealer sidecar): Stores encrypted CSP credentials shared with mc-terrarium"
        ],
        ko: [
          "etcd StatefulSet (:2379): 네임스페이스, Infra/NodeGroup 메타데이터 및 MCP 변경 저널 저장",
          "tumblebug-postgres (:5432): {{specs}} 스펙, {{images}} 이미지, {{gpuSpecs}} GPU({{pricedPct}}% 가격) 고속 인덱싱",
          "OpenBao (:8200 + unsealer 사이드카): cb-tumblebug·mc-terrarium이 공유하는 암호화 CSP 자격증명 볼트"
        ]
      },
      pills: ["etcd :2379", "PostgreSQL 16", "OpenBao :8200", "NetworkPolicy", "OpenTelemetry", "ntfy"],
      links: [
        {
          label: { en: "OTel Observability", ko: "OTel 관측성 가이드" },
          urlEn: REPO_TB + "docs/feature_guide/observability-otel.md",
          urlKo: REPO_TB + "docs/feature_guide/ko/observability-otel.md"
        },
        {
          label: { en: "Spec & Image Catalog", ko: "스펙·이미지 추천 가이드" },
          urlEn: REPO_TB + "docs/feature_guide/spec-image-recommendation.md",
          urlKo: REPO_TB + "docs/feature_guide/ko/spec-image-recommendation.md"
        }
      ]
    },
    spider: {
      eyebrow: { en: "CSP PATH A · UNIVERSAL CLOUD DRIVER", ko: "CSP PATH A · 범용 클라우드 드라이버" },
      title: { en: "Path A: CB-Spider (:1024) + spider-postgres", ko: "Path A: CB-Spider (:1024) + spider-postgres" },
      why: {
        en: "Hides 10 completely different cloud SDKs and regional quirks behind one uniform Go driver interface, so CB-Tumblebug can provision core IaaS, Managed K8s, Object Storage, and Managed RDBMS identically everywhere.",
        ko: "10개 CSP의 상이한 SDK와 리전별 특성을 단일 Go 드라이버 인터페이스로 추상화해, CB-Tumblebug가 핵심 IaaS·관리형 K8s·Object Storage·관리형 RDBMS를 어디서나 동일하게 프로비저닝할 수 있도록 합니다."
      },
      desc: {
        en: "Runs as its own Kubernetes Deployment backed by dedicated spider-postgres ({{spCommits}}+ commits since 2019), handling VPC/Subnet, SG, KeyPair, VM, Disk, MyImage, NLB, Managed K8s, S3/Blob & Managed RDBMS.",
        ko: "전용 spider-postgres와 함께 독립 K8s Deployment로 구동되며(2019년~ {{spCommits}}+ 커밋) VPC, SG, KeyPair, VM, Disk, MyImage, NLB, 관리형 K8s, Object Storage, 관리형 RDBMS(MySQL/MariaDB) CRUD를 담당합니다."
      },
      bullets: {
        en: [
          "Standardized CRUD across all 10 CSPs (IaaS, Managed K8s, Object Storage & Managed RDBMS across {{rdbmsCount}} CSPs)",
          "OS-type hint bypass & driver optimizations cut per-CSP VM creation time by up to 59%",
          "Dedicated spider-postgres eliminates SQLite lock contention under high concurrency (63–385 MiB RAM)"
        ],
        ko: [
          "전체 10개 CSP 대상 표준 CRUD 인터페이스 (IaaS · 관리형 K8s · Object Storage · {{rdbmsCount}}개 CSP 관리형 RDBMS)",
          "OS 타입 힌트 우회 및 드라이버 최적화로 CSP별 VM 생성 시간 최대 59% 단축",
          "전용 spider-postgres 분리로 고동시성 SQLite 락 해소 및 경량 메모리(63–385 MiB) 유지"
        ]
      },
      pills: ["CB-Spider {{spVersion}}", "spider-postgres", "10-CSP Go Drivers", "IaaS · K8s · S3 · RDBMS"],
      links: [
        { label: { en: "CB-Spider Repository", ko: "CB-Spider 저장소" }, url: REPO_SP },
        {
          label: { en: "RDBMS Guide", ko: "RDBMS 관리 가이드" },
          urlEn: REPO_TB + "docs/feature_guide/rdbms-management.md",
          urlKo: REPO_TB + "docs/feature_guide/ko/rdbms-management.md"
        },
        {
          label: { en: "Object Storage E2E", ko: "Object Storage 검증 리포트" },
          urlEn: REPO_TB + "docs/testing/en/05-multicloud-object-storage-lifecycle.md",
          urlKo: REPO_TB + "docs/testing/ko/05-multicloud-object-storage-lifecycle.md"
        }
      ]
    },
    tofu: {
      eyebrow: { en: "CSP PATH B · DECLARATIVE IAC ENGINE", ko: "CSP PATH B · 선언형 IAC 엔진" },
      title: { en: "Path B: OpenTofu via MC-Terrarium", ko: "Path B: OpenTofu (MC-Terrarium Pod)" },
      why: {
        en: "Complex cross-cloud networking such as Site-to-Site VPN involves coordinated multi-CSP resource graphs that are much faster and cleaner to maintain via OpenTofu modules than hand-coding low-level drivers.",
        ko: "이기종 클라우드 간 Site-to-Site VPN처럼 다중 CSP 리소스를 복합적으로 엮어야 하는 구성은 저수준 드라이버를 직접 구현하는 것보다 OpenTofu 모듈 생태계를 활용하는 것이 훨씬 빠르고 견고합니다."
      },
      desc: {
        en: "Deployed inside the Helm chart alongside CB-Tumblebug and shares OpenBao credentials, executing declarative OpenTofu workflows behind CB-Tumblebug's unified REST API.",
        ko: "Helm 차트 내에 CB-Tumblebug와 함께 배포되어 OpenBao 자격증명을 공유하며, 통합 REST API 내부에서 선언형 OpenTofu 워크플로를 실행합니다."
      },
      bullets: {
        en: [
          "Powers AWS-Site VPN across 6+ public CSPs & OpenStack for private multi-cloud networking",
          "Reconciles cross-CSP IaC state & drift safely through CB-Tumblebug's unified REST lifecycle",
          "Allows rapid onboarding of new cross-cloud IaC workflows using Linux Foundation OpenTofu providers"
        ],
        ko: [
          "6개+ 퍼블릭 CSP 및 OpenStack 간 사설망 연결을 위한 AWS-Site VPN 프로비저닝",
          "CB-Tumblebug 통합 REST 라이프사이클을 통해 멀티클라우드 IaC 상태 및 드리프트 정합성 관리",
          "Linux Foundation OpenTofu 프로바이더를 활용한 신규 멀티클라우드 IaC 워크플로 빠른 확장"
        ]
      },
      pills: ["OpenTofu", "MC-Terrarium {{terrariumVersion}}", "AWS-Site VPN", "Cross-Cloud IaC"],
      links: [
        { label: { en: "MC-Terrarium Repo", ko: "MC-Terrarium 저장소" }, url: REPO_TERRARIUM },
        {
          label: { en: "Network & VPN Status Guide", ko: "네트워크·VPN 상태 가이드" },
          urlEn: REPO_TB + "docs/feature_guide/network-status-management.md",
          urlKo: REPO_TB + "docs/feature_guide/ko/network-status-management.md"
        }
      ]
    },
    directsdk: {
      eyebrow: { en: "CSP PATH C · HIGH-THROUGHPUT DIRECT SDK", ko: "CSP PATH C · 초고속 DIRECT SDK" },
      title: { en: "Path C: In-Process Direct CSP SDKs", ko: "Path C: 인프로세스 Direct CSP SDK" },
      why: {
        en: "At 10,000+ VMs, polling or controlling nodes 1-by-1 over HTTP hops explodes latency and memory. Direct CSP SDK batch calls collapse thousands of status/control requests into single regional API sweeps.",
        ko: "10,000 VM 이상 규모에서 노드를 1건씩 HTTP로 개별 조회·제어하면 지연시간과 메모리가 급증합니다. Direct CSP SDK 배치 호출로 수천 건의 상태·제어 요청을 리전 단위 단일 API 호출로 통합합니다."
      },
      desc: {
        en: "Built directly into CB-Tumblebug for lock-free batch status sweeping across 9 CSPs, bulk Start/Stop/Terminate & Public IP caching, and CSP-native global services like AWS Route53 DNS.",
        ko: "CB-Tumblebug 내부에 직접 내장되어 9개 CSP 락프리 배치 상태 스위핑, 대량 시작·중지·종료 및 공인 IP 캐싱, AWS Route53 글로벌 DNS 같은 고속 네이티브 연산을 수행합니다."
      },
      bullets: {
        en: [
          "Lock-free singleflight batch status sweeping across 9 CSPs (AWS, Azure, GCP, Alibaba, Tencent, IBM, NCP, NHN, KT)",
          "AWS bulk Start/Stop/TerminateInstances + independent batch Public IP cache (+0.0 s lag at 10,414 VMs)",
          "Direct AWS Route53 SDK integration for multi-cloud Global DNS management"
        ],
        ko: [
          "9개 CSP(AWS·Azure·GCP·Alibaba·Tencent·IBM·NCP·NHN·KT) 대상 락프리 singleflight 배치 상태 스위핑",
          "AWS 대량 Start/Stop/TerminateInstances + 독립 배치 공인 IP 캐시(10,414 VM 재개 시 +0.0초 지연)",
          "멀티클라우드 Global DNS 관리를 위한 AWS Route53 Direct SDK 연동"
        ]
      },
      pills: ["Direct CSP SDKs", "9-CSP Batch Status", "Bulk Control", "AWS Route53 DNS", "10k-VM Engine"],
      links: [
        {
          label: { en: "10k-VM Test Report", ko: "10k VM 검증 리포트" },
          urlEn: REPO_TB + "docs/testing/en/06-large-scale-multicloud-vm-lifecycle.md",
          urlKo: REPO_TB + "docs/testing/ko/06-large-scale-multicloud-vm-lifecycle.md"
        },
        {
          label: { en: "Global DNS Guide", ko: "글로벌 DNS 가이드" },
          urlEn: REPO_TB + "docs/feature_guide/global-dns-management.md",
          urlKo: REPO_TB + "docs/feature_guide/ko/global-dns-management.md"
        }
      ]
    },
    csps: {
      eyebrow: { en: "TARGET INFRASTRUCTURE · 194+ REGIONS", ko: "대상 인프라 · 194+ 리전" },
      title: { en: "{{cspCount}}+ Global Hyperscalers, Asian CSPs, Neoclouds & OpenStack AIDCs", ko: "{{cspCount}}+ 글로벌·국내 CSP, 네오클라우드 & OpenStack AIDC" },
      why: {
        en: "Real enterprise and AI workloads span Western hyperscalers, sovereign/regional clouds, and OpenStack-based GPU Neoclouds or AIDCs, requiring one consistent control plane across all three.",
        ko: "실제 엔터프라이즈 및 AI 워크로드는 글로벌 하이퍼스케일러, 국내·소버린 클라우드, OpenStack 기반 GPU 네오클라우드·AIDC에 걸쳐 분산되므로 이를 일관되게 제어하는 단일 컨트롤 플레인이 필요합니다."
      },
      desc: {
        en: "Verified across 146 live regions simultaneously in our 10,456-VM full-lifecycle benchmark, and supports runtime dynamic onboarding of private or nested OpenStack clouds.",
        ko: "10,456 VM 전주기 벤치마크에서 146개 글로벌 리전을 동시에 검증했으며, 프라이빗 또는 중첩 OpenStack 클라우드를 런타임에 동적 등록할 수 있습니다."
      },
      bullets: {
        en: [
          "Global Hyperscalers (6): AWS, Azure, GCP, Alibaba, Tencent, IBM ({{totalRegions}}+ regions)",
          "Korean & Sovereign Clouds (3): Naver Cloud (NCP), NHN Cloud, KT Cloud",
          "Private, Neocloud & AIDC: OpenStack (dynamic runtime registration verified at OSS Korea 2026)"
        ],
        ko: [
          "글로벌 하이퍼스케일러 (6): AWS, Azure, GCP, Alibaba, Tencent, IBM (총 {{totalRegions}}+ 리전)",
          "국내·소버린 클라우드 (3): 네이버 클라우드(NCP), NHN Cloud, KT Cloud",
          "프라이빗·네오클라우드·AIDC: OpenStack (OSS Korea 2026 라이브 런타임 동적 등록 검증)"
        ]
      },
      pills: ["AWS", "Azure", "GCP", "Alibaba", "Tencent", "IBM", "NCP", "NHN", "KT Cloud", "OpenStack"],
      links: [
        {
          label: { en: "Credentials & Connections", ko: "자격증명·연결 가이드" },
          urlEn: REPO_TB + "docs/feature_guide/credential-and-connection.md",
          urlKo: REPO_TB + "docs/feature_guide/ko/credential-and-connection.md"
        },
        {
          label: { en: "10-CSP Test Reports", ko: "10개 CSP 테스트 리포트" },
          urlEn: REPO_TB + "docs/testing/en/01-multicloud-vm-lifecycle.md",
          urlKo: REPO_TB + "docs/testing/ko/01-multicloud-vm-lifecycle.md"
        }
      ]
    },
    channels: {
      eyebrow: { en: "MANAGED CHANNEL VMS ON CSPS · 10K SCALE", ko: "CSP 관리형 채널 VM · 10K 스케일" },
      title: { en: "Dual ntfy Notifier (:443 KR / :9443 CN) & O11y Stack", ko: "이원화 ntfy 알림(:443 한국 / :9443 중국) & O11y 스택" },
      why: {
        en: "CB-Tumblebug can sit inside a private network with zero inbound ports open: 10,000 VMs push boot/initScript status to Dual ntfy brokers (Korea + China failover) while CB-TB subscribes via 1 single stream, and VMs pull 1/8-size otelcol-tb binaries from a local mirror (/dl/*) to avoid GitHub rate limits.",
        ko: "CB-Tumblebug가 인바운드 포트가 없는 사설망에 위치해도 운영할 수 있습니다. 10,000개 VM이 부팅·초기화 상태를 이원화 ntfy 브로커(한국 :443 + 중국 :9443)로 전송하면 CB-TB가 단일 스트림(10k→1)으로 구독하며, VM은 GitHub API 제한을 피하기 위해 로컬 미러(/dl/*)에서 1/8 크기 경량 otelcol-tb 바이너리를 내려받습니다."
      },
      desc: {
        en: "Managed channel services deployed on cloud VMs (/notifier/ntfy and /observability/stack) handle ~20,000 boot event bursts and ~167 req/s gzipped OTLP telemetry batches without overloading the control plane.",
        ko: "클라우드 VM에 배포되는 관리형 채널 서비스(/notifier/ntfy, /observability/stack)가 컨트롤 플레인 부하 없이 ~20,000건의 부팅 이벤트 버스트와 초당 ~167건의 압축 OTLP 텔레메트리 배치를 처리합니다."
      },
      bullets: {
        en: [
          "Dual ntfy Pub/Sub Broker: Global (:443) + China Region Failover (:9443), Write-Only VM tokens & Read-Only single stream to CB-TB",
          "o11y Nginx :443 Gateway: Hosts /dl/* mirror (1/8-size otelcol-tb + GPU/vLLM exporters) with zero GitHub rate-limit failures",
          "OTel Collector Gateway (Batch 8,192) → Prometheus (Host/GPU/vLLM TSDB) + Loki (Init/Systemd logs) + auto-provisioned Grafana"
        ],
        ko: [
          "이원화 ntfy 브로커: 글로벌(:443) + 중국 리전(:9443) 병렬 구독, VM Write-Only 토큰 & CB-TB 단일 스트림",
          "o11y Nginx :443 게이트웨이: GitHub 미경유 /dl/* 미러로 1/8 경량 otelcol-tb 및 GPU/vLLM Exporter 배포",
          "OTel Collector(Batch 8,192) → Prometheus(Host/GPU/vLLM) + Loki(로그) + Grafana 자동 대시보드"
        ]
      },
      pills: ["Dual ntfy (:443/:9443)", "10k → 1 Stream", "otelcol-tb (1/8 Size)", "Prometheus", "Loki", "Grafana"],
      links: [
        {
          label: { en: "Notifier (ntfy) Guide", ko: "ntfy 알림 가이드" },
          urlEn: REPO_TB + "docs/feature_guide/notifier-ntfy.md",
          urlKo: REPO_TB + "docs/feature_guide/ko/notifier-ntfy.md"
        },
        {
          label: { en: "OTel Observability Guide", ko: "OTel 관측성 가이드" },
          urlEn: REPO_TB + "docs/feature_guide/observability-otel.md",
          urlKo: REPO_TB + "docs/feature_guide/ko/observability-otel.md"
        }
      ]
    }
  };

  /* =========================================================================
   * 3. Official 14-Resource × 10-CSP Support & Development Status Matrix
   *    Order of CSP columns:
   *    [AWS, Azure, GCP, Alibaba, Tencent, IBM, NCP, NHN, KT, OpenStack]
   * ========================================================================= */
  const RESOURCE_MATRIX = [
    { name: "VM (CPU)",        cat: "compute",  catLabel: { en: "Compute",   ko: "컴퓨트" },   vals: ["YES","YES","YES","YES","YES","YES","YES","YES","YES","YES"] },
    { name: "GPU: NVIDIA",     cat: "compute",  catLabel: { en: "GPU / AI",  ko: "GPU / AI" }, vals: ["YES","YES","YES","YES","Partial","YES","YES","Partial","TBD","Partial"] },
    { name: "GPU: AMD",        cat: "compute",  catLabel: { en: "GPU / AI",  ko: "GPU / AI" }, vals: ["TBD","YES","TBD","TBD","TBD","TBD","TBD","TBD","TBD","TBD"] },
    { name: "Virtual Network", cat: "network",  catLabel: { en: "Network",   ko: "네트워크" }, vals: ["YES","YES","YES","YES","YES","YES","YES","YES","Partial","YES"] },
    { name: "Security Group",  cat: "network",  catLabel: { en: "Security",  ko: "보안" },     vals: ["YES","YES","YES","YES","YES","YES","YES","YES","YES","YES"] },
    { name: "SSH Key",         cat: "network",  catLabel: { en: "Security",  ko: "보안" },     vals: ["YES","YES","YES","YES","YES","YES","YES","YES","YES","YES"] },
    { name: "Volume (Disk)",   cat: "storage",  catLabel: { en: "Storage",   ko: "스토리지" }, vals: ["YES","YES","YES","YES","YES","YES","YES","YES","YES","YES"] },
    { name: "Object Storage",  cat: "storage",  catLabel: { en: "Storage",   ko: "스토리지" }, vals: ["YES","YES","YES","YES","YES","YES","YES","YES","YES","YES"] },
    { name: "NLB (L4)",        cat: "network",  catLabel: { en: "Load Bal.", ko: "로드밸런서" }, vals: ["YES","YES","YES","YES","YES","YES","YES","WIP","Partial","YES"] },
    { name: "DNS (Route53)",   cat: "network",  catLabel: { en: "Global DNS",ko: "글로벌 DNS" }, vals: ["YES","NA","NA","NA","NA","NA","NA","NA","NA","NA"] },
    { name: "AWS-Site VPN",    cat: "network",  catLabel: { en: "VPN (*OpenTofu)", ko: "VPN (*OpenTofu)" }, vals: ["YES","YES","YES","YES","YES","YES","TBD","TBD","TBD","Partial"] },
    { name: "Kubernetes",      cat: "platform", catLabel: { en: "Managed K8s", ko: "관리형 K8s" }, vals: ["YES","YES","YES","YES","YES","YES","Partial","YES","NA","NA"] },
    { name: "RDBMS (MySQL)",   cat: "platform", catLabel: { en: "Managed DB",  ko: "관리형 DB" },  vals: ["YES","YES","YES","YES","YES","YES","YES","YES","NA","YES"] },
    { name: "RDBMS (MariaDB)", cat: "platform", catLabel: { en: "Managed DB",  ko: "관리형 DB" },  vals: ["YES","NA","NA","NA","NA","NA","NA","YES","NA","YES"] }
  ];

  /* =========================================================================
   * 4. Verified Repository Documentation Hub (Auto-routes EN / KR links)
   * ========================================================================= */
  const DOCS_HUB = {
    features: [
      {
        cat: "Provisioning",
        title: { en: "High-Scale Provisioning (10k-VM)", ko: "대규모 프로비저닝 아키텍처 (10k VM)" },
        desc: { en: "Parallel fan-out, rate-limit control, and lifecycle design for 10,000-node multi-cloud fleets.", ko: "10,000개 VM 대규모 멀티클라우드 인프라를 위한 병렬 프로비저닝 및 상태 관리 아키텍처." },
        pathEn: "docs/feature_guide/high-scale-provisioning-architecture.md",
        pathKo: "docs/feature_guide/ko/high-scale-provisioning-architecture.md"
      },
      {
        cat: "Catalog",
        title: { en: "Spec & Image Recommendation", ko: "스펙 및 이미지 자동 추천" },
        desc: { en: "Filter & rank {{specs}} specs and {{images}} images by vCPU, GPU, price, and region latency.", ko: "vCPU, GPU, 요금, 리전 기준으로 {{specs}}개 스펙과 {{images}}개 이미지를 검색·추천하는 가이드." },
        pathEn: "docs/feature_guide/spec-image-recommendation.md",
        pathKo: "docs/feature_guide/ko/spec-image-recommendation.md"
      },
      {
        cat: "Automation",
        title: { en: "Init Script & Async ntfy Callbacks", ko: "Init Script 및 ntfy 비동기 알림" },
        desc: { en: "Execute post-boot provisioning scripts across thousands of VMs with push status callbacks.", ko: "대규모 VM 생성 직후 초기화 스크립트 자동 실행 및 ntfy 기반 완료 콜백 가이드." },
        pathEn: "docs/feature_guide/init-script.md",
        pathKo: "docs/feature_guide/ko/init-script.md"
      },
      {
        cat: "Observability",
        title: { en: "OpenTelemetry Observability", ko: "OpenTelemetry 관측성 연동" },
        desc: { en: "Distributed tracing, Prometheus metrics, and Grafana dashboards for CB-Tumblebug.", ko: "분산 트레이싱, Prometheus 메트릭 및 Grafana 대시보드 통합 가이드." },
        pathEn: "docs/feature_guide/observability-otel.md",
        pathKo: "docs/feature_guide/ko/observability-otel.md"
      },
      {
        cat: "Managed DB",
        title: { en: "Managed RDBMS ({{rdbmsCount}} CSPs)", ko: "멀티클라우드 관리형 RDBMS ({{rdbmsCount}} CSP)" },
        desc: { en: "Provision and manage MySQL & MariaDB databases uniformly via CB-Spider RDBMS API.", ko: "CB-Spider RDBMS API를 통한 {{rdbmsCount}}개 CSP 관리형 MySQL·MariaDB 통합 프로비저닝." },
        pathEn: "docs/feature_guide/rdbms-management.md",
        pathKo: "docs/feature_guide/ko/rdbms-management.md"
      },
      {
        cat: "Templates",
        title: { en: "Resource & Infra Templates", ko: "인프라·보안그룹 템플릿 관리" },
        desc: { en: "Define reusable multi-cloud Infra & SG templates with post-deploy commands.", ko: "재사용 가능한 멀티클라우드 인프라·SG 템플릿과 배포 후 자동 명령 설정 가이드." },
        pathEn: "docs/feature_guide/resource-template-management.md",
        pathKo: "docs/feature_guide/ko/resource-template-management.md"
      },
      {
        cat: "Operations",
        title: { en: "Remote Command & File Transfer", ko: "원격 명령 실행 및 파일 전송" },
        desc: { en: "Bastion-aware parallel SSH execution and file distribution across private multi-cloud VMs.", ko: "Bastion 경유 프라이빗 멀티클라우드 VM 병렬 SSH 명령 실행 및 파일 배포." },
        pathEn: "docs/feature_guide/remote-command-and-file-transfer.md",
        pathKo: "docs/feature_guide/ko/remote-command-and-file-transfer.md"
      },
      {
        cat: "Private Cloud",
        title: { en: "OpenStack-Type CSP Support", ko: "OpenStack 계열 클라우드 연동" },
        desc: { en: "Onboard private and custom OpenStack clouds dynamically alongside public hyperscalers.", ko: "프라이빗 및 커스텀 OpenStack 클라우드를 퍼블릭 CSP와 동일하게 등록·운영하는 가이드." },
        pathEn: "docs/feature_guide/openstack-type-csp-support.md",
        pathKo: "docs/feature_guide/ko/openstack-type-csp-support.md"
      },
      {
        cat: "Storage",
        title: { en: "Storage Status & Reconciliation", ko: "스토리지 상태 관리 및 정합성 동기화" },
        desc: { en: "Track Object Storage, Data Disks, and reconcile live cloud state with Tumblebug metadata.", ko: "Object Storage·데이터 디스크 상태 추적 및 실제 CSP 상태와 메타데이터 정합성 동기화." },
        pathEn: "docs/feature_guide/storage-status-management.md",
        pathKo: "docs/feature_guide/ko/storage-status-management.md"
      }
    ],
    usecases: [
      {
        cat: "Agentic AI · PoC",
        title: { en: "Hermes Agent Multi-Cloud PoC", ko: "Hermes Agent 멀티클라우드 PoC" },
        desc: { en: "Reproducible autonomous AI agent deployment (Nous Research Hermes Agent + WebUI + vLLM/OpenRouter) across CSPs with secure SSH tunneling.", ko: "Nous Research Hermes Agent·웹 UI·vLLM/OpenRouter 연동을 멀티클라우드에 재현 가능하게 배포하고 SSH 터널로 안전하게 운영하는 가이드." },
        pathEn: "docs/usecase/en/hermes-agent.md",
        pathKo: "docs/usecase/ko/hermes-agent.md"
      },
      {
        cat: "AI / LLM Serving",
        title: { en: "Multi-Cloud LLM Serving (vLLM · Ollama)", ko: "멀티클라우드 LLM 서빙 (vLLM · Ollama)" },
        desc: { en: "Automated NVIDIA/AMD GPU driver setup, vLLM & Ollama multi-model serving, Open WebUI hub, and AI image generation across clouds.", ko: "NVIDIA/AMD GPU 드라이버 자동 설치, vLLM·Ollama 멀티 모델 서빙, Open WebUI 허브 및 AI 이미지 생성 통합 가이드." },
        pathEn: "docs/usecase/en/llm-serving.md",
        pathKo: "docs/usecase/ko/llm-serving.md"
      },
      {
        cat: "GPU Benchmark",
        title: { en: "Heterogeneous GPU Benchmark & Telemetry", ko: "이기종 GPU LLM 벤치마크 및 텔레메트리" },
        desc: { en: "Compare TTFT, TPOT, throughput, and cost/1M tokens across multi-cloud GPUs with Prometheus, DCGM, and Grafana dashboards.", ko: "멀티클라우드 이기종 GPU의 TTFT·TPOT·처리량·백만 토큰당 비용을 Prometheus·DCGM·Grafana로 실측 비교하는 가이드." },
        pathEn: "docs/usecase/en/llm-benchmark-telemetry.md",
        pathKo: "docs/usecase/ko/llm-benchmark-telemetry.md"
      },
      {
        cat: "Distributed AI",
        title: { en: "Distributed LLM Inference (llm-d)", ko: "분산 LLM 추론 (llm-d)" },
        desc: { en: "Prefill/Decode disaggregated serving and KV-cache-aware inference routing over Kubernetes Gateway API with llm-d.", ko: "Kubernetes Gateway API 위에서 Prefill/Decode 분리 서빙과 KV-캐시 인지 추론 라우팅을 구현하는 llm-d 가이드." },
        pathEn: "docs/usecase/en/llm-distributed-inference-llmd.md",
        pathKo: "docs/usecase/ko/llm-distributed-inference-llmd.md"
      },
      {
        cat: "Kubernetes · Mesh",
        title: { en: "Multi-Cloud K8s, Cilium & WireGuard", ko: "멀티클라우드 K8s, Cilium & WireGuard" },
        desc: { en: "Bootstrap kubeadm clusters across CSPs over WireGuard mesh with Cilium eBPF/Hubble observability, Headlamp, and OTel.", ko: "WireGuard 메시 위에서 여러 CSP 노드를 단일 kubeadm 클러스터로 묶고 Cilium Hubble·Headlamp·OTel을 구성하는 가이드." },
        pathEn: "docs/usecase/en/kubernetes-multicloud-cluster.md",
        pathKo: "docs/usecase/ko/kubernetes-multicloud-cluster.md"
      },
      {
        cat: "MLOps · KServe",
        title: { en: "KServe Serving, GPU MIG & Time-Slicing", ko: "KServe 모델 서빙, GPU MIG & 타임슬라이싱" },
        desc: { en: "Kubernetes-native AI serving with KServe, GPU Operator MIG/Time-Slicing partitioning, and HuggingFace/Model Registry integration.", ko: "KServe 기반 K8s 모델 서빙, NVIDIA GPU Operator MIG/타임슬라이싱 분할 및 모델 레지스트리 연동 가이드." },
        pathEn: "docs/usecase/en/kserve-model-serving.md",
        pathKo: "docs/usecase/ko/kserve-model-serving.md"
      },
      {
        cat: "MCP Federation",
        title: { en: "Federated MCP & Model Registry Gateway", ko: "연합 MCP & 모델 레지스트리 (agentgateway)" },
        desc: { en: "Aggregate multiple MCP servers behind agentgateway on K8s for governed multi-cloud AI tool access and model registry control.", ko: "K8s 위 agentgateway로 다수의 MCP 서버를 통합·거버넌스하고 AI 모델 레지스트리를 연계 제어하는 가이드." },
        pathEn: "docs/usecase/en/mcp-agentgateway.md",
        pathKo: "docs/usecase/ko/mcp-agentgateway.md"
      },
      {
        cat: "Clouds on Clouds",
        title: { en: "Nested OpenStack & Runtime CSP Onboarding", ko: "중첩 OpenStack & 런타임 CSP 동적 등록" },
        desc: { en: "Deploy OpenStack on public-cloud bare-metal VMs, register it dynamically into CB-Tumblebug, and bootstrap nested K8s + AI apps.", ko: "퍼블릭 클라우드 베어메탈 VM에 OpenStack을 구축·동적 등록하고 중첩 K8s·AI 앱까지 연결하는 OSS Korea '26 가이드." },
        pathEn: "docs/usecase/en/openstack-nested-cloud.md",
        pathKo: "docs/usecase/ko/openstack-nested-cloud.md"
      },
      {
        cat: "Full Catalog · {{useCaseDocs}}",
        title: { en: "All {{useCaseDocs}} Multi-Cloud Use Cases", ko: "전체 {{useCaseDocs}}종 멀티클라우드 유스케이스" },
        desc: { en: "Browse the complete bilingual catalog including Ray distributed computing, Ceph storage, Elastic Stack, Weave Scope, Jitsi, NGINX & Xonotic.", ko: "Ray 분산 컴퓨팅, Ceph 분산 스토리지, Elastic Stack, Weave Scope, Jitsi, NGINX, Xonotic을 포함한 전체 15종 카탈로그." },
        pathEn: "docs/usecase/en/README.md",
        pathKo: "docs/usecase/ko/README.md"
      }
    ],
    testing: [
      {
        cat: "E2E Test 01",
        title: { en: "Multi-Cloud VM Lifecycle (10 CSPs)", ko: "멀티클라우드 VM 라이프사이클 검증 (10 CSP)" },
        desc: { en: "Full create, inspect, remote-exec, suspend/resume, and clean deletion report across 10 CSPs.", ko: "10개 CSP 대상 VM 생성·조회·원격제어·중지/재시작·삭제 전주기 검증 리포트." },
        pathEn: "docs/testing/en/01-multicloud-vm-lifecycle.md",
        pathKo: "docs/testing/ko/01-multicloud-vm-lifecycle.md"
      },
      {
        cat: "E2E Test 02",
        title: { en: "Existing Cloud Resource Registration", ko: "기존 클라우드 자원 등록·편입 검증" },
        desc: { en: "Discovering and importing pre-existing VPCs, SGs, and VMs into CB-Tumblebug.", ko: "이미 생성되어 있는 CSP의 VPC, SG, VM을 CB-Tumblebug로 검색·편입하는 테스트." },
        pathEn: "docs/testing/en/02-multicloud-resource-registration.md",
        pathKo: "docs/testing/ko/02-multicloud-resource-registration.md"
      },
      {
        cat: "E2E Test 03",
        title: { en: "Cloud-Agnostic Custom Image Building", ko: "클라우드 중립 커스텀 이미지 자동 빌드 검증" },
        desc: { en: "Single-call buildAgnosticImage snapshots across 10/10 CSPs, VM recreation from snapshots, HTTP 200 & 0 leftovers.", ko: "단일 buildAgnosticImage 호출로 10/10 CSP 커스텀 이미지 스냅샷 생성, 재배포, HTTP 200 및 잔여 자원 0 검증." },
        pathEn: "docs/testing/en/03-cloud-agnostic-image.md",
        pathKo: "docs/testing/ko/03-cloud-agnostic-image.md"
      },
      {
        cat: "E2E Test 04",
        title: { en: "Multi-Cloud Managed RDBMS Lifecycle", ko: "멀티클라우드 관리형 RDBMS 라이프사이클 검증" },
        desc: { en: "End-to-end managed MySQL/MariaDB creation, connectivity, and teardown across CSPs via CB-Spider.", ko: "CB-Spider 기반 멀티클라우드 관리형 RDBMS 생성·접속·삭제 전주기 검증 리포트." },
        pathEn: "docs/testing/en/04-multicloud-rdbms-lifecycle.md",
        pathKo: "docs/testing/ko/04-multicloud-rdbms-lifecycle.md"
      },
      {
        cat: "E2E Test 05",
        title: { en: "10-CSP Object Storage & Presigned CRUD", ko: "10개 CSP Object Storage & Presigned CRUD" },
        desc: { en: "10/10 CSP parallel bucket create, CORS, versioning, 5-step Presigned URL CRUD in 107.7s.", ko: "10개 CSP 병렬 버킷 생성·CORS·버저닝·5단계 Presigned URL CRUD(총 107.7초) 검증." },
        pathEn: "docs/testing/en/05-multicloud-object-storage-lifecycle.md",
        pathKo: "docs/testing/ko/05-multicloud-object-storage-lifecycle.md"
      },
      {
        cat: "E2E Test 06",
        title: { en: "Large-Scale Multi-Cloud VM Benchmark", ko: "대규모 멀티클라우드 VM 라이프사이클 벤치마크" },
        desc: { en: "High-concurrency multi-cloud VM provisioning, remote execution, and cleanup stress testing.", ko: "초대규모 멀티클라우드 VM 동시 생성, 원격 제어 및 일괄 삭제 부하 검증 리포트." },
        pathEn: "docs/testing/en/06-large-scale-multicloud-vm-lifecycle.md",
        pathKo: "docs/testing/ko/06-large-scale-multicloud-vm-lifecycle.md"
      }
    ],
    design: [
      {
        cat: "MCP Architecture",
        title: { en: "CB-Tumblebug MCP Server Architecture", ko: "CB-Tumblebug MCP 서버 아키텍처" },
        desc: { en: "{{mcpTools}}-tool design, 3-tier FinOps ceiling, etcd mutation journaling & secret redaction.", ko: "{{mcpTools}}개 도구 설계, 3단계 FinOps 비용 상한, etcd 변경 이력 및 시크릿 마스킹." },
        pathEn: "src/interface/mcp/architecture.md",
        pathKo: "src/interface/mcp/architecture.md"
      },
      {
        cat: "Kubernetes · Helm",
        title: { en: "CB-Tumblebug Helm & K8s Deployment", ko: "CB-Tumblebug Helm · K8s 배포 가이드" },
        desc: { en: "Official Helm chart deploying Envoy Gateway, OpenBao, etcd, PostgreSQL, CB-Spider & Terrarium.", ko: "Envoy Gateway, OpenBao, etcd, PostgreSQL, CB-Spider, Terrarium 통합 Helm 배포 가이드." },
        pathEn: "deployments/helm/cb-tumblebug/README.md",
        pathKo: "deployments/helm/cb-tumblebug/README.md"
      },
      {
        cat: "Observability",
        title: { en: "Observability Stack (OTel · Loki · Grafana)", ko: "관측성 스택 배포 (OTel · Loki · Grafana)" },
        desc: { en: "Deploy the 10k-scale telemetry gateway, local /dl/* otelcol-tb mirror, Prometheus, Loki & Grafana.", ko: "10k 스케일 OTel 게이트웨이, /dl/* 에이전트 미러, Prometheus·Loki·Grafana 스택 배포 가이드." },
        pathEn: "deployments/observability/README.md",
        pathKo: "deployments/observability/README.md"
      },
      {
        cat: "Architecture · Bilingual",
        title: { en: "Infra Resource Model & Lifecycle", ko: "인프라 리소스 모델 및 라이프사이클 설계" },
        desc: { en: "Core Infra, NodeGroup, Shared Resource, and multi-cloud lifecycle orchestration architecture.", ko: "Infra·NodeGroup·공용 리소스 및 멀티클라우드 라이프사이클 오케스트레이션 핵심 설계." },
        pathEn: "docs/feature_guide/infra-resource-model-and-lifecycle-management.md",
        pathKo: "docs/feature_guide/ko/infra-resource-model-and-lifecycle-management.md"
      },
      {
        cat: "Images · Bilingual",
        title: { en: "Cloud-Agnostic Custom Image Workflow", ko: "클라우드 중립 커스텀 이미지 워크플로우" },
        desc: { en: "Build reusable golden VM images (CUDA/ROCm/apps) uniformly across 10 CSPs via buildAgnosticImage.", ko: "buildAgnosticImage로 10개 CSP 전역에 재사용 가능한 골든 VM 이미지(CUDA/ROCm·앱)를 자동 빌드하는 설계." },
        pathEn: "docs/feature_guide/cloud-agnostic-image.md",
        pathKo: "docs/feature_guide/ko/cloud-agnostic-image.md"
      },
      {
        cat: "Initialization · Bilingual",
        title: { en: "make init & OpenBao Credential Workflow", ko: "make init 및 OpenBao 자격 증명 워크플로우" },
        desc: { en: "Zero-config credential onboarding, 1-minute asset catalog restore, and automated cloud registration.", ko: "OpenBao 기반 자격 증명 온보딩, 1분 에셋 카탈로그 복원 및 자동 클라우드 등록 아키텍처." },
        pathEn: "docs/feature_guide/make-init-workflow.md",
        pathKo: "docs/feature_guide/ko/make-init-workflow.md"
      }
    ]
  };

  /* =========================================================================
   * 5. Adopters & R&D Collaborators (Easy to customize!)
   *    Same organizations and order as ADOPTERS.md.
   * ========================================================================= */
  const ADOPTERS = [
    { name: "MegazoneCloud", url: "https://www.megazone.com/us" },
    { name: "OpsNow", url: "https://www.opsnow.com/en" },
    { name: "Twolinecloud", url: "https://twolinecloud.com/en" },
    { name: "Innogrid", url: "https://www.innogrid.com" },
    { name: "Cloudike", url: "https://cloudike.kr" }
  ];

  const RND_COLLABORATORS = [
    { name: "ETRI", url: "https://www.etri.re.kr/eng/main/main.etri" },
    { name: "MegazoneCloud", url: "https://www.megazone.com/us" },
    { name: "Bespin Global", url: "https://bespinglobal.us" },
    { name: "OpsNow", url: "https://www.opsnow.com/en" },
    { name: "NAMU AX", url: "https://www.namuax.com/en" },
    { name: "ZConverter", url: "https://www.zconverter.com" },
    { name: "Kyung Hee University", url: "https://www.khu.ac.kr/eng/user/main/view.do" },
    { name: "Innogrid", url: "https://www.innogrid.com" },
    { name: "STRATO", url: "https://www.strato.co.kr" },
    { name: "KACI", url: "https://kcloud.or.kr" },
    { name: "MyCQ", url: "http://mycqsystems.com" }
  ];

  /* =========================================================================
   * 5b. Capability Map: what CB-Tumblebug provisions and how the parts stack
   *     `matrix` names rows of RESOURCE_MATRIX, so availability is kept in one place.
   * ========================================================================= */
  const CSP_COLS = ["AWS", "Azure", "GCP", "Alibaba", "Tencent", "IBM", "NCP", "NHN", "KT", "OpenStack"];
  const TB_TREE = "https://github.com/cloud-barista/cb-tumblebug/tree/main/";
  const guideLink = (file, en, ko) => ({
    label: { en, ko },
    urlEn: REPO_TB + "docs/feature_guide/" + file,
    urlKo: REPO_TB + "docs/feature_guide/ko/" + file
  });
  const useCaseLink = (file, en, ko) => ({
    label: { en, ko },
    urlEn: REPO_TB + "docs/usecase/en/" + file,
    urlKo: REPO_TB + "docs/usecase/ko/" + file
  });

  const CMAP_NODES = {
    tb: {
      label: { en: "CB-Tumblebug", ko: "CB-Tumblebug" },
      sub: { en: "Multi-cloud infra orchestrator", ko: "멀티클라우드 인프라 오케스트레이터" },
      chip: { en: "{{openapiOps}} REST · {{mcpTools}} MCP", ko: "{{openapiOps}} REST · {{mcpTools}} MCP" },
      how: { en: "CONTROL PLANE", ko: "컨트롤 플레인" },
      desc: {
        en: "Takes one request, picks specs and images from its catalog, and drives each cloud through CB-Spider, direct CSP SDKs, or OpenTofu. Everything on the right is created and operated from here.",
        ko: "요청 하나를 받아 카탈로그에서 사양과 이미지를 고르고, CB-Spider·CSP SDK·OpenTofu로 각 클라우드를 제어합니다. 오른쪽의 모든 자원이 여기서 생성되고 운영됩니다."
      },
      bullets: {
        en: [
          "REST API with Swagger UI, {{openapiOps}} operations",
          "MCP server so AI agents can plan and provision ({{mcpTools}} tools)",
          "CB-MapUI web console on a world map"
        ],
        ko: [
          "Swagger UI를 갖춘 REST API, {{openapiOps}}개 오퍼레이션",
          "AI 에이전트가 계획·배포할 수 있는 MCP 서버({{mcpTools}}개 도구)",
          "세계 지도 기반 웹 콘솔 CB-MapUI"
        ]
      },
      links: [
        { label: { en: "Architecture", ko: "아키텍처" }, url: "#architecture" },
        { label: { en: "Quick start", ko: "빠른 시작" }, url: "#quickstart" }
      ]
    },
    onk8s: {
      k8s: true,
      label: { en: "Runs on Kubernetes", ko: "Kubernetes 위에서 구동" },
      sub: { en: "Helm chart · or Docker Compose", ko: "Helm 차트 · 또는 Docker Compose" },
      chip: { en: "Helm", ko: "Helm" },
      how: { en: "DEPLOYMENT", ko: "배포 방식" },
      desc: {
        en: "CB-Tumblebug is deployed with Docker Compose or on Kubernetes. For Kubernetes, one Helm chart packages it with CB-Spider, etcd, PostgreSQL, OpenBao, MC-Terrarium, MapUI, the MCP server, and a Gateway API entry point; make k-up installs it and creates a local kind cluster when none is reachable.",
        ko: "CB-Tumblebug은 Docker Compose 또는 Kubernetes로 배포합니다. Kubernetes에서는 Helm 차트 하나에 CB-Spider, etcd, PostgreSQL, OpenBao, MC-Terrarium, MapUI, MCP 서버, Gateway API 진입점을 함께 담았고, make k-up으로 설치하며 접근 가능한 클러스터가 없으면 로컬 kind 클러스터를 만듭니다."
      },
      bullets: {
        en: [
          "Gateway API routes for the API, MapUI, and MCP",
          "Secrets in OpenBao, state in etcd and PostgreSQL",
          "The 10,456-VM lifecycle test ran on this Kubernetes deployment"
        ],
        ko: [
          "API, MapUI, MCP를 Gateway API 경로로 노출",
          "비밀값은 OpenBao, 상태는 etcd와 PostgreSQL에 저장",
          "10,456대 VM 수명주기 시험을 이 Kubernetes 배포에서 수행"
        ]
      },
      links: [
        { label: { en: "Helm chart guide", ko: "Helm 차트 가이드" }, url: REPO_TB + "deployments/helm/cb-tumblebug/README.md" },
        { label: { en: "Deployment architecture", ko: "배포 아키텍처" }, url: "#architecture" }
      ]
    },
    vm: {
      label: { en: "VM nodes", ko: "VM 노드" },
      sub: { en: "Infra · NodeGroup · Node", ko: "Infra · NodeGroup · Node" },
      matrix: ["VM (CPU)"],
      how: { en: "CSP API", ko: "CSP API" },
      desc: {
        en: "An Infra is one logical group of VMs that can span clouds and regions. You describe node groups (spec, image, count); CB-Tumblebug creates them in parallel and tracks their state as one unit.",
        ko: "Infra는 여러 클라우드와 리전에 걸칠 수 있는 VM의 논리 묶음입니다. 노드 그룹(사양, 이미지, 대수)을 기술하면 CB-Tumblebug이 병렬로 생성하고 하나의 단위로 상태를 관리합니다."
      },
      bullets: {
        en: [
          "Spec recommendation by price, performance, and location",
          "Review before creation: availability, compatibility, quota",
          "Scale out, suspend, resume, and terminate together"
        ],
        ko: ["가격·성능·위치 기준 사양 추천", "생성 전 검토: 가용성, 호환성, 쿼터", "확장·일시중지·재개·종료를 한 번에"]
      },
      links: [
        guideLink("infra-provisioning.md", "Infra provisioning guide", "Infra 프로비저닝 가이드"),
        guideLink("infra-resource-model-and-lifecycle-management.md", "Resource model & lifecycle", "자원 모델과 수명주기")
      ]
    },
    gpu: {
      label: { en: "GPU nodes", ko: "GPU 노드" },
      sub: { en: "NVIDIA · AMD", ko: "NVIDIA · AMD" },
      matrix: ["GPU: NVIDIA", "GPU: AMD"],
      how: { en: "CSP API + SSH", ko: "CSP API + SSH" },
      desc: {
        en: "GPU instances come from the same spec catalog ({{gpuSpecs}} GPU SKUs) and are created like any other node. Drivers come from a GPU-ready image or from an install script run over SSH.",
        ko: "GPU 인스턴스도 같은 사양 카탈로그({{gpuSpecs}}개 GPU SKU)에서 고르고 일반 노드와 같은 방식으로 생성합니다. 드라이버는 GPU용 이미지를 쓰거나 SSH로 설치 스크립트를 실행해 준비합니다."
      },
      bullets: {
        en: [
          "Filter specs by GPU model, count, and memory",
          "installGpuDriver.sh: NVIDIA driver, CUDA, container toolkit, or AMD ROCm",
          "Use-case scripts for vLLM, Ollama, KServe, and Ray"
        ],
        ko: [
          "GPU 모델·개수·메모리로 사양 필터링",
          "installGpuDriver.sh: NVIDIA 드라이버, CUDA, 컨테이너 툴킷 또는 AMD ROCm",
          "vLLM, Ollama, KServe, Ray 유스케이스 스크립트"
        ]
      },
      links: [
        guideLink("spec-image-recommendation.md", "Spec & image recommendation", "사양·이미지 추천"),
        useCaseLink("llm-serving.md", "LLM serving guide", "LLM 서빙 가이드"),
        useCaseLink("hermes-agent.md", "Hermes Agent PoC", "Hermes Agent PoC"),
        { label: { en: "GPU & AIDC section", ko: "GPU·AIDC 섹션" }, url: "#ai-gpu" }
      ]
    },
    images: {
      label: { en: "Images", ko: "이미지" },
      sub: { en: "CSP images · custom images", ko: "CSP 이미지 · 커스텀 이미지" },
      chip: { en: "{{imagesShort}} images", ko: "{{imagesShort}} 이미지" },
      how: { en: "CATALOG + SNAPSHOT", ko: "카탈로그 + 스냅샷" },
      desc: {
        en: "Pick from {{images}} catalogued CSP images matched to the chosen spec, or snapshot a configured node into a custom image and start new nodes from it.",
        ko: "선택한 사양에 맞는 {{images}}개 CSP 이미지 중에서 고르거나, 설정을 마친 노드를 스냅샷해 커스텀 이미지로 만들고 새 노드에 재사용합니다."
      },
      bullets: {
        en: [
          "Image search filtered by spec, OS, and architecture",
          "Custom image from a running node (cloud-agnostic workflow)",
          "Existing CSP custom images can be registered"
        ],
        ko: [
          "사양·OS·아키텍처 기준 이미지 검색",
          "구동 중인 노드에서 커스텀 이미지 생성(클라우드 공통 절차)",
          "CSP에 이미 있는 커스텀 이미지 등록"
        ]
      },
      links: [guideLink("cloud-agnostic-image.md", "Cloud-agnostic image guide", "Cloud-Agnostic 이미지 가이드")]
    },
    sshops: {
      label: { en: "SSH operations", ko: "SSH 기반 작업" },
      sub: { en: "Remote command · init script · files", ko: "원격 명령 · 초기화 스크립트 · 파일" },
      chip: { en: "SSH", ko: "SSH" },
      chipTone: "ssh",
      how: { en: "SSH (BASTION WHEN PRIVATE)", ko: "SSH (사설 노드는 BASTION 경유)" },
      desc: {
        en: "Once nodes are up, CB-Tumblebug reaches them over SSH to run commands, transfer files, and apply init or post-deployment scripts. This is how GPU drivers, Kubernetes, and applications get installed.",
        ko: "노드가 올라오면 CB-Tumblebug이 SSH로 접속해 명령 실행, 파일 전송, 초기화·배포 후 스크립트를 수행합니다. GPU 드라이버, Kubernetes, 애플리케이션 설치가 모두 이 경로로 이뤄집니다."
      },
      bullets: {
        en: [
          "Run a command on one node, a node group, or the whole Infra",
          "Init script templates at first boot; post-deployment scripts after creation",
          "File transfer to nodes (up to 50 MB per file)"
        ],
        ko: [
          "노드 하나, 노드 그룹, Infra 전체에 명령 실행",
          "첫 부팅 시 초기화 스크립트 템플릿, 생성 후 배포 후 스크립트",
          "노드로 파일 전송(파일당 최대 50MB)"
        ]
      },
      links: [
        guideLink("remote-command-and-file-transfer.md", "Remote command & file transfer", "원격 명령·파일 전송"),
        guideLink("init-script.md", "Init script", "초기화 스크립트")
      ]
    },
    vnet: {
      label: { en: "vNet / Subnet", ko: "vNet / Subnet" },
      sub: { en: "VPC network per region", ko: "리전별 VPC 네트워크" },
      matrix: ["Virtual Network"],
      how: { en: "CSP API", ko: "CSP API" },
      desc: {
        en: "The network is created automatically the first time a region is used, with CIDRs allocated for you, and shared by Infras created later.",
        ko: "리전을 처음 사용할 때 네트워크가 자동으로 생성되고 CIDR도 자동 할당되며, 이후 만드는 Infra가 함께 사용합니다."
      },
      bullets: {
        en: [
          "Created on demand by dynamic provisioning, reused afterwards",
          "Or define your own vNet and subnets",
          "Existing CSP networks can be registered"
        ],
        ko: ["동적 프로비저닝이 필요할 때 생성하고 이후 재사용", "직접 vNet과 서브넷을 정의하는 것도 가능", "CSP에 이미 있는 네트워크 등록"]
      },
      links: [
        guideLink("shared-resource-management.md", "Shared resources", "공유 자원"),
        guideLink("network-status-management.md", "Network status", "네트워크 상태 관리")
      ]
    },
    sg: {
      label: { en: "Security Group", ko: "보안 그룹" },
      sub: { en: "Firewall rules", ko: "방화벽 규칙" },
      matrix: ["Security Group"],
      how: { en: "CSP API", ko: "CSP API" },
      desc: {
        en: "Firewall rules for the nodes, created together with the shared network and managed through one API on every cloud.",
        ko: "노드에 적용되는 방화벽 규칙입니다. 공유 네트워크와 함께 생성되며 모든 클라우드에서 같은 API로 관리합니다."
      },
      bullets: {
        en: ["Default group prepared per region", "Add or remove rules after creation"],
        ko: ["리전별 기본 그룹 자동 준비", "생성 후 규칙 추가·삭제"]
      },
      links: [guideLink("shared-resource-management.md", "Shared resources", "공유 자원")]
    },
    sshkey: {
      label: { en: "SSH Key", ko: "SSH 키" },
      sub: { en: "Key pair per region", ko: "리전별 키 페어" },
      matrix: ["SSH Key"],
      how: { en: "CSP API", ko: "CSP API" },
      desc: {
        en: "A key pair is generated and registered with each cloud so that CB-Tumblebug, and you, can reach the nodes.",
        ko: "키 페어를 생성해 각 클라우드에 등록하며, CB-Tumblebug과 사용자가 노드에 접속할 때 사용합니다."
      },
      bullets: {
        en: ["Created with the other shared resources", "Used by remote command and file transfer"],
        ko: ["다른 공유 자원과 함께 생성", "원격 명령과 파일 전송에 사용"]
      },
      links: [guideLink("shared-resource-management.md", "Shared resources", "공유 자원")]
    },
    disk: {
      label: { en: "Data Disk", ko: "데이터 디스크" },
      sub: { en: "Attach · detach · resize", ko: "연결 · 분리 · 확장" },
      matrix: ["Volume (Disk)"],
      how: { en: "CSP API", ko: "CSP API" },
      desc: {
        en: "Block volumes that are created on their own or with a node, then attached, detached, or enlarged.",
        ko: "블록 볼륨을 단독으로 또는 노드와 함께 만들고, 연결·분리·확장할 수 있습니다."
      },
      bullets: {
        en: ["Attach to and detach from running nodes", "A node snapshot also captures its data disks"],
        ko: ["구동 중인 노드에 연결·분리", "노드 스냅샷 시 데이터 디스크도 함께 생성"]
      },
      links: []
    },
    k8svm: {
      k8s: true,
      label: { en: "Kubernetes on VMs", ko: "VM 기반 Kubernetes" },
      sub: { en: "kubeadm over SSH, on the nodes below", ko: "아래 노드에 SSH로 kubeadm 구성" },
      chip: { en: "SSH · kubeadm", ko: "SSH · kubeadm" },
      chipTone: "ssh",
      how: { en: "SSH SCRIPTS", ko: "SSH 스크립트" },
      desc: {
        en: "Build your own cluster on the nodes CB-Tumblebug created, across clouds if you need to. One script sets up the control plane, another joins the workers, and both run through remote command.",
        ko: "CB-Tumblebug이 만든 노드 위에 직접 클러스터를 구성합니다. 필요하면 여러 클라우드에 걸쳐 구성할 수 있습니다. 컨트롤 플레인 구성 스크립트와 워커 참여 스크립트를 원격 명령으로 실행합니다."
      },
      bullets: {
        en: [
          "k8s-control-plane-setup.sh and k8s-worker-setup.sh (kubeadm, Flannel)",
          "WireGuard mesh script for nodes in different clouds",
          "GPU mode adds the NVIDIA GPU Operator for LLM serving"
        ],
        ko: [
          "k8s-control-plane-setup.sh, k8s-worker-setup.sh (kubeadm, Flannel)",
          "서로 다른 클라우드의 노드를 잇는 WireGuard 메시 스크립트",
          "GPU 모드에서는 LLM 서빙용 NVIDIA GPU Operator 추가"
        ]
      },
      links: [
        useCaseLink("kubernetes-multicloud-cluster.md", "Multi-Cloud K8s guide", "멀티클라우드 K8s 가이드"),
        { label: { en: "Kubernetes use-case scripts", ko: "Kubernetes 유스케이스 스크립트" }, url: TB_TREE + "scripts/usecases/k8s" },
        { label: { en: "Use case walkthroughs", ko: "유스케이스 영상" }, url: "#demos" }
      ]
    },
    mk8s: {
      k8s: true,
      label: { en: "Managed Kubernetes", ko: "관리형 Kubernetes" },
      sub: { en: "EKS · AKS · GKE · ACK · TKE · IKS · NKS", ko: "EKS · AKS · GKE · ACK · TKE · IKS · NKS" },
      matrix: ["Kubernetes"],
      extra: {
        en: ["Control plane run by the CSP", "Node groups · autoscaling", "Upgrade · access token", "CSI storage classes"],
        ko: ["컨트롤 플레인은 CSP가 운영", "노드 그룹 · 오토스케일링", "업그레이드 · 접근 토큰", "CSI 스토리지 클래스"]
      },
      how: { en: "CSP API", ko: "CSP API" },
      desc: {
        en: "Create the cloud's own managed cluster directly. The CSP runs the control plane; node groups, autoscaling, and upgrades go through one K8sCluster API.",
        ko: "클라우드의 관리형 클러스터를 직접 생성합니다. 컨트롤 플레인은 CSP가 운영하고, 노드 그룹·오토스케일링·업그레이드는 K8sCluster API 하나로 처리합니다."
      },
      bullets: {
        en: [
          "Create, upgrade, and delete clusters; add or remove node groups",
          "Turn autoscaling on or off and change its size range",
          "Access token and CSI storage class lookup for workloads"
        ],
        ko: [
          "클러스터 생성·업그레이드·삭제, 노드 그룹 추가·삭제",
          "오토스케일링 켜기·끄기와 크기 범위 변경",
          "워크로드용 접근 토큰과 CSI 스토리지 클래스 조회"
        ]
      },
      links: []
    },
    nlb: {
      label: { en: "NLB (L4)", ko: "NLB (L4)" },
      sub: { en: "CSP-native load balancer", ko: "CSP 기본 로드밸런서" },
      matrix: ["NLB (L4)"],
      how: { en: "CSP API", ko: "CSP API" },
      desc: {
        en: "Attach the cloud's own L4 load balancer to a node group of an Infra, with listener, target port, and health check.",
        ko: "Infra의 노드 그룹 앞에 해당 클라우드의 L4 로드밸런서를 붙입니다. 리스너, 대상 포트, 헬스 체크를 함께 설정합니다."
      },
      bullets: {
        en: ["Add or remove target nodes later", "Health status query per load balancer"],
        ko: ["대상 노드를 나중에 추가·제거", "로드밸런서별 상태 조회"]
      },
      links: []
    },
    gnlb: {
      label: { en: "Global NLB", ko: "글로벌 NLB" },
      sub: { en: "HAProxy across clouds", ko: "여러 클라우드를 잇는 HAProxy" },
      chip: { en: "PoC", ko: "PoC" },
      chipTone: "poc",
      how: { en: "SSH · HAPROXY", ko: "SSH · HAPROXY" },
      desc: {
        en: "For traffic that spans clouds and regions, CB-Tumblebug adds a small HAProxy node, placed for low latency to the targets, and registers nodes of the Infra behind it. This is a proof of concept.",
        ko: "여러 클라우드와 리전에 걸친 트래픽을 위해, CB-Tumblebug이 대상 노드와 지연이 작은 위치에 소형 HAProxy 노드를 추가하고 Infra의 노드를 그 뒤에 등록합니다. 현재 개념 검증(PoC) 단계입니다."
      },
      bullets: {
        en: ["One call: POST …/infra/{infraId}/mcSwNlb", "HAProxy is installed and configured by scripts over SSH"],
        ko: ["호출 한 번: POST …/infra/{infraId}/mcSwNlb", "HAProxy는 SSH 스크립트로 설치·설정"]
      },
      links: [{ label: { en: "NLB scripts", ko: "NLB 스크립트" }, url: TB_TREE + "scripts/nlb" }]
    },
    dns: {
      label: { en: "DNS (Route53)", ko: "DNS (Route53)" },
      sub: { en: "Names for nodes and services", ko: "노드·서비스에 도메인 이름 지정" },
      chip: { en: "AWS Route53", ko: "AWS Route53" },
      how: { en: "AWS ROUTE53 API", ko: "AWS ROUTE53 API" },
      desc: {
        en: "Give a service a name. Records are managed on AWS Route53 and can point to nodes on any cloud; the IPs are resolved from the Infra for you.",
        ko: "서비스에 이름을 붙입니다. 레코드는 AWS Route53에서 관리하며 어느 클라우드의 노드든 가리킬 수 있고, IP는 Infra에서 자동으로 조회합니다."
      },
      bullets: {
        en: [
          "Choose targets by Infra or by node labels",
          "Geoproximity routing for location-aware traffic",
          "Hosted zone lookup and bulk record cleanup"
        ],
        ko: ["Infra 단위 또는 노드 레이블로 대상 선택", "위치 기반 트래픽 분산(geoproximity 라우팅)", "호스티드 존 조회와 레코드 일괄 정리"]
      },
      links: [guideLink("global-dns-management.md", "Global DNS guide", "글로벌 DNS 가이드")]
    },
    objstore: {
      label: { en: "Object Storage", ko: "오브젝트 스토리지" },
      sub: { en: "Buckets on each cloud", ko: "클라우드별 버킷" },
      matrix: ["Object Storage"],
      how: { en: "CSP API", ko: "CSP API" },
      desc: {
        en: "Create and manage buckets on each cloud's object storage through one API, for models, datasets, backups, and artifacts.",
        ko: "각 클라우드의 오브젝트 스토리지에 버킷을 만들고 관리합니다. 모델, 데이터셋, 백업, 산출물 보관에 씁니다."
      },
      bullets: {
        en: ["Create, inspect, and delete buckets", "Per-CSP support lookup before you choose"],
        ko: ["버킷 생성·조회·삭제", "선택 전 CSP별 지원 여부 조회"]
      },
      links: [guideLink("storage-status-management.md", "Object storage status", "오브젝트 스토리지 상태 관리")]
    },
    rdb: {
      label: { en: "Managed RDB", ko: "관리형 RDB" },
      sub: { en: "MySQL · MariaDB", ko: "MySQL · MariaDB" },
      matrix: ["RDBMS (MySQL)", "RDBMS (MariaDB)"],
      how: { en: "CSP API", ko: "CSP API" },
      desc: {
        en: "Create the cloud's managed database service (for example Amazon RDS) from the same API, with CSP-specific defaults filled in.",
        ko: "같은 API로 클라우드의 관리형 데이터베이스(예: Amazon RDS)를 생성합니다. CSP별 기본값은 자동으로 채워집니다."
      },
      bullets: {
        en: [
          "Capability lookup and request validation before creation",
          "Instance lifecycle and logical database management",
          "Uses the vNet subnets and security group you already have"
        ],
        ko: ["생성 전 기능 조회와 요청 검증", "인스턴스 수명주기와 논리 데이터베이스 관리", "기존 vNet 서브넷과 보안 그룹을 사용"]
      },
      links: [guideLink("rdbms-management.md", "RDBMS guide", "RDBMS 가이드")]
    }
  };

  /* Scenario steps name the blocks they involve; the map highlights and numbers them in that order. */
  const CMAP_SCENARIOS = [
    {
      id: "all",
      overview: true,
      via: ["api", "ssh"],
      label: { en: "Whole map", ko: "전체 보기" },
      title: { en: "From base resources to a running service", ko: "기반 자원부터 서비스까지" },
      desc: {
        en: "CB-Tumblebug creates multi-cloud infrastructure in layers and operates it as one unit. Each block shows how it is provided and on how many CSPs it is available.",
        ko: "CB-Tumblebug은 멀티클라우드 인프라를 층별로 만들고 하나의 단위로 운영합니다. 각 블록에는 제공 방식과 지원 CSP 수가 표시됩니다."
      },
      steps: [
        {
          nodes: ["vnet", "sg", "sshkey", "disk"],
          text: {
            en: "Base resources: network, security group, SSH key, and disks, prepared per region.",
            ko: "기반 자원: 네트워크, 보안 그룹, SSH 키, 디스크를 리전별로 준비합니다."
          }
        },
        {
          nodes: ["vm", "gpu", "images", "sshops"],
          text: {
            en: "Infra: VM and GPU nodes created from catalog specs and images, then configured over SSH.",
            ko: "Infra: 카탈로그의 사양과 이미지로 VM·GPU 노드를 만들고 SSH로 설정합니다."
          }
        },
        {
          nodes: ["k8svm", "mk8s"],
          text: {
            en: "Kubernetes: a cluster on those nodes, or the cloud's managed service.",
            ko: "Kubernetes: 그 노드 위에 클러스터를 구성하거나 클라우드의 관리형 서비스를 사용합니다."
          }
        },
        {
          nodes: ["nlb", "gnlb", "dns"],
          text: {
            en: "Traffic path: load balancers and a DNS name in front of the service.",
            ko: "트래픽 경로: 서비스 앞에 로드밸런서와 도메인 이름을 둡니다."
          }
        },
        {
          nodes: ["objstore", "rdb"],
          text: {
            en: "Managed services: object storage and databases next to the compute.",
            ko: "관리형 서비스: 컴퓨트 옆에 오브젝트 스토리지와 데이터베이스를 둡니다."
          }
        }
      ]
    },
    {
      id: "vm",
      via: ["api", "ssh"],
      label: { en: "VM infra", ko: "VM 인프라" },
      title: { en: "Multi-cloud VM infrastructure as one unit", ko: "하나의 단위로 다루는 멀티클라우드 VM 인프라" },
      desc: {
        en: "The core flow: describe node groups, and CB-Tumblebug creates them across clouds and regions as one Infra.",
        ko: "기본 흐름입니다. 노드 그룹을 기술하면 CB-Tumblebug이 여러 클라우드와 리전에 걸쳐 하나의 Infra로 생성합니다."
      },
      steps: [
        {
          nodes: ["vnet", "sg", "sshkey"],
          text: {
            en: "Network, security group, and SSH key are prepared in each region, or reused.",
            ko: "리전마다 네트워크, 보안 그룹, SSH 키를 준비하거나 기존 것을 재사용합니다."
          }
        },
        {
          nodes: ["vm", "images"],
          text: {
            en: "VM nodes are created in parallel from recommended specs and images.",
            ko: "추천받은 사양과 이미지로 VM 노드를 병렬로 생성합니다."
          }
        },
        {
          nodes: ["sshops"],
          text: {
            en: "Commands and scripts run over SSH to install and configure software.",
            ko: "SSH로 명령과 스크립트를 실행해 소프트웨어를 설치하고 설정합니다."
          }
        },
        {
          nodes: ["disk"],
          text: {
            en: "Data disks are attached as needed; the Infra scales, suspends, and resumes together.",
            ko: "필요하면 데이터 디스크를 연결하고, Infra 전체를 함께 확장·일시중지·재개합니다."
          }
        }
      ]
    },
    {
      id: "gpu",
      via: ["api", "ssh"],
      label: { en: "GPU infra", ko: "GPU 인프라" },
      title: { en: "GPU nodes ready for AI workloads", ko: "AI 워크로드를 바로 올릴 수 있는 GPU 노드" },
      desc: {
        en: "Find GPU capacity across clouds, then get drivers and serving stacks in place without logging in by hand.",
        ko: "여러 클라우드에서 GPU 자원을 찾고, 직접 로그인하지 않고도 드라이버와 서빙 환경까지 갖춥니다."
      },
      steps: [
        {
          nodes: ["gpu"],
          text: {
            en: "Pick a GPU spec from the catalog by model, count, and price.",
            ko: "카탈로그에서 모델·개수·가격으로 GPU 사양을 고릅니다."
          }
        },
        {
          nodes: ["images"],
          text: { en: "Choose a GPU-ready image, or a plain OS image.", ko: "GPU용 이미지나 일반 OS 이미지를 선택합니다." }
        },
        {
          nodes: ["vnet", "sg", "sshkey"],
          text: {
            en: "Nodes are created with their network, security group, and key.",
            ko: "네트워크, 보안 그룹, 키와 함께 노드를 생성합니다."
          }
        },
        {
          nodes: ["sshops"],
          text: { en: "Drivers and model servers are installed over SSH.", ko: "드라이버와 모델 서버를 SSH로 설치합니다." }
        }
      ]
    },
    {
      id: "k8s",
      via: ["api", "ssh"],
      label: { en: "Kubernetes clusters", ko: "Kubernetes 클러스터" },
      title: { en: "A cluster on your nodes, or a managed one", ko: "노드 위에 직접 구성하거나, 관리형으로 생성" },
      desc: {
        en: "Two ways to get a cluster, depending on who should run the control plane.",
        ko: "컨트롤 플레인을 누가 운영할지에 따라 두 가지 방법이 있습니다."
      },
      steps: [
        {
          nodes: ["vnet", "sg"],
          text: {
            en: "Network and security group are prepared in the target regions.",
            ko: "대상 리전에 네트워크와 보안 그룹을 준비합니다."
          }
        },
        {
          nodes: ["mk8s"],
          text: {
            en: "Managed: the K8sCluster API creates EKS, AKS, GKE, or another managed cluster directly.",
            ko: "관리형: K8sCluster API로 EKS, AKS, GKE 등 관리형 클러스터를 바로 생성합니다."
          }
        },
        {
          nodes: ["vm", "sshops", "k8svm"],
          text: {
            en: "Self-managed: VM nodes are created, then kubeadm scripts run over SSH to form the cluster.",
            ko: "직접 구성: VM 노드를 만든 뒤 SSH로 kubeadm 스크립트를 실행해 클러스터를 구성합니다."
          }
        }
      ]
    },
    {
      id: "expose",
      via: ["api", "ssh"],
      label: { en: "Expose a service", ko: "서비스 노출" },
      title: { en: "From running nodes to a public name", ko: "구동 중인 노드에서 공개 도메인까지" },
      desc: {
        en: "Put load balancing and a DNS name in front of whatever runs on the Infra.",
        ko: "Infra에서 구동 중인 서비스 앞에 로드밸런싱과 도메인 이름을 붙입니다."
      },
      steps: [
        {
          nodes: ["vm", "gpu"],
          text: { en: "A service is running on the nodes of an Infra.", ko: "Infra의 노드에서 서비스가 구동 중입니다." }
        },
        {
          nodes: ["nlb"],
          text: {
            en: "An NLB (L4) balances a node group inside one cloud region.",
            ko: "NLB(L4)가 한 클라우드 리전 안의 노드 그룹에 부하를 분산합니다."
          }
        },
        {
          nodes: ["gnlb"],
          text: {
            en: "A global NLB on HAProxy spreads traffic across clouds (PoC).",
            ko: "HAProxy 기반 글로벌 NLB가 여러 클라우드로 트래픽을 분산합니다(PoC)."
          }
        },
        {
          nodes: ["dns"],
          text: { en: "A Route53 record gives it a name.", ko: "Route53 레코드로 도메인 이름을 지정합니다." }
        }
      ]
    },
    {
      id: "data",
      via: ["api"],
      label: { en: "Data services", ko: "데이터 서비스" },
      title: { en: "Storage and databases next to the compute", ko: "컴퓨트 옆에 두는 스토리지와 데이터베이스" },
      desc: {
        en: "Managed services from each cloud, created through the same API as the nodes.",
        ko: "각 클라우드의 관리형 서비스를 노드와 같은 API로 생성합니다."
      },
      steps: [
        {
          nodes: ["objstore"],
          text: { en: "Create object storage buckets.", ko: "오브젝트 스토리지 버킷을 생성합니다." }
        },
        {
          nodes: ["rdb", "vnet", "sg"],
          text: {
            en: "Create a managed MySQL or MariaDB instance on your vNet and security group.",
            ko: "기존 vNet과 보안 그룹 위에 관리형 MySQL 또는 MariaDB 인스턴스를 생성합니다."
          }
        },
        {
          nodes: ["vm", "gpu"],
          text: { en: "Workloads on the Infra use them.", ko: "Infra의 워크로드가 이를 사용합니다." }
        }
      ]
    },
    {
      id: "deploy",
      via: [],
      label: { en: "Deployment", ko: "배포 방식" },
      title: { en: "Run the control plane your way", ko: "원하는 방식으로 컨트롤 플레인 구동" },
      desc: {
        en: "CB-Tumblebug starts with Docker Compose for a quick setup, or installs on Kubernetes from a Helm chart.",
        ko: "CB-Tumblebug은 Docker Compose로 빠르게 시작하거나, Helm 차트로 Kubernetes에 설치할 수 있습니다."
      },
      steps: [
        {
          nodes: ["onk8s"],
          text: {
            en: "Start it with Docker Compose (make up), or on Kubernetes with the Helm chart (make k-up).",
            ko: "Docker Compose(make up)로 시작하거나, Helm 차트(make k-up)로 Kubernetes에 올립니다."
          }
        },
        {
          nodes: ["tb"],
          text: {
            en: "The API, MapUI, and MCP endpoint come up.",
            ko: "API, MapUI, MCP 엔드포인트가 올라옵니다."
          }
        },
        {
          nodes: [],
          text: {
            en: "Register cloud credentials and load the catalog (make init); then it can provision the right side.",
            ko: "클라우드 자격 증명을 등록하고 카탈로그를 적재하면(make init), 오른쪽의 자원을 프로비저닝할 수 있습니다."
          }
        }
      ]
    }
  ];

  /* =========================================================================
   * 6. Application State & Renderers
   * ========================================================================= */
  let currentLang = localStorage.getItem("cb-lang") === "ko" ? "ko" : "en";
  let activeHeroPreset = "gpu";
  let activeDemoId = "llm";
  let activeDemoChapter = 0;
  let activeDemoSpeed = 1;
  let activeArchId = "tb";
  let activeFlowFilter = "all";
  let activeCatView = "csp";
  let activeCatMetric = "specs";
  let activeCatCsp = "azure";
  let activeResFilter = "all";
  let activeDocCat = "features";
  let activeCmapScenario = "all";
  let activeCmapNode = "";

  function applyLiveStatElements(tokens) {
    const mapHtml = {
      "tag.tb": `CB-Tumblebug ${tokens.tbVersion}`,
      "tag.sp": `CB-Spider ${tokens.spVersion}`,
      "metric.csps": `${tokens.cspCount}<span>+</span> CSPs`,
      "metric.catalog": `${tokens.specsShort} <span>/</span> ${tokens.imagesShort}`,
      "metric.scale": `${tokens.totalRegions}<span>+</span> / 10k`,
      "metric.longevity": `${tokens.combinedCommitsShort}<span>+</span> · ${tokens.years}y`,
      "metric.apis": `${tokens.openapiOps} <span>/</span> ${tokens.mcpTools}`,
      "badge.mcp": `${tokens.mcpTools} MCP Tools`,
      "badge.openapi": `${tokens.openapiOps} OpenAPI`,
      "badge.specs": `${tokens.specsShort} Specs`,
      "badge.regions": `${tokens.totalRegions}+ Regions`,
      "cat.specs": tokens.specs,
      "cat.gpus": tokens.gpuSpecs,
      "cat.images": tokens.images,
      "cat.latency": tokens.latencyPairs,
      "cat.source": `assets.dump.gz (${tokens.snapshotDate}) · ${tokens.cspCount} CSPs`,
      "tl.latest": `${tokens.currentYear} · ${tokens.tbVersion} (Jasmine)`,
      "foot.copy": `© 2019–${tokens.currentYear} Cloud-Barista Community Contributors. Apache License 2.0.`,
      "foot.versions": `CB-Tumblebug ${tokens.tbVersion} · CB-Spider ${tokens.spVersion}`
    };

    document.querySelectorAll("[data-stat]").forEach((el) => {
      const key = el.getAttribute("data-stat");
      if (key && key in mapHtml) {
        el.innerHTML = mapHtml[key];
      }
    });
  }

  function applyStaticI18n(tokens) {
    document.documentElement.lang = currentLang;
    const dict = I18N[currentLang];
    document.querySelectorAll("[data-i18n]").forEach((el) => {
      const key = el.getAttribute("data-i18n");
      if (dict[key]) {
        el.textContent = interpolate(dict[key], tokens);
      }
    });

    const enEl = document.getElementById("langEn");
    const krEl = document.getElementById("langKr");
    if (enEl && krEl) {
      enEl.classList.toggle("active", currentLang === "en");
      krEl.classList.toggle("active", currentLang === "ko");
    }
  }

  function renderArchDiagram(tokens) {
    const shell = document.getElementById("arch-diagram-shell");
    if (!shell) return;

    const ko = currentLang === "ko";
    const fClass = (flow) => {
      if (activeFlowFilter === "all") return "svg-flow";
      return activeFlowFilter === flow ? "svg-flow highlighted" : "svg-flow dimmed";
    };
    const nClass = (id) => (activeArchId === id ? "svg-node active" : "svg-node");

    shell.innerHTML = `
      <svg class="arch-svg" viewBox="0 0 1160 548" role="img" aria-label="CB-Tumblebug Kubernetes Architecture">
        <defs>
          <marker id="arr-rest" viewBox="0 0 10 10" refX="8" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse">
            <path d="M 0 1 L 10 5 L 0 9 z" fill="#38bdf8" />
          </marker>
          <marker id="arr-mcp" viewBox="0 0 10 10" refX="8" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse">
            <path d="M 0 1 L 10 5 L 0 9 z" fill="#a78bfa" />
          </marker>
          <marker id="arr-direct" viewBox="0 0 10 10" refX="8" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse">
            <path d="M 0 1 L 10 5 L 0 9 z" fill="#f59e0b" />
          </marker>
          <marker id="arr-spider" viewBox="0 0 10 10" refX="8" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse">
            <path d="M 0 1 L 10 5 L 0 9 z" fill="#34d399" />
          </marker>
          <marker id="arr-terrarium" viewBox="0 0 10 10" refX="8" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse">
            <path d="M 0 1 L 10 5 L 0 9 z" fill="#ec4899" />
          </marker>
          <marker id="arr-secret" viewBox="0 0 10 10" refX="8" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse">
            <path d="M 0 1 L 10 5 L 0 9 z" fill="#fb7185" />
          </marker>
        </defs>

        <!-- Zone 1: External Clients -->
        <rect x="8" y="22" width="150" height="514" rx="14" fill="rgba(15,23,42,0.45)" stroke="rgba(148,163,184,0.28)" stroke-dasharray="5 4" />
        <text x="83" y="45" fill="#94a3b8" font-size="11.5" font-weight="700" text-anchor="middle">${ko ? "외부 클라이언트" : "External Clients"}</text>

        <!-- Zone 2: Kubernetes Cluster -->
        <rect x="178" y="22" width="756" height="514" rx="16" fill="rgba(14,165,233,0.04)" stroke="rgba(56,189,248,0.48)" stroke-width="1.6" />
        <rect x="194" y="10" width="240" height="24" rx="12" fill="#1d4ed8" />
        <text x="314" y="26" fill="#ffffff" font-size="11.5" font-weight="700" font-family="JetBrains Mono, monospace" text-anchor="middle">☸ Kubernetes Cluster (make k-up)</text>

        <!-- Swimlane Titles inside K8s -->
        <text x="284" y="54" fill="#7dd3fc" font-size="11" font-weight="700" text-anchor="middle">${ko ? "① 인그레스 & MCP 거버넌스" : "① Ingress & MCP Governance"}</text>
        <text x="548" y="54" fill="#7dd3fc" font-size="11" font-weight="700" text-anchor="middle">${ko ? "② UI · 코어 서버 · 상태/시크릿 저장소" : "② UI · Core Server · State / Secrets"}</text>
        <text x="820" y="54" fill="#7dd3fc" font-size="11" font-weight="700" text-anchor="middle">${ko ? "③ 3-Path 클라우드 실행 계층" : "③ 3-Path Cloud Execution"}</text>

        <!-- Zone 3: Connected Multi-Cloud -->
        <rect x="954" y="22" width="198" height="514" rx="16" fill="rgba(245,158,11,0.04)" stroke="rgba(245,158,11,0.45)" stroke-width="1.5" />
        <text x="1053" y="46" fill="#fbbf24" font-size="11.5" font-weight="700" text-anchor="middle">${ko ? "연결된 멀티클라우드 (10 CSP)" : "Connected Multi-Cloud (10 CSPs)"}</text>

        <!-- ================= FLOW ARROWS ================= -->
        <!-- REST: Operators -> Gateway -->
        <path class="${fClass("rest")}" d="M 146 146 L 194 146" fill="none" stroke="#38bdf8" stroke-width="2" marker-end="url(#arr-rest)" />
        <!-- REST: Gateway -> MapUI (/) -->
        <path class="${fClass("rest")}" d="M 374 126 L 392 126 L 392 104 L 410 104" fill="none" stroke="#38bdf8" stroke-width="2" marker-end="url(#arr-rest)" />
        <rect class="${fClass("rest")}" x="383" y="94" width="18" height="16" rx="5" fill="#0c4a6e" stroke="#38bdf8" stroke-width="1" />
        <text class="${fClass("rest")}" x="392" y="106" fill="#bae6fd" font-size="10" font-family="JetBrains Mono, monospace" text-anchor="middle">/</text>
        <!-- REST: Gateway -> CB-TB (/tumblebug) -->
        <path class="${fClass("rest")}" d="M 374 164 L 392 164 L 392 204 L 410 204" fill="none" stroke="#38bdf8" stroke-width="2" marker-end="url(#arr-rest)" />
        <rect class="${fClass("rest")}" x="364" y="182" width="58" height="16" rx="5" fill="#0c4a6e" stroke="#38bdf8" stroke-width="1" />
        <text class="${fClass("rest")}" x="393" y="193" fill="#bae6fd" font-size="8.5" font-family="JetBrains Mono, monospace" text-anchor="middle">/tumblebug</text>
        <!-- REST: tb-mcp -> CB-TB -->
        <path class="${fClass("mcp")}" d="M 374 412 L 394 412 L 394 268 L 410 268" fill="none" stroke="#a78bfa" stroke-width="2" marker-end="url(#arr-mcp)" />
        <rect class="${fClass("mcp")}" x="369" y="328" width="50" height="16" rx="5" fill="#2e1065" stroke="#a78bfa" stroke-width="1" />
        <text class="${fClass("mcp")}" x="394" y="339" fill="#ddd6fe" font-size="8.5" font-family="JetBrains Mono, monospace" text-anchor="middle">REST</text>

        <!-- MCP: AI Agents -> Gateway -> agentgateway -> tb-mcp -->
        <path class="${fClass("mcp")}" d="M 146 352 L 166 352 L 166 172 L 194 172" fill="none" stroke="#a78bfa" stroke-width="2" marker-end="url(#arr-mcp)" />
        <path class="${fClass("mcp")}" d="M 284 196 L 284 242" fill="none" stroke="#a78bfa" stroke-width="2" marker-end="url(#arr-mcp)" />
        <rect class="${fClass("mcp")}" x="266" y="210" width="36" height="16" rx="5" fill="#2e1065" stroke="#a78bfa" stroke-width="1" />
        <text class="${fClass("mcp")}" x="284" y="221" fill="#ddd6fe" font-size="8.5" font-family="JetBrains Mono, monospace" text-anchor="middle">/mcp</text>
        <path class="${fClass("mcp")}" d="M 284 332 L 284 364" fill="none" stroke="#a78bfa" stroke-width="2" marker-end="url(#arr-mcp)" />

        <!-- Core <-> etcd & Postgres & OpenBao -->
        <path class="${fClass("rest")}" d="M 456 322 L 456 364" fill="none" stroke="#a78bfa" stroke-width="1.8" marker-start="url(#arr-mcp)" marker-end="url(#arr-mcp)" />
        <path class="${fClass("rest")}" d="M 550 322 L 550 364" fill="none" stroke="#a78bfa" stroke-width="1.8" marker-start="url(#arr-mcp)" marker-end="url(#arr-mcp)" />
        <path class="${fClass("secret")}" d="M 644 322 L 644 364" fill="none" stroke="#fb7185" stroke-width="1.8" marker-end="url(#arr-secret)" />
        <!-- Dashed Secret: OpenBao -> mc-terrarium -->
        <path class="${fClass("secret")}" d="M 644 470 L 644 508 L 820 508 L 820 462" fill="none" stroke="#fb7185" stroke-width="2" stroke-dasharray="6 4" marker-end="url(#arr-secret)" />
        <rect class="${fClass("secret")}" x="668" y="498" width="132" height="18" rx="6" fill="#4c0519" stroke="#fb7185" stroke-width="1" />
        <text class="${fClass("secret")}" x="734" y="510" fill="#fecdd3" font-size="9" font-family="JetBrains Mono, monospace" text-anchor="middle">${ko ? "CSP 자격증명 직접 로드" : "Direct CSP Credentials"}</text>

        <!-- Path A: Direct SDK (Orange) -->
        <path class="${fClass("direct")}" d="M 686 212 L 704 212 L 704 114 L 722 114" fill="none" stroke="#f59e0b" stroke-width="2.2" marker-end="url(#arr-direct)" />
        <path class="${fClass("direct")}" d="M 916 114 L 950 114" fill="none" stroke="#f59e0b" stroke-width="2.2" marker-end="url(#arr-direct)" />

        <!-- Path B: CB-Spider (Green) -->
        <path class="${fClass("spider")}" d="M 686 254 L 722 254" fill="none" stroke="#34d399" stroke-width="2.2" marker-end="url(#arr-spider)" />
        <path class="${fClass("spider")}" d="M 916 254 L 950 254" fill="none" stroke="#34d399" stroke-width="2.2" marker-end="url(#arr-spider)" />

        <!-- Path C: MC-Terrarium (Magenta) -->
        <path class="${fClass("terrarium")}" d="M 686 292 L 704 292 L 704 410 L 722 410" fill="none" stroke="#ec4899" stroke-width="2.2" marker-end="url(#arr-terrarium)" />
        <path class="${fClass("terrarium")}" d="M 916 410 L 950 410" fill="none" stroke="#ec4899" stroke-width="2.2" marker-end="url(#arr-terrarium)" />

        <!-- ================= CLICKABLE NODES ================= -->
        <!-- External: Operators / Web -->
        <g class="${nClass("gateway")}" data-arch-node="gateway">
          <rect class="node-box" x="20" y="102" width="126" height="88" rx="11" fill="#0f172a" stroke="#38bdf8" stroke-width="1.5" />
          <text x="83" y="128" fill="#f1f5f9" font-size="12" font-weight="700" text-anchor="middle">${ko ? "운영자 / 웹" : "Operators / Web"}</text>
          <text x="83" y="148" fill="#94a3b8" font-size="10" text-anchor="middle">${ko ? "브라우저 · CLI" : "Browser · CLI"}</text>
          <text x="83" y="167" fill="#7dd3fc" font-size="10" font-family="JetBrains Mono, monospace" text-anchor="middle">:8080 / :8443</text>
        </g>

        <!-- External: AI Agents -->
        <g class="${nClass("mcp")}" data-arch-node="mcp">
          <rect class="node-box" x="20" y="308" width="126" height="88" rx="11" fill="#0f172a" stroke="#a78bfa" stroke-width="1.5" />
          <text x="83" y="334" fill="#f1f5f9" font-size="12" font-weight="700" text-anchor="middle">${ko ? "AI 에이전트" : "AI Agents"}</text>
          <text x="83" y="354" fill="#94a3b8" font-size="10" text-anchor="middle">Claude · IDE · Agent</text>
          <text x="83" y="373" fill="#c4b5fd" font-size="10" font-family="JetBrains Mono, monospace" text-anchor="middle">MCP + Bearer JWT</text>
        </g>

        <!-- Lane 1: Envoy Gateway -->
        <g class="${nClass("gateway")}" data-arch-node="gateway">
          <rect class="node-box" x="196" y="100" width="178" height="96" rx="12" fill="#0e1b33" stroke="#38bdf8" stroke-width="1.6" />
          <text x="208" y="124" fill="#e0f2fe" font-size="13" font-weight="800">Envoy Gateway</text>
          <text x="364" y="124" fill="#38bdf8" font-size="10" font-family="JetBrains Mono, monospace" text-anchor="end">:80/:443</text>
          <text x="208" y="146" fill="#94a3b8" font-size="10.5">${ko ? "단일 인그레스 (Gateway API)" : "Single-entry Gateway API"}</text>
          <text x="208" y="166" fill="#7dd3fc" font-size="10" font-family="JetBrains Mono, monospace">/ · /tumblebug · /mcp</text>
          <text x="208" y="184" fill="#64748b" font-size="9.5">TLS + TrafficPolicy</text>
        </g>

        <!-- Lane 1: agentgateway -->
        <g class="${nClass("mcp")}" data-arch-node="mcp">
          <rect class="node-box" x="196" y="244" width="178" height="88" rx="12" fill="#171430" stroke="#a78bfa" stroke-width="1.6" />
          <text x="208" y="268" fill="#ede9fe" font-size="13" font-weight="800">agentgateway</text>
          <text x="364" y="268" fill="#a78bfa" font-size="10" font-family="JetBrains Mono, monospace" text-anchor="end">:3000</text>
          <text x="208" y="290" fill="#94a3b8" font-size="10.5">${ko ? "MCP 전용 보안 프록시" : "Zero-trust MCP proxy"}</text>
          <text x="208" y="310" fill="#c4b5fd" font-size="10" font-family="JetBrains Mono, monospace">Strict JWT / JWKS</text>
        </g>

        <!-- Lane 1: tb-mcp server -->
        <g class="${nClass("mcp")}" data-arch-node="mcp">
          <rect class="node-box" x="196" y="366" width="178" height="92" rx="12" fill="#171430" stroke="#a78bfa" stroke-width="1.6" />
          <text x="208" y="390" fill="#ede9fe" font-size="13" font-weight="800">tb-mcp server</text>
          <text x="364" y="390" fill="#a78bfa" font-size="10" font-family="JetBrains Mono, monospace" text-anchor="end">:8000</text>
          <text x="208" y="411" fill="#94a3b8" font-size="10.5">FastMCP (${tokens.mcpTools} ${ko ? "도구" : "tools"})</text>
          <text x="208" y="431" fill="#c4b5fd" font-size="10">${ko ? "3단계 예산 한도 · HITL 승인" : "3-Tier Budget · HITL Gate"}</text>
          <text x="208" y="447" fill="#64748b" font-size="9.5">Secret Redaction</text>
        </g>

        <!-- Lane 2: cb-mapui -->
        <g class="${nClass("gateway")}" data-arch-node="gateway">
          <rect class="node-box" x="414" y="68" width="272" height="74" rx="12" fill="#0b2220" stroke="#34d399" stroke-width="1.6" />
          <text x="428" y="92" fill="#d1fae5" font-size="13" font-weight="800">cb-mapui</text>
          <text x="674" y="92" fill="#34d399" font-size="10" font-family="JetBrains Mono, monospace" text-anchor="end">:1324</text>
          <text x="428" y="112" fill="#94a3b8" font-size="10.5">${ko ? "글로벌 지도 기반 멀티클라우드 웹 콘솔" : "Global region map multi-cloud web console"}</text>
          <text x="428" y="129" fill="#6ee7b7" font-size="9.5" font-family="JetBrains Mono, monospace">Autopilot · Templates · Object Storage UI</text>
        </g>

        <!-- Lane 2: cb-tumblebug server -->
        <g class="${nClass("tb")}" data-arch-node="tb">
          <rect class="node-box" x="414" y="166" width="272" height="156" rx="13" fill="#0d1e3d" stroke="#38bdf8" stroke-width="2" />
          <text x="428" y="191" fill="#ffffff" font-size="14" font-weight="800">cb-tumblebug server</text>
          <rect x="628" y="176" width="46" height="18" rx="6" fill="#0284c7" />
          <text x="651" y="189" fill="#ffffff" font-size="10" font-weight="700" font-family="JetBrains Mono, monospace" text-anchor="middle">:1323</text>
          <text x="428" y="211" fill="#7dd3fc" font-size="10.5" font-weight="600">${ko ? "멀티클라우드 인프라 오케스트레이터" : "Multi-Cloud Infrastructure Orchestrator"}</text>
          <text x="428" y="232" fill="#cbd5e1" font-size="10.2">• ${ko ? "Infra · NodeGroup · K8s · Autopilot 오케스트레이션" : "Infra · NodeGroup · K8s · Autopilot Provision"}</text>
          <text x="428" y="250" fill="#cbd5e1" font-size="10.2">• ${ko ? "스펙·이미지 추천, 템플릿, 비용/예산 통제" : "Spec/Image Recommender · Templates · FinOps"}</text>
          <text x="428" y="268" fill="#cbd5e1" font-size="10.2">• ${ko ? "initScript 부트스트랩 · Bastion SSH 원격제어" : "initScript Bootstrap · Bastion SSH Execution"}</text>
          <text x="428" y="286" fill="#cbd5e1" font-size="10.2">• ${ko ? "인메모리 상태 저장소 (10k 노드 131ms 조회)" : "In-Memory Status Store (131ms @ 10k VMs)"}</text>
          <text x="428" y="304" fill="#cbd5e1" font-size="10.2">• ${ko ? "이원화 Notifier(ntfy) · Observability 연동" : "Dual Notifier (ntfy) · O11y Stack Control"}</text>
        </g>

        <!-- Lane 2 Bottom: etcd / PostgreSQL / OpenBao -->
        <g class="${nClass("backing")}" data-arch-node="backing">
          <rect class="node-box" x="414" y="366" width="84" height="104" rx="11" fill="#171430" stroke="#818cf8" stroke-width="1.5" />
          <text x="456" y="390" fill="#e0e7ff" font-size="12" font-weight="800" text-anchor="middle">etcd</text>
          <text x="456" y="406" fill="#818cf8" font-size="9.5" font-family="JetBrains Mono, monospace" text-anchor="middle">:2379</text>
          <text x="456" y="426" fill="#94a3b8" font-size="9.5" text-anchor="middle">${ko ? "실시간 상태 KV" : "Live State KV"}</text>
          <text x="456" y="443" fill="#64748b" font-size="8.8" text-anchor="middle">Infra · MCP Log</text>
          <text x="456" y="457" fill="#64748b" font-size="8.8" text-anchor="middle">Templates</text>

          <rect class="node-box" x="508" y="366" width="84" height="104" rx="11" fill="#171430" stroke="#818cf8" stroke-width="1.5" />
          <text x="550" y="390" fill="#e0e7ff" font-size="11.5" font-weight="800" text-anchor="middle">PostgreSQL</text>
          <text x="550" y="406" fill="#818cf8" font-size="9.5" font-family="JetBrains Mono, monospace" text-anchor="middle">:5432</text>
          <text x="550" y="426" fill="#94a3b8" font-size="9.5" text-anchor="middle">${ko ? "카탈로그 RDB" : "Catalog RDB"}</text>
          <text x="550" y="443" fill="#64748b" font-size="8.8" text-anchor="middle">${tokens.specsShort} Specs</text>
          <text x="550" y="457" fill="#64748b" font-size="8.8" text-anchor="middle">${tokens.imagesShort} Imgs</text>

          <rect class="node-box" x="602" y="366" width="84" height="104" rx="11" fill="#2a121d" stroke="#fb7185" stroke-width="1.5" />
          <text x="644" y="390" fill="#ffe4e6" font-size="12" font-weight="800" text-anchor="middle">OpenBao</text>
          <text x="644" y="406" fill="#fb7185" font-size="9.5" font-family="JetBrains Mono, monospace" text-anchor="middle">:8200</text>
          <text x="644" y="426" fill="#fda4af" font-size="9.5" text-anchor="middle">${ko ? "시크릿 볼트" : "Secrets Vault"}</text>
          <text x="644" y="443" fill="#94a3b8" font-size="8.8" text-anchor="middle">Auto-Unseal</text>
          <text x="644" y="457" fill="#94a3b8" font-size="8.8" text-anchor="middle">CSP Creds</text>
        </g>

        <!-- Lane 3: Path 1 - tb direct call -->
        <g class="${nClass("directsdk")}" data-arch-node="directsdk">
          <rect class="node-box" x="726" y="68" width="190" height="96" rx="12" fill="#261a0a" stroke="#f59e0b" stroke-width="1.7" />
          <text x="738" y="92" fill="#fef3c7" font-size="12.5" font-weight="800">tb direct call</text>
          <text x="906" y="92" fill="#f59e0b" font-size="9.5" font-family="JetBrains Mono, monospace" text-anchor="end">In-Process</text>
          <text x="738" y="113" fill="#cbd5e1" font-size="10">${ko ? "CSP SDK · Route53 · ntfy/SSH 직결" : "CSP SDK · Route53 · ntfy/SSH"}</text>
          <text x="738" y="131" fill="#fcd34d" font-size="9.8">${ko ? "10k 배치 상태/제어 · 요금 조회" : "10k Batch Status/Control · Pricing"}</text>
          <text x="738" y="149" fill="#94a3b8" font-size="9.3">9-CSP Singleflight Sweep</text>
        </g>

        <!-- Lane 3: Path 2 - cb-spider + nested spider-postgres -->
        <g class="${nClass("spider")}" data-arch-node="spider">
          <rect class="node-box" x="726" y="182" width="190" height="160" rx="12" fill="#09241c" stroke="#34d399" stroke-width="1.7" />
          <text x="738" y="206" fill="#d1fae5" font-size="13" font-weight="800">cb-spider</text>
          <text x="906" y="206" fill="#34d399" font-size="10" font-family="JetBrains Mono, monospace" text-anchor="end">:1024</text>
          <text x="738" y="226" fill="#cbd5e1" font-size="10">${ko ? "10개 CSP 통합 Go 드라이버" : "Universal 10-CSP Go drivers"}</text>
          <text x="738" y="244" fill="#6ee7b7" font-size="9.5" font-family="JetBrains Mono, monospace">VM · vNet · K8s · S3 · RDBMS</text>
          <rect x="736" y="258" width="170" height="74" rx="9" fill="rgba(6,78,59,0.45)" stroke="#34d399" stroke-dasharray="4 3" stroke-width="1.1" />
          <text x="746" y="278" fill="#a7f3d0" font-size="10.5" font-weight="700" font-family="JetBrains Mono, monospace">spider-postgres (:5432)</text>
          <text x="746" y="296" fill="#94a3b8" font-size="9.3">${ko ? "전용 MetaDB 인스턴스" : "Dedicated MetaDB instance"}</text>
          <text x="746" y="314" fill="#64748b" font-size="9">${ko ? "드라이버 · 커넥션 · CSP IID 매핑" : "Drivers · Connections · IID Map"}</text>
        </g>

        <!-- Lane 3: Path 3 - mc-terrarium -->
        <g class="${nClass("tofu")}" data-arch-node="tofu">
          <rect class="node-box" x="726" y="362" width="190" height="96" rx="12" fill="#290f24" stroke="#ec4899" stroke-width="1.7" />
          <text x="738" y="386" fill="#fce7f3" font-size="12.5" font-weight="800">mc-terrarium</text>
          <text x="906" y="386" fill="#f472b6" font-size="10" font-family="JetBrains Mono, monospace" text-anchor="end">:8055</text>
          <text x="738" y="407" fill="#cbd5e1" font-size="10">OpenTofu / Terraform IaC</text>
          <text x="738" y="425" fill="#f9a8d4" font-size="9.8">${ko ? "이기종 CSP 간 Site-to-Site VPN" : "Cross-CSP Site-to-Site VPN"}</text>
          <text x="738" y="443" fill="#94a3b8" font-size="9.3">${ko ? "멀티클라우드 IaC 확장 모듈" : "Multi-Cloud IaC Extensions"}</text>
        </g>

        <!-- Zone 3 Top: 10 CSPs -->
        <g class="${nClass("csps")}" data-arch-node="csps">
          <rect class="node-box" x="966" y="64" width="174" height="98" rx="10" fill="#0f172a" stroke="rgba(56,189,248,0.35)" stroke-width="1.3" />
          <text x="976" y="83" fill="#e2e8f0" font-size="10.5" font-weight="700">${ko ? "글로벌 하이퍼스케일러" : "Global Hyperscalers"}</text>
          <rect x="976" y="92" width="72" height="20" rx="5" fill="rgba(245,158,11,0.16)" stroke="#f59e0b" stroke-width="0.9" />
          <text x="1012" y="106" fill="#fcd34d" font-size="9.8" font-weight="700" text-anchor="middle">AWS</text>
          <rect x="1056" y="92" width="74" height="20" rx="5" fill="rgba(56,189,248,0.16)" stroke="#38bdf8" stroke-width="0.9" />
          <text x="1093" y="106" fill="#7dd3fc" font-size="9.8" font-weight="700" text-anchor="middle">Azure</text>
          <rect x="976" y="118" width="72" height="20" rx="5" fill="rgba(99,102,241,0.18)" stroke="#818cf8" stroke-width="0.9" />
          <text x="1012" y="132" fill="#c7d2fe" font-size="9.8" font-weight="700" text-anchor="middle">GCP</text>
          <rect x="1056" y="118" width="74" height="20" rx="5" fill="rgba(99,102,241,0.18)" stroke="#818cf8" stroke-width="0.9" />
          <text x="1093" y="132" fill="#c7d2fe" font-size="9.8" font-weight="700" text-anchor="middle">IBM Cloud</text>
          <text x="1053" y="154" fill="#64748b" font-size="8.8" text-anchor="middle">+ AWS Route53 Global DNS</text>

          <rect class="node-box" x="966" y="172" width="174" height="78" rx="10" fill="#0f172a" stroke="rgba(245,158,11,0.35)" stroke-width="1.3" />
          <text x="976" y="191" fill="#e2e8f0" font-size="10.5" font-weight="700">${ko ? "아시아 · 중국 본토 CSP" : "Asia & Mainland CN"}</text>
          <rect x="976" y="200" width="154" height="19" rx="5" fill="rgba(245,158,11,0.14)" stroke="#f59e0b" stroke-width="0.9" />
          <text x="1053" y="213" fill="#fcd34d" font-size="9.5" font-weight="700" text-anchor="middle">Alibaba Cloud (Global·CN)</text>
          <rect x="976" y="224" width="154" height="19" rx="5" fill="rgba(56,189,248,0.14)" stroke="#38bdf8" stroke-width="0.9" />
          <text x="1053" y="237" fill="#7dd3fc" font-size="9.5" font-weight="700" text-anchor="middle">Tencent Cloud (Global·CN)</text>

          <rect class="node-box" x="966" y="260" width="174" height="98" rx="10" fill="#0f172a" stroke="rgba(52,211,153,0.35)" stroke-width="1.3" />
          <text x="976" y="279" fill="#e2e8f0" font-size="10.5" font-weight="700">${ko ? "국내 CSP · 프라이빗 / AIDC" : "Korean & Private / AIDC"}</text>
          <rect x="976" y="288" width="72" height="20" rx="5" fill="rgba(52,211,153,0.16)" stroke="#34d399" stroke-width="0.9" />
          <text x="1012" y="302" fill="#6ee7b7" font-size="9.8" font-weight="700" text-anchor="middle">NCP</text>
          <rect x="1056" y="288" width="74" height="20" rx="5" fill="rgba(52,211,153,0.16)" stroke="#34d399" stroke-width="0.9" />
          <text x="1093" y="302" fill="#6ee7b7" font-size="9.8" font-weight="700" text-anchor="middle">KT Cloud</text>
          <rect x="976" y="314" width="72" height="20" rx="5" fill="rgba(56,189,248,0.16)" stroke="#38bdf8" stroke-width="0.9" />
          <text x="1012" y="328" fill="#7dd3fc" font-size="9.8" font-weight="700" text-anchor="middle">NHN</text>
          <rect x="1056" y="314" width="74" height="20" rx="5" fill="rgba(251,113,133,0.16)" stroke="#fb7185" stroke-width="0.9" />
          <text x="1093" y="328" fill="#fda4af" font-size="9.8" font-weight="700" text-anchor="middle">OpenStack</text>
          <text x="1053" y="350" fill="#64748b" font-size="8.8" text-anchor="middle">${ko ? "퍼블릭 + 온프레미스 단일 모델" : "Public + On-Prem Unified"}</text>
        </g>

        <!-- Zone 3 Bottom: Managed Channel VMs (Dual ntfy + O11y) -->
        <g class="${nClass("channels")}" data-arch-node="channels">
          <rect class="node-box" x="966" y="370" width="174" height="152" rx="11" fill="rgba(14,165,233,0.08)" stroke="#38bdf8" stroke-dasharray="5 3" stroke-width="1.4" />
          <text x="976" y="390" fill="#7dd3fc" font-size="10.2" font-weight="700">${ko ? "CSP 관리형 채널 VM" : "Managed Channel VMs"}</text>
          <rect x="976" y="400" width="154" height="52" rx="8" fill="#1e1b0f" stroke="#f59e0b" stroke-width="1" />
          <text x="985" y="418" fill="#fde68a" font-size="10" font-weight="700">Notifier (Dual ntfy)</text>
          <text x="985" y="434" fill="#94a3b8" font-size="8.8" font-family="JetBrains Mono, monospace">KR :443 + CN :9443</text>
          <text x="985" y="446" fill="#64748b" font-size="8.5">${ko ? "10k → 1 스트림 (인바운드 불필요)" : "10k → 1 stream (no inbound)"}</text>
          <rect x="976" y="460" width="154" height="52" rx="8" fill="#0b221e" stroke="#34d399" stroke-width="1" />
          <text x="985" y="478" fill="#6ee7b7" font-size="10" font-weight="700">Observability Stack</text>
          <text x="985" y="494" fill="#94a3b8" font-size="8.8" font-family="JetBrains Mono, monospace">OTel · Prom · Loki · Grafana</text>
          <text x="985" y="506" fill="#64748b" font-size="8.5">${ko ? "/dl/* 1/8 크기 otelcol-tb" : "/dl/* 1/8-size otelcol-tb"}</text>
        </g>
      </svg>`;

    shell.querySelectorAll("[data-arch-node]").forEach((g) => {
      g.addEventListener("click", () => {
        activeArchId = g.getAttribute("data-arch-node");
        renderArchDiagram(buildTokens());
        renderArchInspector(buildTokens());
      });
    });
  }

  function renderArchInspector(tokens) {
    const panel = document.getElementById("arch-inspector");
    const node = ARCH_NODES[activeArchId];
    if (!panel || !node) return;

    const bulletsHtml = node.bullets[currentLang]
      .map((b) => `<li>${interpolate(b, tokens)}</li>`)
      .join("");
    const pillsHtml = node.pills
      .map((p) => `<span class="tech-pill">${interpolate(p, tokens)}</span>`)
      .join("");
    const linksHtml = node.links
      .map((l) => {
        const href = l.url || (currentLang === "ko" ? l.urlKo : l.urlEn);
        return `<a class="inspector-link" href="${href}" target="_blank" rel="noopener">${l.label[currentLang]} ↗</a>`;
      })
      .join("");

    const whyTitle = currentLang === "ko" ? "설계 의도" : "Why It Is Designed This Way";
    const capTitle = currentLang === "ko" ? "핵심 구성 및 역량" : "Key Components & Capabilities";
    const techTitle = currentLang === "ko" ? "연동 기술 / CNCF 스택" : "Technologies & Ecosystem";
    const whyHtml = node.why
      ? `<div class="inspector-why"><strong>${whyTitle}</strong>${interpolate(node.why[currentLang], tokens)}</div>`
      : "";

    panel.innerHTML = `
      <div>
        <div class="inspector-eyebrow">${interpolate(node.eyebrow[currentLang], tokens)}</div>
        <h3>${interpolate(node.title[currentLang], tokens)}</h3>
        ${whyHtml}
        <p class="inspector-desc" style="margin-bottom:0;">${interpolate(node.desc[currentLang], tokens)}</p>
      </div>
      <div>
        <div class="inspector-block-title" style="margin-top:0;">${capTitle}</div>
        <ul class="inspector-list">${bulletsHtml}</ul>
        <div class="inspector-block-title">${techTitle}</div>
        <div class="inspector-pills">${pillsHtml}</div>
        <div class="inspector-links">${linksHtml}</div>
      </div>
    `;
  }

  function statusBadge(val) {
    switch (val) {
      case "YES":
        return `<span class="status-pill status-yes">YES</span>`;
      case "Partial":
        return `<span class="status-pill status-partial">Partial</span>`;
      case "WIP":
        return `<span class="status-pill status-wip">WIP</span>`;
      case "TBD":
        return `<span class="status-pill status-tbd">TBD</span>`;
      default:
        return `<span class="status-pill status-no">NA</span>`;
    }
  }

  function renderCoverageMatrix() {
    const tbody = document.getElementById("coverage-tbody");
    if (!tbody) return;

    const rows = RESOURCE_MATRIX.filter((item) => activeResFilter === "all" || item.cat === activeResFilter);
    tbody.innerHTML = rows
      .map((r) => {
        const cells = r.vals.map((v) => `<td class="center">${statusBadge(v)}</td>`).join("");
        return `
        <tr>
          <td>
            <strong>${r.name}</strong>
            <span class="matrix-cat-tag">${r.catLabel[currentLang]}</span>
          </td>
          ${cells}
        </tr>`;
      })
      .join("");
  }

  function renderDocsHub(tokens) {
    const grid = document.getElementById("docs-grid");
    if (!grid) return;

    const items = DOCS_HUB[activeDocCat] || [];
    const readText = currentLang === "ko" ? "GitHub에서 읽기" : "Read on GitHub";

    grid.innerHTML = items
      .map((doc) => {
        const hasKo = doc.pathKo !== doc.pathEn;
        const targetPath = currentLang === "ko" ? doc.pathKo : doc.pathEn;
        const langBadge = hasKo ? (currentLang === "ko" ? "KR" : "EN / KR") : "EN";
        return `
        <a class="doc-card" href="${REPO_TB + targetPath}" target="_blank" rel="noopener">
          <div>
            <div class="doc-card-top">
              <span class="doc-cat">${doc.cat}</span>
              <span class="doc-lang-tag">${langBadge}</span>
            </div>
            <h3>${interpolate(doc.title[currentLang], tokens)}</h3>
            <p>${interpolate(doc.desc[currentLang], tokens)}</p>
          </div>
          <div class="doc-card-foot">
            <span>${targetPath.split("/").pop()}</span>
            <span>${readText} ↗</span>
          </div>
        </a>`;
      })
      .join("");
  }

  function renderConfArchiveBar(tokens) {
    const bar = document.getElementById("conf-archive-bar");
    if (!bar) return;

    if (currentLang === "ko") {
      bar.innerHTML = `
        <div>
          <strong>14회 코드네임 정기 릴리스(v0.1 Americano → ${tokens.tbVersion} Jasmine) · 12회 오픈 컨퍼런스</strong>
          <span> · 2019년부터 반기별 릴리스와 공개 컨퍼런스 발표 자료·영상을 투명하게 공개해 왔습니다.</span>
        </div>
        <div class="conf-archive-links">
          <a class="inspector-link" href="https://github.com/cloud-barista/cb-tumblebug/releases" target="_blank" rel="noopener">GitHub 릴리스 ↗</a>
          <a class="inspector-link" href="https://cloud-barista.github.io/youtube" target="_blank" rel="noopener">YouTube 영상 아카이브 ↗</a>
          <a class="inspector-link" href="https://github.com/cloud-barista/docs/tree/master/openseminar" target="_blank" rel="noopener">오픈 세미나 PDF ↗</a>
        </div>`;
    } else {
      bar.innerHTML = `
        <div>
          <strong>14 Codenamed Releases (v0.1 Americano → ${tokens.tbVersion} Jasmine) · 12 Semi-Annual Open Conferences</strong>
          <span> · Predictable open release cadence since June 2019.</span>
        </div>
        <div class="conf-archive-links">
          <a class="inspector-link" href="https://github.com/cloud-barista/cb-tumblebug/releases" target="_blank" rel="noopener">CB-Tumblebug Releases ↗</a>
          <a class="inspector-link" href="${SWAGGER_LIVE}" target="_blank" rel="noopener">Live Swagger UI ↗</a>
        </div>`;
    }
  }

  function cmapScenario() {
    return CMAP_SCENARIOS.find((s) => s.id === activeCmapScenario) || CMAP_SCENARIOS[0];
  }

  function cmapStepOrder(sc) {
    const order = {};
    sc.steps.forEach((step, i) => {
      step.nodes.forEach((id) => {
        if (!(id in order)) order[id] = i + 1;
      });
    });
    return order;
  }

  function cmapChipHtml(node, tokens) {
    if (node.chip) {
      const tone = node.chipTone ? ` cmap-chip-${node.chipTone}` : "";
      return `<span class="cmap-chip${tone}">${interpolate(node.chip[currentLang], tokens)}</span>`;
    }
    const row = node.matrix && RESOURCE_MATRIX.find((r) => r.name === node.matrix[0]);
    if (!row) return "";
    const full = row.vals.filter((v) => v === "YES").length;
    const partial = row.vals.filter((v) => v === "Partial" || v === "WIP").length;
    const unit = currentLang === "ko" ? "CSP" : "CSPs";
    return `<span class="cmap-chip cmap-chip-ok">${full}/${row.vals.length} ${unit}${partial ? `<em>+${partial}</em>` : ""}</span>`;
  }

  function cmapLinksHtml(links) {
    return links
      .map((l) => {
        const href = l.url || (currentLang === "ko" ? l.urlKo : l.urlEn);
        return href.startsWith("#")
          ? `<a class="inspector-link" href="${href}">${l.label[currentLang]} ↓</a>`
          : `<a class="inspector-link" href="${href}" target="_blank" rel="noopener">${l.label[currentLang]} ↗</a>`;
      })
      .join("");
  }

  function renderCapabilityMap(tokens) {
    const pills = document.getElementById("cmap-scenarios");
    const stage = document.getElementById("cmap-stage");
    if (!pills || !stage) return;

    const ko = currentLang === "ko";
    const sc = cmapScenario();
    const order = sc.overview ? {} : cmapStepOrder(sc);
    const viaClass = (kind) => (sc.overview || sc.via.includes(kind) ? "" : " dim");

    pills.innerHTML = CMAP_SCENARIOS.map(
      (s) =>
        `<button type="button" class="flow-pill${s.id === sc.id ? " active" : ""}" data-cmap-scenario="${s.id}" aria-pressed="${s.id === sc.id}">${s.label[currentLang]}</button>`
    ).join("");

    const nodeHtml = (id) => {
      const n = CMAP_NODES[id];
      const cls = ["cmap-node"];
      if (n.k8s) cls.push("cmap-node-k8s");
      if (id === "tb") cls.push("cmap-node-core");
      if (activeCmapNode === id) cls.push("active");
      // CB-Tumblebug drives every scenario, so it never fades
      if (!sc.overview) cls.push(id in order ? "on" : id === "tb" ? "" : "dim");
      const step = order[id] ? `<span class="cmap-step" aria-hidden="true">${order[id]}</span>` : "";
      const extra = n.extra
        ? `<span class="cmap-node-extra">${n.extra[currentLang].map((line) => `<span>${line}</span>`).join("")}</span>`
        : "";
      return `
        <button type="button" class="${cls.join(" ")}" data-cmap-node="${id}" aria-pressed="${activeCmapNode === id}">
          ${step}
          <span class="cmap-node-title">${n.label[currentLang]}</span>
          <span class="cmap-node-sub">${n.sub[currentLang]}</span>
          ${cmapChipHtml(n, tokens)}
          ${extra}
        </button>`;
    };
    const layer = (area, label, body) => `
        <div class="cmap-layer cmap-area-${area}">
          <div class="cmap-layer-label">${label}</div>
          ${body}
        </div>`;
    const chain = `<span class="cmap-chain" aria-hidden="true">→</span>`;

    stage.innerHTML = `
      <div class="cmap">
        <div class="cmap-zone cmap-zone-control">
          <div class="cmap-zone-title">${ko ? "컨트롤 플레인" : "Control plane"}</div>
          <div class="cmap-caption">REST API · MCP · MapUI</div>
          ${nodeHtml("tb")}
          <div class="cmap-caption">CB-Spider · etcd · PostgreSQL · OpenBao</div>
          ${nodeHtml("onk8s")}
        </div>

        <div class="cmap-links" aria-hidden="true">
          <div class="cmap-arrow cmap-arrow-api${viaClass("api")}"><span>CSP API</span></div>
          <div class="cmap-arrow cmap-arrow-ssh${viaClass("ssh")}"><span>SSH</span></div>
        </div>

        <div class="cmap-zone cmap-zone-cloud">
          <div class="cmap-zone-title">${
            ko
              ? `멀티클라우드 · ${tokens.cspCount}개 CSP · ${tokens.totalRegions}+ 리전`
              : `Multi-cloud · ${tokens.cspCount} CSPs · ${tokens.totalRegions}+ regions`
          }</div>
          <div class="cmap-cloud">
            ${layer(
              "reach",
              ko ? "트래픽 경로" : "Traffic path",
              `<div class="cmap-row cmap-row-chain">${nodeHtml("dns")}${chain}${nodeHtml("gnlb")}${chain}${nodeHtml("nlb")}</div>`
            )}
            ${layer("k8svm", "Kubernetes", nodeHtml("k8svm"))}
            ${layer(
              "infra",
              ko ? "Infra (컴퓨트)" : "Infra (compute)",
              `<div class="cmap-row cmap-row-2">${nodeHtml("vm")}${nodeHtml("gpu")}${nodeHtml("images")}${nodeHtml("sshops")}</div>`
            )}
            ${layer("mk8s", "Kubernetes", nodeHtml("mk8s"))}
            ${layer(
              "base",
              ko ? "기반 자원" : "Base resources",
              `<div class="cmap-row cmap-row-2">${nodeHtml("vnet")}${nodeHtml("sg")}${nodeHtml("sshkey")}${nodeHtml("disk")}</div>`
            )}
            ${layer(
              "side",
              ko ? "관리형 서비스" : "Managed services",
              `<div class="cmap-row cmap-row-side">${nodeHtml("objstore")}${nodeHtml("rdb")}</div>`
            )}
          </div>
        </div>
      </div>
      <p class="cmap-legend">
        ${
          ko
            ? `<b>n/10 CSP</b> 완전 지원 · <em>+n</em> 부분 지원 또는 진행 중 · <span class="cmap-legend-k8s">파란 테두리</span> Kubernetes 관련 · <a href="#coverage">CSP별 지원 현황 표 ↓</a>`
            : `<b>n/10 CSPs</b> fully supported · <em>+n</em> partial or in progress · <span class="cmap-legend-k8s">blue outline</span> Kubernetes-related · <a href="#coverage">Full status per CSP ↓</a>`
        }
      </p>
    `;

    renderCmapInspector(tokens);
  }

  function renderCmapInspector(tokens) {
    const panel = document.getElementById("cmap-inspector");
    if (!panel) return;

    const ko = currentLang === "ko";
    const sc = cmapScenario();
    const node = CMAP_NODES[activeCmapNode];

    if (!node) {
      const stepsHtml = sc.steps
        .map((step) => {
          const jumps = step.nodes
            .map((id) => `<button type="button" class="cmap-jump" data-cmap-node="${id}">${CMAP_NODES[id].label[currentLang]}</button>`)
            .join("");
          return `<li><span>${step.text[currentLang]}</span>${jumps ? `<span class="cmap-jumps">${jumps}</span>` : ""}</li>`;
        })
        .join("");
      panel.innerHTML = `
        <div>
          <div class="inspector-eyebrow">${sc.overview ? (ko ? "개요" : "OVERVIEW") : ko ? "시나리오" : "SCENARIO"}</div>
          <h3>${sc.title[currentLang]}</h3>
          <p class="inspector-desc" style="margin-bottom:0;">${sc.desc[currentLang]}</p>
        </div>
        <div>
          <div class="inspector-block-title" style="margin-top:0;">${
            sc.overview ? (ko ? "구성도 읽는 법" : "How to read the map") : ko ? "진행 순서" : "How it goes"
          }</div>
          <ol class="cmap-steps">${stepsHtml}</ol>
        </div>
      `;
      return;
    }

    const availHtml = node.matrix
      ? `<div class="inspector-block-title" style="margin-top:0;">${ko ? "CSP별 지원 현황" : "Availability by CSP"}</div>
         <div class="cmap-csp-rows">${node.matrix
           .map((name) => {
             const row = RESOURCE_MATRIX.find((r) => r.name === name);
             if (!row) return "";
             const cells = row.vals
               .map((v, i) => `<span class="cmap-csp-cell"><em>${CSP_COLS[i]}</em>${statusBadge(v)}</span>`)
               .join("");
             return `<div><div class="cmap-csp-name">${row.name}</div><div class="cmap-csp-cells">${cells}</div></div>`;
           })
           .join("")}</div>`
      : "";
    const bulletsHtml = node.bullets[currentLang].map((b) => `<li>${interpolate(b, tokens)}</li>`).join("");
    const links = node.matrix
      ? [...node.links, { label: { en: "Coverage matrix", ko: "지원 현황 표" }, url: "#coverage" }]
      : node.links;

    panel.innerHTML = `
      <div>
        <div class="inspector-eyebrow">${ko ? "제공 방식" : "PROVIDED VIA"} · ${node.how[currentLang]}</div>
        <h3>${node.label[currentLang]}</h3>
        <p class="inspector-desc">${interpolate(node.desc[currentLang], tokens)}</p>
        <button type="button" class="cmap-back" data-cmap-back>← ${sc.label[currentLang]}</button>
      </div>
      <div>
        ${availHtml}
        <div class="inspector-block-title"${availHtml ? "" : ` style="margin-top:0;"`}>${ko ? "주요 기능" : "What you can do"}</div>
        <ul class="inspector-list">${bulletsHtml}</ul>
        <div class="inspector-links">${cmapLinksHtml(links)}</div>
      </div>
    `;
  }

  function renderAdopters() {
    renderOrgCards("adopters-grid", ADOPTERS);
    renderOrgCards("collaborators-grid", RND_COLLABORATORS);
  }

  function renderOrgCards(gridId, orgs) {
    const grid = document.getElementById(gridId);
    if (!grid) return;

    grid.innerHTML = orgs.map((org) => {
      const titleHtml = org.url
        ? `<a class="adopter-link" href="${org.url}" target="_blank" rel="noopener">${org.name} ↗</a>`
        : org.name;
      return `
      <article class="adopter-card">
        <div class="adopter-monogram">${org.name.charAt(0)}</div>
        <h3>${titleHtml}</h3>
      </article>`;
    }).join("");
  }

  function updateBilingualLinks() {
    const bilingualMap = [
      [
        "scale-report-link",
        "docs/testing/en/06-large-scale-multicloud-vm-lifecycle.md",
        "docs/testing/ko/06-large-scale-multicloud-vm-lifecycle.md"
      ],
      [
        "scale-arch-link",
        "docs/feature_guide/high-scale-provisioning-architecture.md",
        "docs/feature_guide/ko/high-scale-provisioning-architecture.md"
      ],
      [
        "gpu-os-guide-link",
        "docs/feature_guide/openstack-type-csp-support.md",
        "docs/feature_guide/ko/openstack-type-csp-support.md"
      ],
      [
        "gpu-hermes-link",
        "docs/usecase/en/hermes-agent.md",
        "docs/usecase/ko/hermes-agent.md"
      ],
      [
        "gpu-llm-guide-link",
        "docs/usecase/en/llm-serving.md",
        "docs/usecase/ko/llm-serving.md"
      ],
      [
        "gpu-kserve-link",
        "docs/usecase/en/kserve-model-serving.md",
        "docs/usecase/ko/kserve-model-serving.md"
      ],
      [
        "gpu-all-usecases-link",
        "docs/usecase/en/README.md",
        "docs/usecase/ko/README.md"
      ],
      [
        "talk1-os-link",
        "docs/usecase/en/openstack-nested-cloud.md",
        "docs/usecase/ko/openstack-nested-cloud.md"
      ],
      [
        "foot-usecase-link",
        "docs/usecase/en/README.md",
        "docs/usecase/ko/README.md"
      ]
    ];

    bilingualMap.forEach(([id, enPath, koPath]) => {
      const el = document.getElementById(id);
      if (el) {
        el.href = REPO_TB + (currentLang === "ko" ? koPath : enPath);
      }
    });
  }

  function renderCatalogCharts() {
    const stage = document.getElementById("catalog-stage");
    if (!stage) return;

    const an = (liveStats.catalog && liveStats.catalog.analytics) || DEFAULT_STATS.catalog.analytics;
    const catMeta = liveStats.catalog || DEFAULT_STATS.catalog;
    const covMeta = liveStats.coverage || DEFAULT_STATS.coverage;
    const ko = currentLang === "ko";

    if (activeCatView === "csp") {
      const rows = [...(an.specsByCsp || [])];
      const metricCfg = {
        specs: { label: ko ? "전체 스펙" : "All Specs", color: "", useLog: false },
        gpu: { label: ko ? "GPU 스펙" : "GPU Specs", color: "emerald", useLog: false },
        arm64: { label: "ARM64", color: "indigo", useLog: false },
        images: { label: ko ? "OS 이미지 (로그 스케일)" : "OS Images (Log Scale)", color: "amber", useLog: true }
      };
      const cfg = metricCfg[activeCatMetric] || metricCfg.specs;
      rows.sort((a, b) => (b[activeCatMetric] || 0) - (a[activeCatMetric] || 0));
      const maxVal = Math.max(1, ...rows.map((r) => r[activeCatMetric] || 0));
      const selected = rows.find((r) => r.csp === activeCatCsp) || rows[0];

      const barsHtml = rows
        .map((r) => {
          const val = r[activeCatMetric] || 0;
          const pct = val <= 0
            ? 0
            : cfg.useLog
              ? Math.max(4, (Math.log10(val + 1) / Math.log10(maxVal + 1)) * 100)
              : Math.max(2, (val / maxVal) * 100);
          return `
          <button type="button" class="bar-row${r.csp === selected.csp ? " active" : ""}" data-cat-csp="${r.csp}">
            <span class="bar-label">${r.name}</span>
            <span class="bar-track"><span class="bar-fill ${cfg.color}" style="width:${pct.toFixed(1)}%"></span></span>
            <span class="bar-val">${formatComma(val)}</span>
          </button>`;
        })
        .join("");

      const priceRange =
        selected.minHr != null
          ? `$${selected.minHr.toFixed(4)} – $${selected.maxHr.toFixed(2)}/h`
          : (ko ? "프라이빗 / 커스텀" : "Private / Custom");
      const medPrice = selected.medHr != null ? `$${selected.medHr.toFixed(3)}/h` : "-";

      stage.innerHTML = `
        <div class="chart-split">
          <div class="chart-card">
            <div class="chart-card-head">
              <h3>${ko ? "CSP별 카탈로그 분포" : "Catalog Distribution by CSP"} · ${cfg.label}</h3>
              <div class="sub-pills">
                <button type="button" class="sub-pill${activeCatMetric === "specs" ? " active" : ""}" data-cat-metric="specs">${ko ? "스펙" : "Specs"}</button>
                <button type="button" class="sub-pill${activeCatMetric === "gpu" ? " active" : ""}" data-cat-metric="gpu">GPU</button>
                <button type="button" class="sub-pill${activeCatMetric === "arm64" ? " active" : ""}" data-cat-metric="arm64">ARM64</button>
                <button type="button" class="sub-pill${activeCatMetric === "images" ? " active" : ""}" data-cat-metric="images">${ko ? "이미지" : "Images"}</button>
              </div>
            </div>
            <div class="bar-list">${barsHtml}</div>
          </div>
          <div class="csp-detail-box">
            <h4>${selected.name}</h4>
            <div class="csp-detail-sub">${ko ? "각 CSP 막대를 클릭하면 상세 카탈로그 정보를 확인할 수 있습니다" : "Click any CSP bar to inspect catalog metadata"}</div>
            <div class="csp-stat-grid">
              <div class="csp-stat-item"><span>${ko ? "총 VM 스펙" : "Total Specs"}</span><strong>${formatComma(selected.specs)}</strong></div>
              <div class="csp-stat-item"><span>${ko ? "요금 정보 커버리지" : "Priced Coverage"}</span><strong>${selected.pricedPct}%</strong></div>
              <div class="csp-stat-item"><span>${ko ? "GPU 스펙" : "GPU Specs"}</span><strong>${formatComma(selected.gpu)}</strong></div>
              <div class="csp-stat-item"><span>${ko ? "ARM64 스펙" : "ARM64 Specs"}</span><strong>${formatComma(selected.arm64)}</strong></div>
              <div class="csp-stat-item"><span>${ko ? "OS 이미지" : "OS Images"}</span><strong>${formatComma(selected.images)}</strong></div>
              <div class="csp-stat-item"><span>${ko ? "시간당 요금 (중앙값)" : "Median $/hr"}</span><strong>${medPrice}</strong></div>
            </div>
            <div class="csp-stat-item" style="margin-top:10px;">
              <span>${ko ? "시간당 요금 범위 (최저–최고)" : "Hourly Price Range (Min – Max)"}</span>
              <strong>${priceRange}</strong>
            </div>
          </div>
        </div>`;

      stage.querySelectorAll("[data-cat-metric]").forEach((btn) => {
        btn.addEventListener("click", () => {
          activeCatMetric = btn.getAttribute("data-cat-metric");
          renderCatalogCharts();
        });
      });
      stage.querySelectorAll("[data-cat-csp]").forEach((btn) => {
        btn.addEventListener("click", () => {
          activeCatCsp = btn.getAttribute("data-cat-csp");
          renderCatalogCharts();
        });
      });
      return;
    }

    if (activeCatView === "gpu") {
      const models = an.gpuModels || [];
      const maxSpecs = Math.max(1, ...models.map((m) => m.specs));
      const rowsHtml = models
        .map((m) => {
          const pct = Math.max(4, (m.specs / maxSpecs) * 100);
          const chips = m.csps.map((c) => `<span class="gpu-csp-chip">${c}</span>`).join("");
          return `
          <div class="gpu-chart-row">
            <div>
              <div class="gpu-model-name">${m.model}</div>
              <div class="gpu-csp-list">${chips}</div>
            </div>
            <div>
              <div class="bar-track" style="height:12px;">
                <div class="bar-fill emerald" style="width:${pct.toFixed(1)}%"></div>
              </div>
              <div class="mono" style="font-size:11px; color:var(--text-dim); margin-top:4px;">
                ${formatComma(m.specs)}${ko ? `개 스펙 · ${m.csps.length}개 CSP` : ` specs · ${m.csps.length} CSPs`}
              </div>
            </div>
            <div class="gpu-price-tag">
              ${ko ? `최저 $${m.minHr.toFixed(2)}/h` : `$${m.minHr.toFixed(2)}/h min`}
              <small>${ko ? "중앙값" : "median"} $${m.medHr.toFixed(2)}/h</small>
            </div>
          </div>`;
        })
        .join("");

      stage.innerHTML = `
        <div class="chart-card">
          <div class="chart-card-head">
            <h3>${ko ? "주요 멀티클라우드 GPU 모델별 가용 스펙 & 시간당 요금" : "Top Multi-Cloud GPU Models: Availability & Hourly Price"}</h3>
            <span class="mono" style="font-size:11.5px; color:var(--emerald);">${ko ? `총 ${formatComma(an.totalGpuSpecs || catMeta.gpuSpecs)} GPU 스펙 중 상위 10개 모델` : `Top 10 accelerators across ${formatComma(an.totalGpuSpecs || catMeta.gpuSpecs)} GPU specs`}</span>
          </div>
          ${rowsHtml}
        </div>`;
      return;
    }

    if (activeCatView === "price") {
      const bench = an.bench4v16g || [];
      const maxPrice = 0.26;
      const svgW = 540;
      const rowH = 34;
      const topPad = 24;
      const leftPad = 86;
      const rightPad = 76;
      const plotW = svgW - leftPad - rightPad;
      const svgH = topPad + bench.length * rowH + 26;

      const ticks = [0, 0.05, 0.1, 0.15, 0.2, 0.25];
      const gridSvg = ticks
        .map((t) => {
          const x = leftPad + (t / maxPrice) * plotW;
          return `
            <line x1="${x.toFixed(1)}" y1="${topPad - 6}" x2="${x.toFixed(1)}" y2="${svgH - 22}" stroke="rgba(148,163,184,0.16)" stroke-dasharray="3 3" />
            <text x="${x.toFixed(1)}" y="${svgH - 6}" fill="#64748b" font-size="10" font-family="JetBrains Mono, monospace" text-anchor="middle">$${t.toFixed(2)}</text>`;
        })
        .join("");

      const rowsSvg = bench
        .map((b, i) => {
          const y = topPad + i * rowH + 14;
          const x1 = leftPad + (b.minHr / maxPrice) * plotW;
          const x2 = leftPad + (b.medHr / maxPrice) * plotW;
          const barW = Math.max(4, x2 - x1);
          return `
            <text x="${leftPad - 10}" y="${y + 4}" fill="#e2e8f0" font-size="11.5" font-weight="600" text-anchor="end">${b.csp}</text>
            <rect x="${x1.toFixed(1)}" y="${(y - 3).toFixed(1)}" width="${barW.toFixed(1)}" height="6" rx="3" fill="url(#priceGrad)" />
            <circle cx="${x1.toFixed(1)}" cy="${y}" r="5" fill="#34d399" />
            <circle cx="${x2.toFixed(1)}" cy="${y}" r="5" fill="#38bdf8" />
            <text x="${svgW - 6}" y="${y + 4}" fill="#94a3b8" font-size="10.5" font-family="JetBrains Mono, monospace" text-anchor="end">$${b.minHr.toFixed(3)}–$${b.medHr.toFixed(2)}</text>`;
        })
        .join("");

      const tiers = an.priceTiers || [];
      const maxTier = Math.max(1, ...tiers.map((t) => t.count));
      const tierHtml = tiers
        .map((t) => {
          const pct = Math.max(3, (t.count / maxTier) * 100);
          const colorCls = t.tier === "Unpriced" ? "amber" : "";
          const tierLabel = t.tier === "Unpriced" && ko ? "요금 미제공" : t.tier;
          return `
          <div class="bar-row" style="cursor:default;">
            <span class="bar-label mono" style="font-size:12px;">${tierLabel}</span>
            <span class="bar-track"><span class="bar-fill ${colorCls}" style="width:${pct.toFixed(1)}%"></span></span>
            <span class="bar-val">${formatComma(t.count)}</span>
          </div>`;
        })
        .join("");

      stage.innerHTML = `
        <div class="chart-split-even">
          <div class="chart-card">
            <div class="chart-card-head">
              <h3>${ko ? "동일 사양(4 vCPU · 16 GiB) CSP별 시간당 요금 비교" : "4 vCPU · 16 GiB Cross-Cloud Price Range ($/hr)"}</h3>
              <span class="mono" style="font-size:11px; color:var(--text-muted);">
                <span style="color:#34d399;">●</span> ${ko ? "최저" : "Min"} &nbsp;
                <span style="color:#38bdf8;">●</span> ${ko ? "중앙값" : "Median"}
              </span>
            </div>
            <svg class="svg-chart" viewBox="0 0 ${svgW} ${svgH}" role="img" aria-label="Cross-cloud 4 vCPU 16 GiB price benchmark">
              <defs>
                <linearGradient id="priceGrad" x1="0" y1="0" x2="1" y2="0">
                  <stop offset="0%" stop-color="#34d399" />
                  <stop offset="100%" stop-color="#38bdf8" />
                </linearGradient>
              </defs>
              ${gridSvg}
              ${rowsSvg}
            </svg>
          </div>
          <div class="chart-card">
            <div class="chart-card-head">
              <h3>${ko ? `시간당 요금 구간별 스펙 분포 (${formatComma(catMeta.specs)} 스펙)` : `Global Hourly Price Spectrum (${formatComma(catMeta.specs)} Specs)`}</h3>
              <span class="mono" style="font-size:11px; color:var(--cyan);">${catMeta.pricedPct}% ${ko ? "요금 포함" : "Priced"}</span>
            </div>
            <div class="bar-list">${tierHtml}</div>
          </div>
        </div>`;
      return;
    }

    // View 4: OS Images & Global Latency
    const osb = an.osBreakdown || DEFAULT_STATS.catalog.analytics.osBreakdown;
    const totalImg = Math.max(1, osb.linux + osb.windows + osb.other);
    const linuxPct = (osb.linux / totalImg) * 100;
    const winPct = (osb.windows / totalImg) * 100;
    const r = 64;
    const circ = 2 * Math.PI * r;
    const linuxLen = (linuxPct / 100) * circ;
    const winLen = (winPct / 100) * circ;

    stage.innerHTML = `
      <div class="chart-split-even">
        <div class="chart-card">
          <div class="chart-card-head">
            <h3>${ko ? `OS 플랫폼 분포 (${formatComma(catMeta.images)} 이미지)` : `OS Platform Breakdown (${formatComma(catMeta.images)} Images)`}</h3>
            <span class="mono" style="font-size:11px; color:var(--indigo);">image_infos</span>
          </div>
          <div class="donut-wrap">
            <svg width="164" height="164" viewBox="0 0 164 164" role="img" aria-label="OS image distribution donut chart">
              <circle cx="82" cy="82" r="${r}" fill="none" stroke="rgba(148,163,184,0.14)" stroke-width="18" />
              <circle cx="82" cy="82" r="${r}" fill="none" stroke="#38bdf8" stroke-width="18"
                stroke-dasharray="${linuxLen.toFixed(1)} ${circ.toFixed(1)}" transform="rotate(-90 82 82)" />
              <circle cx="82" cy="82" r="${r}" fill="none" stroke="#818cf8" stroke-width="18"
                stroke-dasharray="${winLen.toFixed(1)} ${circ.toFixed(1)}" stroke-dashoffset="${(-linuxLen).toFixed(1)}" transform="rotate(-90 82 82)" />
              <text x="82" y="78" fill="#f1f5f9" font-size="18" font-weight="800" font-family="JetBrains Mono, monospace" text-anchor="middle">${linuxPct.toFixed(1)}%</text>
              <text x="82" y="96" fill="#94a3b8" font-size="11" text-anchor="middle">Linux/UNIX</text>
            </svg>
            <div class="donut-legend">
              <div class="donut-row"><span><i class="donut-swatch" style="background:#38bdf8;"></i>Linux / UNIX</span><strong class="mono">${formatComma(osb.linux)} (${linuxPct.toFixed(1)}%)</strong></div>
              <div class="donut-row"><span><i class="donut-swatch" style="background:#818cf8;"></i>Windows</span><strong class="mono">${formatComma(osb.windows)} (${winPct.toFixed(1)}%)</strong></div>
              <div class="donut-row"><span><i class="donut-swatch" style="background:#34d399;"></i>${ko ? "GPU 사전 구성 이미지" : "GPU-Ready Images"}</span><strong class="mono">${formatComma(osb.gpuImages)}</strong></div>
              <div class="donut-row"><span><i class="donut-swatch" style="background:#fbbf24;"></i>${ko ? "주요 기본 이미지" : "Curated Basic Images"}</span><strong class="mono">${formatComma(osb.basicImages)}</strong></div>
            </div>
          </div>
        </div>
        <div class="chart-card">
          <div class="chart-card-head">
            <h3>${ko ? "리전 간 지연시간 매트릭스 및 배치 최적화" : "Inter-Region Latency Matrix & Placement Intelligence"}</h3>
            <span class="mono" style="font-size:11px; color:var(--amber);">latency_infos</span>
          </div>
          <div class="csp-stat-grid">
            <div class="csp-stat-item"><span>${ko ? "측정된 리전 페어" : "Measured RTT Pairs"}</span><strong>${formatComma(an.latencyPairs)}</strong></div>
            <div class="csp-stat-item"><span>${ko ? "지원 리전 수" : "Global Regions"}</span><strong>${covMeta.totalRegions}+</strong></div>
            <div class="csp-stat-item"><span>${ko ? "아키텍처 인덱스" : "Arch Indexes"}</span><strong>x86_64 · ARM64</strong></div>
            <div class="csp-stat-item"><span>${ko ? "초기화 명령" : "Bootstrap Command"}</span><strong>make k-init</strong></div>
          </div>
          <p style="margin:14px 0 0; font-size:13px; color:var(--text-muted);">
            ${
              ko
                ? "make init 또는 make k-init 한 번으로 스펙·GPU·시간당 요금·OS 이미지·리전 간 RTT 지연시간 테이블이 PostgreSQL에 적재되어, 지연시간·비용·GPU 모델 기반 멀티클라우드 추천 API와 MCP 도구를 즉시 사용할 수 있습니다."
                : "A single make init / make k-init loads specs, GPUs, hourly pricing, OS images, and inter-region RTT tables into PostgreSQL, instantly enabling latency-aware, cost-ranked multi-cloud recommendation APIs and MCP tools."
            }
          </p>
        </div>
      </div>`;
  }

  function renderDemoStage(reloadVideo = true) {
    const demo = DEMO_DATA[activeDemoId];
    if (!demo) return;
    const ch = demo.chapters[activeDemoChapter] || demo.chapters[0];
    const videoEl = document.getElementById("demo-video");
    const srcEl = document.getElementById("demo-video-src");
    const badgeEl = document.getElementById("demo-badge-text");
    const capTitle = document.getElementById("demo-cap-title");
    const capSub = document.getElementById("demo-cap-sub");
    const capMetric = document.getElementById("demo-cap-metric");
    const timeEl = document.getElementById("demo-time");

    if (badgeEl) {
      badgeEl.textContent = `STEP ${activeDemoChapter + 1} / ${demo.chapters.length}`;
    }
    if (capTitle) capTitle.textContent = ch.title[currentLang];
    if (capSub) capSub.textContent = ch.sub[currentLang];
    if (capMetric) capMetric.textContent = ch.metric;
    if (timeEl) timeEl.textContent = `Step ${activeDemoChapter + 1} / ${demo.chapters.length}`;

    const clipSrc = ch.img.replace(/\.jpg$/, ".mp4");
    if (videoEl && srcEl && reloadVideo && videoEl.getAttribute("data-current-clip") !== clipSrc) {
      videoEl.setAttribute("data-current-clip", clipSrc);
      videoEl.poster = ch.img;
      srcEl.src = clipSrc;
      videoEl.load();
      videoEl.playbackRate = activeDemoSpeed;
      videoEl.play().catch(() => {});
    }
  }

  function renderDemoSide() {
    const side = document.getElementById("demo-side");
    const demo = DEMO_DATA[activeDemoId];
    if (!side || !demo) return;

    const linkUrl = currentLang === "ko" ? demo.linkKo : demo.linkEn;
    const chaptersHtml = demo.chapters
      .map(
        (ch, idx) => `
      <button type="button" class="chapter-btn${idx === activeDemoChapter ? " active" : ""}" data-demo-chapter="${idx}">
        <div class="chapter-head">
          <strong>${ch.title[currentLang]}</strong>
          <span class="chapter-ts">${ch.ts}</span>
        </div>
        <div class="chapter-sub">${ch.sub[currentLang]}</div>
      </button>`
      )
      .join("");

    side.innerHTML = `
      <h3>${demo.title[currentLang]}</h3>
      <p class="demo-side-desc">${demo.desc[currentLang]}</p>
      <div class="chapter-list">${chaptersHtml}</div>
      <div style="margin-top:6px;">
        <a class="inspector-link" href="${linkUrl}" target="_blank" rel="noopener">${demo.linkLabel[currentLang]} ↗</a>
      </div>`;

    side.querySelectorAll("[data-demo-chapter]").forEach((btn) => {
      btn.addEventListener("click", () => {
        goToDemoStep(Number(btn.getAttribute("data-demo-chapter")));
      });
    });

    renderDemoStage(false);
  }

  function goToDemoStep(idx) {
    const demo = DEMO_DATA[activeDemoId];
    if (!demo) return;
    const total = demo.chapters.length;
    activeDemoChapter = ((idx % total) + total) % total;
    const fill = document.getElementById("demo-progress-fill");
    if (fill) fill.style.width = "0%";

    document.querySelectorAll("[data-demo-chapter]").forEach((btn) => {
      const isAct = Number(btn.getAttribute("data-demo-chapter")) === activeDemoChapter;
      btn.classList.toggle("active", isAct);
      // Scroll ONLY inside .chapter-list (never scroll the page window)
      if (isAct) {
        const list = btn.closest(".chapter-list");
        if (list) {
          const btnTop = btn.offsetTop - list.offsetTop;
          const btnBot = btnTop + btn.offsetHeight;
          if (btnTop < list.scrollTop) {
            list.scrollTo({ top: btnTop, behavior: "smooth" });
          } else if (btnBot > list.scrollTop + list.clientHeight) {
            list.scrollTo({ top: btnBot - list.clientHeight, behavior: "smooth" });
          }
        }
      }
    });
    renderDemoStage(true);
  }

  function selectDemo(demoId) {
    const demo = DEMO_DATA[demoId];
    if (!demo) return;
    activeDemoId = demoId;
    activeDemoChapter = 0;

    document.querySelectorAll("[data-demo-id]").forEach((b) => {
      b.classList.toggle("active", b.getAttribute("data-demo-id") === demoId);
    });

    const fill = document.getElementById("demo-progress-fill");
    if (fill) fill.style.width = "0%";
    renderDemoSide();
    renderDemoStage(true);
  }

  const HERO_PRESETS = {
    gpu: {
      tag: { en: "1 Logical Infra · llm-gpu-farm · 9 Nodes", ko: "단일 논리 인프라 · llm-gpu-farm · 9노드" },
      poly: "118,82 246,68 386,82 358,126",
      pins: [
        { x: 118, y: 82, label: "AWS · US-East", color: "#f59e0b" },
        { x: 246, y: 68, label: "Azure · Europe", color: "#38bdf8" },
        { x: 386, y: 82, label: "GCP · Seoul", color: "#34d399" },
        { x: 358, y: 126, label: "Route53 · DNS", color: "#a78bfa" }
      ],
      items: [
        { csp: "AWS · us-east-2", cost: "$3.12/h", sub: "4× g6.xlarge (NVIDIA L4)" },
        { csp: "GCP · asia-northeast3", cost: "$3.44/h", sub: "4× g2-standard-4 (L4)" },
        { csp: "Azure · swedencentral", cost: "$0.42/h", sub: "1× Open WebUI + O11y" },
        {
          csp: { en: "Unified Network & DNS", ko: "통합 네트워크 · DNS" },
          cost: { en: "Auto", ko: "자동 구성" },
          sub: "SG · SSH · webui.mc-ai.net"
        }
      ],
      total: { en: "$6.98 / hr", ko: "$6.98 / 시간" },
      cap: { en: "FinOps Cap: $10.00/h (70% · OK)", ko: "예산 상한: $10.00/h (70% · 정상)" },
      pct: 70
    },
    scale: {
      tag: { en: "1 Logical Infra · mc-extream · 10,414 VMs", ko: "단일 논리 인프라 · mc-extream · 10,414 VM" },
      poly: "86,88 246,68 386,82 416,162 260,158 158,156",
      pins: [
        { x: 86, y: 88, label: "AWS · Americas", color: "#f59e0b" },
        { x: 158, y: 156, label: "GCP · LatAm", color: "#34d399" },
        { x: 246, y: 68, label: "Azure · IBM · EU", color: "#38bdf8" },
        { x: 260, y: 158, label: "AWS · Africa", color: "#fb7185" },
        { x: 386, y: 82, label: "NCP · NHN · KT · Ali · Ten", color: "#a78bfa" },
        { x: 416, y: 162, label: "Multi-CSP · APAC", color: "#34d399" }
      ],
      items: [
        {
          csp: "AWS · Azure · GCP",
          cost: { en: "105 Reg", ko: "105개 리전" },
          sub: { en: "Americas · Europe · APAC", ko: "미주 · 유럽 · 아태" }
        },
        {
          csp: "Alibaba · Tencent · IBM",
          cost: { en: "33 Reg", ko: "33개 리전" },
          sub: { en: "Global + Mainland CN + EU", ko: "글로벌 · 중국 본토 · 유럽" }
        },
        {
          csp: "NCP · NHN · KT · OpenStack",
          cost: { en: "8 Reg", ko: "8개 리전" },
          sub: { en: "Korea + Private OpenStack", ko: "한국 · 프라이빗 OpenStack" }
        },
        {
          csp: { en: "Verified Lifecycle", ko: "전주기 검증 완료" },
          cost: { en: "0 Orphans", ko: "고아 자원 0" },
          sub: { en: "131ms query · 271s cleanup", ko: "조회 131ms · 종료 271초" }
        }
      ],
      total: { en: "$68.21 / hr", ko: "$68.21 / 시간" },
      cap: { en: "10 CSPs · 146 Regions · 99.6% Running", ko: "10개 CSP · 146개 리전 · 99.6% 정상 구동" },
      pct: 99
    },
    hybrid: {
      tag: { en: "1 Logical Infra · Public + Private OpenStack", ko: "단일 논리 인프라 · 퍼블릭 + 프라이빗 OpenStack" },
      poly: "118,82 246,68 386,82 358,126",
      pins: [
        { x: 118, y: 82, label: "AWS · Bare-Metal", color: "#f59e0b" },
        { x: 246, y: 68, label: "IBM · Frankfurt", color: "#818cf8" },
        { x: 386, y: 82, label: "NCP · OpenStack", color: "#fb7185" },
        { x: 358, y: 126, label: "Alibaba · SG", color: "#34d399" }
      ],
      items: [
        {
          csp: "AWS · us-east-2",
          cost: "$4.08/h",
          sub: { en: "Bare-Metal Host / Site VPN", ko: "베어메탈 호스트 / Site VPN" }
        },
        {
          csp: "IBM · eu-de",
          cost: "$0.39/h",
          sub: { en: "EU Sovereign Worker Pool", ko: "유럽 소버린 워커 풀" }
        },
        {
          csp: "NCP · kr",
          cost: "$0.28/h",
          sub: { en: "Korea Edge & Object S3", ko: "한국 엣지 · Object S3" }
        },
        {
          csp: { en: "OpenStack · On-Prem", ko: "OpenStack · 온프레미스" },
          cost: { en: "Private", ko: "프라이빗" },
          sub: { en: "Dynamic Runtime Registered", ko: "런타임 동적 등록 지원" }
        }
      ],
      total: { en: "$4.75 / hr + On-Prem", ko: "$4.75 / 시간 + 온프레미스" },
      cap: { en: "Site-to-Site VPN (OpenTofu) · Unified Cost", ko: "Site-to-Site VPN (OpenTofu) · 통합 비용 관리" },
      pct: 48
    }
  };

  function renderHeroTopology() {
    const stage = document.getElementById("hero-topo-stage");
    const p = HERO_PRESETS[activeHeroPreset];
    if (!stage || !p) return;
    const t = (v) => (typeof v === "string" ? v : v[currentLang]);

    const pinsSvg = p.pins
      .map(
        (pin) => `
      <circle cx="${pin.x}" cy="${pin.y}" r="8" fill="${pin.color}" opacity="0.22" />
      <circle cx="${pin.x}" cy="${pin.y}" r="4" fill="${pin.color}" stroke="#060a13" stroke-width="1.3" />
      <text x="${pin.x}" y="${pin.y - 9}" fill="#e2e8f0" font-size="8.6" font-weight="700" font-family="JetBrains Mono, monospace" text-anchor="middle">${pin.label}</text>`
      )
      .join("");

    const itemsHtml = p.items
      .map(
        (it) => `
      <div class="hero-ledger-item">
        <div class="hero-ledger-top">
          <span class="hero-ledger-csp">${t(it.csp)}</span>
          <span class="hero-ledger-cost">${t(it.cost)}</span>
        </div>
        <div class="hero-ledger-sub">${t(it.sub)}</div>
      </div>`
      )
      .join("");

    stage.innerHTML = `
      <div class="hero-map-box">
        <span class="hero-map-tag">● ${t(p.tag)}</span>
        <svg class="hero-map-svg" viewBox="0 0 480 205" role="img" aria-label="Global multi-cloud infrastructure map">
          <!-- Subtle Latitude/Longitude Grid -->
          <line x1="0" y1="68" x2="480" y2="68" stroke="rgba(148,163,184,0.07)" />
          <line x1="0" y1="120" x2="480" y2="120" stroke="rgba(148,163,184,0.07)" />
          <line x1="160" y1="0" x2="160" y2="205" stroke="rgba(148,163,184,0.07)" />
          <line x1="320" y1="0" x2="320" y2="205" stroke="rgba(148,163,184,0.07)" />
          <!-- Stylized World Continents -->
          <g fill="rgba(148,163,184,0.16)" stroke="rgba(148,163,184,0.22)" stroke-width="0.7">
            <path d="M44,54 L96,42 L148,54 L142,84 L120,104 L98,108 L80,92 L58,82 Z" />
            <path d="M132,118 L164,124 L178,150 L156,184 L142,182 L134,148 Z" />
            <path d="M214,48 L268,42 L286,62 L274,84 L236,88 L216,74 Z" />
            <path d="M222,94 L274,94 L292,124 L270,168 L248,168 L234,132 L218,116 Z" />
            <path d="M286,44 L398,46 L420,76 L396,112 L352,130 L324,116 L292,98 L280,72 Z" />
            <path d="M376,144 L424,142 L438,168 L412,180 L382,168 Z" />
          </g>
          <!-- Unified Logical Infrastructure Polygon -->
          <polygon points="${p.poly}" fill="rgba(52,211,153,0.12)" stroke="#34d399" stroke-width="1.5" stroke-dasharray="4 3" />
          ${pinsSvg}
        </svg>
      </div>
      <div class="hero-ledger">${itemsHtml}</div>
      <div class="hero-cost-panel">
        <div class="hero-cost-row">
          <span class="hero-cost-total">${currentLang === "ko" ? "통합 비용" : "Live Cost"}: ${t(p.total)}</span>
          <span class="hero-cost-cap">${t(p.cap)}</span>
        </div>
        <span class="hero-cost-track"><span class="hero-cost-fill" style="width:${p.pct}%"></span></span>
      </div>`;
  }

  function renderAll() {
    const tokens = buildTokens();
    applyLiveStatElements(tokens);
    applyStaticI18n(tokens);
    updateBilingualLinks();
    renderHeroTopology();
    renderCapabilityMap(tokens);
    renderDemoSide();
    renderArchDiagram(tokens);
    renderArchInspector(tokens);
    renderCatalogCharts();
    renderCoverageMatrix();
    renderDocsHub(tokens);
    renderConfArchiveBar(tokens);
    renderAdopters();
  }

  async function loadStatsJson() {
    try {
      const resp = await fetch("./stats.json", { cache: "no-cache" });
      if (!resp.ok) return;
      const data = await resp.json();
      if (data && typeof data === "object") {
        liveStats = {
          ...DEFAULT_STATS,
          ...data,
          versions: { ...DEFAULT_STATS.versions, ...(data.versions || {}) },
          tumblebug: { ...DEFAULT_STATS.tumblebug, ...(data.tumblebug || {}) },
          spider: { ...DEFAULT_STATS.spider, ...(data.spider || {}) },
          combined: { ...DEFAULT_STATS.combined, ...(data.combined || {}) },
          apis: { ...DEFAULT_STATS.apis, ...(data.apis || {}) },
          coverage: { ...DEFAULT_STATS.coverage, ...(data.coverage || {}) },
          catalog: { ...DEFAULT_STATS.catalog, ...(data.catalog || {}) },
          docs: { ...DEFAULT_STATS.docs, ...(data.docs || {}) }
        };
        renderAll();
      }
    } catch {
      // Offline / file:// fallback: DEFAULT_STATS already rendered
    }
  }

  /* =========================================================================
   * 7. Event Bindings
   * ========================================================================= */
  document.addEventListener("DOMContentLoaded", () => {
    const langToggle = document.getElementById("langToggle");
    if (langToggle) {
      langToggle.addEventListener("click", () => {
        currentLang = currentLang === "en" ? "ko" : "en";
        localStorage.setItem("cb-lang", currentLang);
        renderAll();
      });
    }

    // Hero interactive multi-cloud topology presets
    document.querySelectorAll("[data-hero-preset]").forEach((btn) => {
      btn.addEventListener("click", () => {
        activeHeroPreset = btn.getAttribute("data-hero-preset");
        document.querySelectorAll("[data-hero-preset]").forEach((b) => b.classList.remove("active"));
        btn.classList.add("active");
        renderHeroTopology();
      });
    });

    // Per-step smooth 30fps video player controls
    document.querySelectorAll("[data-demo-id]").forEach((btn) => {
      btn.addEventListener("click", () => {
        selectDemo(btn.getAttribute("data-demo-id"));
      });
    });

    const demoVideo = document.getElementById("demo-video");
    const playBtn = document.getElementById("demo-play-btn");
    const prevBtn = document.getElementById("demo-prev-btn");
    const nextBtn = document.getElementById("demo-next-btn");
    const progBar = document.getElementById("demo-progress");
    const progFill = document.getElementById("demo-progress-fill");
    const zoomBtn = document.getElementById("demo-zoom-btn");

    if (prevBtn) prevBtn.addEventListener("click", () => goToDemoStep(activeDemoChapter - 1));
    if (nextBtn) nextBtn.addEventListener("click", () => goToDemoStep(activeDemoChapter + 1));

    if (demoVideo) {
      demoVideo.addEventListener("timeupdate", () => {
        if (progFill && demoVideo.duration) {
          progFill.style.width = `${Math.min(100, (demoVideo.currentTime / demoVideo.duration) * 100).toFixed(1)}%`;
        }
      });
      demoVideo.addEventListener("ended", () => {
        // Seamlessly advance to next step clip when current real clip finishes
        goToDemoStep(activeDemoChapter + 1);
      });
      demoVideo.addEventListener("play", () => {
        if (playBtn) playBtn.textContent = "❚❚";
      });
      demoVideo.addEventListener("pause", () => {
        if (playBtn) playBtn.textContent = "▶";
      });
      demoVideo.addEventListener("click", () => {
        if (demoVideo.paused) demoVideo.play().catch(() => {});
        else demoVideo.pause();
      });

      // Pause demo clip automatically when scrolled off-screen so background playback never steals focus or CPU
      const demoSection = document.getElementById("demos");
      if (demoSection && "IntersectionObserver" in window) {
        let userPaused = false;
        if (playBtn) {
          playBtn.addEventListener("click", () => {
            userPaused = !demoVideo.paused;
          }, { capture: true });
        }
        const obs = new IntersectionObserver(
          (entries) => {
            entries.forEach((entry) => {
              if (!entry.isIntersecting) {
                if (!demoVideo.paused) demoVideo.pause();
              } else if (!userPaused && demoVideo.paused) {
                demoVideo.play().catch(() => {});
              }
            });
          },
          { threshold: 0.15 }
        );
        obs.observe(demoSection);
      }
    }

    if (playBtn && demoVideo) {
      playBtn.addEventListener("click", () => {
        if (demoVideo.paused) demoVideo.play().catch(() => {});
        else demoVideo.pause();
      });
    }

    if (progBar && demoVideo) {
      progBar.addEventListener("click", (e) => {
        const rect = progBar.getBoundingClientRect();
        const ratio = Math.max(0, Math.min(1, (e.clientX - rect.left) / rect.width));
        if (demoVideo.duration) demoVideo.currentTime = ratio * demoVideo.duration;
      });
    }

    document.querySelectorAll("[data-vid-speed]").forEach((btn) => {
      btn.addEventListener("click", () => {
        activeDemoSpeed = Number(btn.getAttribute("data-vid-speed")) || 1;
        document.querySelectorAll("[data-vid-speed]").forEach((b) => b.classList.remove("active"));
        btn.classList.add("active");
        if (demoVideo) demoVideo.playbackRate = activeDemoSpeed;
      });
    });

    if (zoomBtn && demoVideo) {
      zoomBtn.addEventListener("click", (e) => {
        e.stopPropagation();
        if (demoVideo.requestFullscreen) demoVideo.requestFullscreen();
        else if (demoVideo.webkitEnterFullscreen) demoVideo.webkitEnterFullscreen();
      });
    }

    const cmapSection = document.getElementById("capability-map");
    if (cmapSection) {
      cmapSection.addEventListener("click", (e) => {
        const pill = e.target.closest("[data-cmap-scenario]");
        const nodeBtn = e.target.closest("[data-cmap-node]");
        let refocus = "";
        if (pill) {
          activeCmapScenario = pill.getAttribute("data-cmap-scenario");
          activeCmapNode = "";
          refocus = `[data-cmap-scenario="${activeCmapScenario}"]`;
        } else if (nodeBtn) {
          const id = nodeBtn.getAttribute("data-cmap-node");
          activeCmapNode = activeCmapNode === id ? "" : id;
          refocus = `.cmap [data-cmap-node="${id}"]`;
        } else if (e.target.closest("[data-cmap-back]")) {
          refocus = `.cmap [data-cmap-node="${activeCmapNode}"]`;
          activeCmapNode = "";
        } else {
          return;
        }
        renderCapabilityMap(buildTokens());
        // The map is re-rendered, so hand keyboard focus back to the control that was used
        const target = cmapSection.querySelector(refocus);
        if (target) target.focus({ preventScroll: true });
      });
    }

    document.querySelectorAll("[data-flow-filter]").forEach((btn) => {
      btn.addEventListener("click", () => {
        activeFlowFilter = btn.getAttribute("data-flow-filter");
        document.querySelectorAll("[data-flow-filter]").forEach((b) => b.classList.remove("active"));
        btn.classList.add("active");
        renderArchDiagram(buildTokens());
      });
    });

    document.querySelectorAll("[data-cat-view]").forEach((btn) => {
      btn.addEventListener("click", () => {
        activeCatView = btn.getAttribute("data-cat-view");
        document.querySelectorAll("[data-cat-view]").forEach((b) => b.classList.remove("active"));
        btn.classList.add("active");
        renderCatalogCharts();
      });
    });

    document.querySelectorAll("[data-res-filter]").forEach((btn) => {
      btn.addEventListener("click", () => {
        activeResFilter = btn.getAttribute("data-res-filter");
        document.querySelectorAll("[data-res-filter]").forEach((b) => b.classList.remove("active"));
        btn.classList.add("active");
        renderCoverageMatrix();
      });
    });

    document.querySelectorAll("[data-code-tab]").forEach((btn) => {
      btn.addEventListener("click", () => {
        const id = btn.getAttribute("data-code-tab");
        document.querySelectorAll("[data-code-tab]").forEach((b) => b.classList.remove("active"));
        document.querySelectorAll("[data-code-panel]").forEach((p) => p.classList.remove("active"));
        btn.classList.add("active");
        const panel = document.querySelector(`[data-code-panel="${id}"]`);
        if (panel) panel.classList.add("active");
      });
    });

    const copyBtn = document.getElementById("copyCodeBtn");
    if (copyBtn) {
      copyBtn.addEventListener("click", async () => {
        const activePanel = document.querySelector(".code-panel.active code");
        if (!activePanel) return;
        try {
          await navigator.clipboard.writeText(activePanel.textContent.trim());
          copyBtn.textContent = currentLang === "ko" ? "복사됨 ✓" : "Copied ✓";
          setTimeout(() => {
            copyBtn.textContent = I18N[currentLang]["qs.copy"];
          }, 1600);
        } catch {
          copyBtn.textContent = "Error";
        }
      });
    }

    const docTabs = Array.from(document.querySelectorAll("[data-doc-cat]"));
    const docsGrid = document.getElementById("docs-grid");
    const activateDocTab = (btn, shouldFocus = false) => {
      activeDocCat = btn.getAttribute("data-doc-cat");
      docTabs.forEach((b) => {
        const isActive = b === btn;
        b.classList.toggle("active", isActive);
        b.setAttribute("aria-selected", String(isActive));
        b.setAttribute("tabindex", isActive ? "0" : "-1");
      });
      if (docsGrid && btn.id) {
        docsGrid.setAttribute("aria-labelledby", btn.id);
      }
      renderDocsHub(buildTokens());
      if (shouldFocus) btn.focus();
    };

    docTabs.forEach((btn, idx) => {
      btn.addEventListener("click", () => activateDocTab(btn));
      btn.addEventListener("keydown", (e) => {
        if (e.key === "ArrowRight") {
          e.preventDefault();
          activateDocTab(docTabs[(idx + 1) % docTabs.length], true);
        } else if (e.key === "ArrowLeft") {
          e.preventDefault();
          activateDocTab(docTabs[(idx - 1 + docTabs.length) % docTabs.length], true);
        } else if (e.key === "Home") {
          e.preventDefault();
          activateDocTab(docTabs[0], true);
        } else if (e.key === "End") {
          e.preventDefault();
          activateDocTab(docTabs[docTabs.length - 1], true);
        }
      });
    });

    renderAll();
    loadStatsJson();
  });
})();
