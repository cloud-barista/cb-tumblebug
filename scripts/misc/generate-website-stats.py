#!/usr/bin/env python3
"""
Generate website/stats.json from the CB-Tumblebug repository, assets, docs,
and sister CB-Spider repository (via GitHub API or local sibling checkout).

Designed to run both locally and inside .github/workflows/deploy-pages.yaml
with zero external pip dependencies required (uses PyYAML when available,
with pure-stdlib fallbacks).
"""

from __future__ import annotations

import json
import os
import re
import subprocess
import sys
import urllib.error
import urllib.request
from datetime import datetime, timezone
from pathlib import Path

try:
    import yaml  # type: ignore
except ImportError:
    yaml = None

REPO_ROOT = Path(__file__).resolve().parents[2]
OUTPUT_PATH = REPO_ROOT / "website" / "stats.json"


def run_git(repo_dir: Path, args: list[str]) -> str | None:
    try:
        res = subprocess.run(
            ["git", "-C", str(repo_dir), *args],
            capture_output=True,
            text=True,
            check=True,
            timeout=20,
        )
        return res.stdout.strip()
    except Exception:
        return None


def load_existing_stats() -> dict:
    if OUTPUT_PATH.exists():
        try:
            return json.loads(OUTPUT_PATH.read_text(encoding="utf-8"))
        except Exception:
            pass
    return {}


def github_api_request(url: str) -> tuple[dict | list | None, dict[str, str]]:
    headers = {
        "Accept": "application/vnd.github+json",
        "User-Agent": "cloud-barista-website-stats-generator",
    }
    token = os.environ.get("GITHUB_TOKEN") or os.environ.get("GH_TOKEN")
    if token:
        headers["Authorization"] = f"Bearer {token}"

    req = urllib.request.Request(url, headers=headers)
    try:
        with urllib.request.urlopen(req, timeout=15) as resp:
            body = json.loads(resp.read().decode("utf-8"))
            resp_headers = {k.lower(): v for k, v in resp.headers.items()}
            return body, resp_headers
    except (urllib.error.URLError, TimeoutError, ValueError):
        return None, {}


def parse_last_page_from_link(link_header: str) -> int | None:
    if not link_header:
        return None
    m = re.search(r'[?&]page=(\d+)>;\s*rel="last"', link_header)
    return int(m.group(1)) if m else None


def get_github_count(repo: str, endpoint: str) -> int | None:
    data, headers = github_api_request(f"https://api.github.com/repos/{repo}/{endpoint}?per_page=1")
    if data is None:
        return None
    last = parse_last_page_from_link(headers.get("link", ""))
    if last is not None:
        return last
    return len(data) if isinstance(data, list) else None


def collect_tumblebug_git() -> dict:
    first_commit = run_git(REPO_ROOT, ["log", "--reverse", "--format=%cs"])
    first_date = first_commit.splitlines()[0].strip() if first_commit else "2019-06-18"
    commits_str = run_git(REPO_ROOT, ["rev-list", "--count", "HEAD"])
    tags_str = run_git(REPO_ROOT, ["tag"])
    latest_tag = run_git(REPO_ROOT, ["describe", "--tags", "--abbrev=0"])

    return {
        "firstCommitDate": first_date or "2019-06-18",
        "commits": int(commits_str) if commits_str and commits_str.isdigit() else 5544,
        "tags": len([t for t in (tags_str or "").splitlines() if t.strip()]) if tags_str else 211,
        "latestTag": latest_tag or "v0.14.1",
    }


def collect_spider_git(prev: dict) -> dict:
    prev_sp = prev.get("spider", {})
    result = {
        "firstCommitDate": prev_sp.get("firstCommitDate", "2019-09-24"),
        "commits": prev_sp.get("commits", 6188),
        "tags": prev_sp.get("tags", 231),
        "latestTag": prev_sp.get("latestTag", "v0.14.1"),
    }

    # 1. Prefer GitHub API in CI (or when GITHUB_TOKEN is set)
    use_api = bool(os.environ.get("GITHUB_ACTIONS") or os.environ.get("GITHUB_TOKEN") or os.environ.get("GH_TOKEN"))
    sibling_spider = REPO_ROOT.parent / "cb-spider"

    if not use_api and (sibling_spider / ".git").exists():
        c = run_git(sibling_spider, ["rev-list", "--count", "HEAD"])
        t = run_git(sibling_spider, ["tag"])
        lt = run_git(sibling_spider, ["describe", "--tags", "--abbrev=0"])
        if c and c.isdigit():
            result["commits"] = int(c)
        if t:
            result["tags"] = len([x for x in t.splitlines() if x.strip()])
        if lt:
            result["latestTag"] = lt
        return result

    commits = get_github_count("cloud-barista/cb-spider", "commits")
    tags = get_github_count("cloud-barista/cb-spider", "tags")
    rel, _ = github_api_request("https://api.github.com/repos/cloud-barista/cb-spider/releases/latest")
    if commits:
        result["commits"] = commits
    if tags:
        result["tags"] = tags
    if isinstance(rel, dict) and rel.get("tag_name"):
        result["latestTag"] = rel["tag_name"]

    return result


def parse_helm_versions() -> dict:
    values_path = REPO_ROOT / "deployments" / "helm" / "cb-tumblebug" / "values.yaml"
    versions = {
        "tumblebug": "0.14.1",
        "spider": "0.14.1",
        "terrarium": "0.1.4",
        "mapui": "0.14.0",
    }
    if not values_path.exists():
        return versions

    text = values_path.read_text(encoding="utf-8")
    if yaml is not None:
        data = yaml.safe_load(text) or {}
        images = data.get("images", {})
        for key in list(versions.keys()):
            val = images.get(key)
            if isinstance(val, str) and ":" in val:
                versions[key] = val.rsplit(":", 1)[1].lstrip("v")
        return versions

    for key in list(versions.keys()):
        m = re.search(rf"^\s+{key}:\s*['\"]?[^:\s'\"]+:v?([0-9][^\s'\"]+)", text, re.M)
        if m:
            versions[key] = m.group(1)
    return versions


def count_openapi_ops() -> int:
    swagger_path = REPO_ROOT / "src" / "interface" / "rest" / "docs" / "swagger.yaml"
    if not swagger_path.exists():
        return 384
    text = swagger_path.read_text(encoding="utf-8")
    methods = {"get", "post", "put", "delete", "patch", "head", "options"}
    if yaml is not None:
        data = yaml.safe_load(text) or {}
        paths = data.get("paths", {})
        return sum(
            1
            for ops in paths.values()
            if isinstance(ops, dict)
            for m in ops
            if str(m).lower() in methods
        )
    # Stdlib fallback: 4-space indented HTTP method keys under paths:
    in_paths = False
    count = 0
    for line in text.splitlines():
        if line.startswith("paths:"):
            in_paths = True
            continue
        if in_paths and line and not line.startswith(" "):
            break
        if in_paths and re.match(r"^    (get|post|put|delete|patch|head|options):\s*$", line):
            count += 1
    return count or 384


def count_mcp_tools() -> int:
    mcp_path = REPO_ROOT / "src" / "interface" / "mcp" / "tb-mcp.py"
    if not mcp_path.exists():
        return 67
    src = mcp_path.read_text(encoding="utf-8")
    # Count @tool(...) and @mcp.tool(...) decorators on functions
    matches = re.findall(r"^\s*@(?:mcp\.)?tool\b", src, re.M)
    return len(matches) if matches else 67


def parse_assets_info(prev: dict) -> dict:
    info_path = REPO_ROOT / "assets" / "assets.dump.gz.info"
    prev_cat = prev.get("catalog", {})
    default_analytics = {
        "totalGpuSpecs": 2807,
        "totalArm64Specs": 11583,
        "latencyPairs": 10890,
        "osBreakdown": {
            "linux": 208212,
            "windows": 25936,
            "other": 454,
            "gpuImages": 90954,
            "basicImages": 11258,
        },
        "specsByCsp": [
            {"csp": "azure", "name": "Azure", "specs": 49954, "priced": 46006, "pricedPct": 92, "gpu": 795, "arm64": 2848, "images": 906, "minHr": 0.0052, "medHr": 1.925, "maxHr": 274.46},
            {"csp": "aws", "name": "AWS", "specs": 22001, "priced": 21576, "pricedPct": 98, "gpu": 756, "arm64": 7068, "images": 231722, "minHr": 0.0028, "medHr": 1.997, "maxHr": 431.88},
            {"csp": "gcp", "name": "GCP", "specs": 12388, "priced": 11573, "pricedPct": 93, "gpu": 334, "arm64": 1346, "images": 273, "minHr": 0.0076, "medHr": 1.715, "maxHr": 134.76},
            {"csp": "alibaba", "name": "Alibaba", "specs": 8861, "priced": 8444, "pricedPct": 95, "gpu": 484, "arm64": 321, "images": 432, "minHr": 0.0039, "medHr": 0.648, "maxHr": 144.97},
            {"csp": "tencent", "name": "Tencent", "specs": 3049, "priced": 3047, "pricedPct": 100, "gpu": 132, "arm64": 0, "images": 248, "minHr": 0.0100, "medHr": 0.670, "maxHr": 41.07},
            {"csp": "ibm", "name": "IBM", "specs": 2003, "priced": 1985, "pricedPct": 99, "gpu": 111, "arm64": 0, "images": 820, "minHr": 0.0380, "medHr": 1.907, "maxHr": 118.50},
            {"csp": "ncp", "name": "NCP", "specs": 407, "priced": 393, "pricedPct": 97, "gpu": 105, "arm64": 0, "images": 84, "minHr": 0.0110, "medHr": 0.719, "maxHr": 36.76},
            {"csp": "kt", "name": "KT Cloud", "specs": 220, "priced": 77, "pricedPct": 35, "gpu": 81, "arm64": 0, "images": 24, "minHr": 0.0185, "medHr": 0.615, "maxHr": 8.95},
            {"csp": "nhn", "name": "NHN", "specs": 71, "priced": 71, "pricedPct": 100, "gpu": 9, "arm64": 0, "images": 85, "minHr": 0.0099, "medHr": 0.295, "maxHr": 35.41},
            {"csp": "openstack", "name": "OpenStack", "specs": 6, "priced": 0, "pricedPct": 0, "gpu": 0, "arm64": 0, "images": 8, "minHr": None, "medHr": None, "maxHr": None},
        ],
        "gpuModels": [
            {"model": "NVIDIA T4", "specs": 480, "csps": ["AWS", "Azure", "Alibaba", "Tencent", "NCP", "NHN", "KT"], "minHr": 0.46, "medHr": 1.85},
            {"model": "NVIDIA L4", "specs": 385, "csps": ["AWS", "GCP", "IBM", "NCP"], "minHr": 0.20, "medHr": 1.81},
            {"model": "NVIDIA A10", "specs": 356, "csps": ["Alibaba", "Azure"], "minHr": 0.25, "medHr": 2.29},
            {"model": "NVIDIA RTX PRO 6000", "specs": 168, "csps": ["Azure", "GCP"], "minHr": 0.32, "medHr": 4.50},
            {"model": "NVIDIA A100", "specs": 152, "csps": ["AWS", "Azure", "GCP", "Tencent", "NHN", "KT"], "minHr": 3.67, "medHr": 14.69},
            {"model": "NVIDIA V100", "specs": 146, "csps": ["AWS", "Alibaba", "IBM", "Tencent", "KT"], "minHr": 1.72, "medHr": 6.28},
            {"model": "NVIDIA A10G", "specs": 144, "csps": ["AWS"], "minHr": 1.01, "medHr": 4.10},
            {"model": "NVIDIA H100", "specs": 142, "csps": ["AWS", "Azure", "GCP", "IBM"], "minHr": 6.88, "medHr": 22.12},
            {"model": "NVIDIA L40S", "specs": 98, "csps": ["AWS", "IBM"], "minHr": 1.86, "medHr": 6.50},
            {"model": "NVIDIA L20", "specs": 81, "csps": ["Alibaba", "Tencent"], "minHr": 0.17, "medHr": 3.01},
        ],
        "priceTiers": [
            {"tier": "<$0.10/h", "count": 5185},
            {"tier": "$0.10–$0.50/h", "count": 21171},
            {"tier": "$0.50–$2/h", "count": 24096},
            {"tier": "$2–$10/h", "count": 34362},
            {"tier": "$10+/h", "count": 8358},
            {"tier": "Unpriced", "count": 5788},
        ],
        "bench4v16g": [
            {"csp": "AWS", "specs": 720, "minHr": 0.0896, "medHr": 0.2342},
            {"csp": "Azure", "specs": 1434, "minHr": 0.0896, "medHr": 0.2400},
            {"csp": "Tencent", "specs": 136, "minHr": 0.0900, "medHr": 0.2000},
            {"csp": "Alibaba", "specs": 397, "minHr": 0.0940, "medHr": 0.1816},
            {"csp": "GCP", "specs": 466, "minHr": 0.1115, "medHr": 0.2141},
            {"csp": "NHN", "specs": 3, "minHr": 0.1615, "medHr": 0.1954},
            {"csp": "KT Cloud", "specs": 2, "minHr": 0.1621, "medHr": 0.1824},
            {"csp": "NCP", "specs": 17, "minHr": 0.1745, "medHr": 0.1892},
            {"csp": "IBM", "specs": 35, "minHr": 0.1930, "medHr": 0.2330},
        ],
    }

    catalog = {
        "specs": prev_cat.get("specs", 98960),
        "images": prev_cat.get("images", 234602),
        "pricedPct": prev_cat.get("pricedPct", 94),
        "gpuSpecs": prev_cat.get("gpuSpecs", default_analytics["totalGpuSpecs"]),
        "arm64Specs": prev_cat.get("arm64Specs", default_analytics["totalArm64Specs"]),
        "latencyPairs": prev_cat.get("latencyPairs", default_analytics["latencyPairs"]),
        "snapshotDate": prev_cat.get("snapshotDate", ""),
        "byCsp": prev_cat.get("byCsp", {}),
        "analytics": prev_cat.get("analytics", default_analytics),
    }
    if not info_path.exists():
        return catalog

    text = info_path.read_text(encoding="utf-8")
    m_created = re.search(r"^created:\s*(.+)$", text, re.M)
    if m_created:
        catalog["snapshotDate"] = m_created.group(1).strip().split()[0]

    m_sum = re.search(r"summary:\s*(\d+)\s+specs\s+\((\d+)%\s+priced\),\s*(\d+)\s+images", text)
    if m_sum:
        catalog["specs"] = int(m_sum.group(1))
        catalog["pricedPct"] = int(m_sum.group(2))
        catalog["images"] = int(m_sum.group(3))

    by_csp = {}
    for line in text.splitlines():
        m_row = re.match(r"^([a-z0-9_-]+)\s+(\d+)\s+(\d+)\s+(\d+)%\s*$", line.strip())
        if m_row:
            by_csp[m_row.group(1)] = {
                "images": int(m_row.group(2)),
                "specs": int(m_row.group(3)),
                "pricedPct": int(m_row.group(4)),
            }
    if by_csp:
        catalog["byCsp"] = by_csp
        # Keep per-CSP specs/images/pricedPct in analytics synchronized with assets.dump.gz.info
        for row in catalog["analytics"].get("specsByCsp", []):
            key = row.get("csp")
            if key in by_csp:
                row["specs"] = by_csp[key]["specs"]
                row["images"] = by_csp[key]["images"]
                row["pricedPct"] = by_csp[key]["pricedPct"]

    return catalog


def parse_csp_coverage() -> dict:
    canonical_csps = ["aws", "azure", "gcp", "alibaba", "tencent", "ibm", "ncp", "nhn", "kt", "openstack"]
    regions_by_csp: dict[str, int] = {}
    managed_k8s: list[str] = []
    csi_providers: list[str] = []
    rdbms_csps: list[str] = []

    def load_yaml_file(rel: str) -> dict:
        p = REPO_ROOT / rel
        if not p.exists() or yaml is None:
            return {}
        return yaml.safe_load(p.read_text(encoding="utf-8")) or {}

    if yaml is not None:
        cloudinfo = load_yaml_file("assets/cloudinfo.yaml").get("cloud", {})
        for csp in canonical_csps:
            if csp in cloudinfo and isinstance(cloudinfo[csp], dict):
                regions_by_csp[csp] = len(cloudinfo[csp].get("region", {}) or {})

        k8sinfo = load_yaml_file("assets/k8sclusterinfo.yaml").get("k8scluster", {})
        managed_k8s = sorted([k for k in k8sinfo.keys() if k in canonical_csps])

        csiinfo = load_yaml_file("assets/k8sstorageinfo.yaml").get("k8sstorage", {}).get("providers", {})
        csi_providers = sorted(list(csiinfo.keys()))

        dbinfo = load_yaml_file("assets/rdbmsinfo.yaml").get("dbms", {})
        rdbms_csps = sorted([k for k in dbinfo.keys() if k in canonical_csps])
    else:
        # Fallback defaults if PyYAML is not installed
        regions_by_csp = {
            "aws": 33, "azure": 48, "gcp": 43, "alibaba": 32, "tencent": 17,
            "ibm": 13, "ncp": 3, "nhn": 3, "kt": 1, "openstack": 1,
        }
        managed_k8s = ["alibaba", "aws", "azure", "gcp", "ibm", "ncp", "nhn", "tencent"]
        csi_providers = ["alibaba", "aws", "azure", "gcp", "ibm", "ncp", "nhn", "onprem", "tencent"]
        rdbms_csps = ["alibaba", "aws", "azure", "gcp", "ibm", "ncp", "nhn", "openstack", "tencent"]

    total_regions = sum(regions_by_csp.values())
    return {
        "cspCount": len(regions_by_csp) or 10,
        "totalRegions": total_regions,
        "regionsByCsp": regions_by_csp,
        "managedK8sCsps": managed_k8s,
        "csiProviders": csi_providers,
        "rdbmsCsps": rdbms_csps,
    }


def count_docs() -> dict:
    feat_dir = REPO_ROOT / "docs" / "feature_guide"
    usecase_dir = REPO_ROOT / "docs" / "usecase" / "en"
    test_dir = REPO_ROOT / "docs" / "testing" / "en"
    usecase_readmes = list((REPO_ROOT / "scripts" / "usecases").glob("*/README.md")) if (REPO_ROOT / "scripts" / "usecases").exists() else []
    deploy_readmes = list((REPO_ROOT / "deployments").glob("**/README.md")) if (REPO_ROOT / "deployments").exists() else []

    feature_guides = len([p for p in feat_dir.glob("*.md") if p.name.lower() != "readme.md"]) if feat_dir.exists() else 22
    usecase_guides = len([p for p in usecase_dir.glob("*.md") if p.name.lower() != "readme.md"]) if usecase_dir.exists() else 15
    testing_guides = len(list(test_dir.glob("*.md"))) if test_dir.exists() else 6
    design_docs = len(usecase_readmes) + len(deploy_readmes) + 1  # + src/interface/mcp/architecture.md
    return {
        "featureGuides": feature_guides,
        "useCaseGuides": usecase_guides,
        "testingGuides": testing_guides,
        "designAndUseCases": design_docs,
    }


def main() -> int:
    prev = load_existing_stats()
    tb = collect_tumblebug_git()
    sp = collect_spider_git(prev)
    versions = parse_helm_versions()
    coverage = parse_csp_coverage()
    catalog = parse_assets_info(prev)
    docs = count_docs()

    # Keep latest version synced between helm values and git tag
    tb_ver = versions.get("tumblebug") or tb["latestTag"].lstrip("v")
    sp_ver = versions.get("spider") or sp["latestTag"].lstrip("v")

    stats = {
        "generatedAt": datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"),
        "firstCommitDate": tb["firstCommitDate"],
        "versions": {
            "tumblebug": f"v{tb_ver.lstrip('v')}",
            "spider": f"v{sp_ver.lstrip('v')}",
            "terrarium": f"v{versions.get('terrarium', '0.1.4').lstrip('v')}",
            "mapui": f"v{versions.get('mapui', '0.14.0').lstrip('v')}",
        },
        "tumblebug": tb,
        "spider": sp,
        "combined": {
            "commits": tb["commits"] + sp["commits"],
            "tags": tb["tags"] + sp["tags"],
        },
        "apis": {
            "openapiOps": count_openapi_ops(),
            "mcpTools": count_mcp_tools(),
        },
        "coverage": coverage,
        "catalog": catalog,
        "docs": docs,
    }

    OUTPUT_PATH.parent.mkdir(parents=True, exist_ok=True)
    OUTPUT_PATH.write_text(json.dumps(stats, indent=2, ensure_ascii=False) + "\n", encoding="utf-8")
    print(f"Wrote {OUTPUT_PATH.relative_to(REPO_ROOT)}")
    print(
        f"  versions={stats['versions']} commits={stats['combined']['commits']} "
        f"tags={stats['combined']['tags']} openapi={stats['apis']['openapiOps']} "
        f"mcp={stats['apis']['mcpTools']} specs={catalog['specs']} images={catalog['images']} "
        f"regions={coverage['totalRegions']}"
    )
    return 0


if __name__ == "__main__":
    sys.exit(main())
