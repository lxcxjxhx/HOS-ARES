"""B625 · G3 合同冻结：schema 与真实输出互相校验，防止重写前接口漂移。"""

from __future__ import annotations

import json
import subprocess
import sys
from pathlib import Path
from typing import Any

import jsonschema  # type: ignore[import-untyped]
from capsule_fixture import capsule
from script_module import load_script_module  # noqa: E402

from hos_ares.report.lint import build_manifest
from hos_ares.report.render import FindingView, ReportInput, render_json

ROOT = Path(__file__).resolve().parents[2]
CONTRACTS = ROOT / "contracts"


def _schema(name: str) -> dict[str, Any]:
    raw: Any = json.loads((CONTRACTS / name).read_text(encoding="utf-8"))
    assert isinstance(raw, dict)
    return raw


def _validate(schema: dict[str, Any], payload: Any) -> None:
    jsonschema.validate(instance=payload, schema=schema)


def _finding() -> FindingView:
    return FindingView(
        finding_id="F-contract-1",
        title="对象级授权缺失",
        asset_id="ASSET-A",
        oracle_id="idor_cross_account",
        cwe="CWE-639",
        severity="high",
        confidence=0.95,
        route_strength="contract",
        route_ref="route://contract/7f3a2c11d9e04b58",
        capsule_id="a" * 64,
        self_sha256="a" * 64,
        replay_status="OK",
        replay_at=1761966849,
        template_sha256="b" * 64,
        situation="secondary 账号读取了 primary 的对象",
        impact="可读取他用户数据",
        advice="补齐对象级鉴权",
    )


def _report() -> ReportInput:
    return ReportInput(
        engagement="ENG-CONTRACT",
        profile_hash="h" * 64,
        image_digest="d" * 64,
        root_sha256="0" * 64,
        routeset_sha256=["e" * 64],
        resolver_version="1.0.0",
        findings=(_finding(),),
        rules={"hos_ares/idor_cross_account/CWE-639": {
            "short": "对象级越权", "full": "对象级授权缺失", "owasp": ["WSTG-ATHZ-02"],
        }},
        coverage={"zero_hit_tags": ["graphql_endpoint"], "by_source": {"machine_observed": 1}},
        frameworks=["owasp", "cwe"],
        render_time="2026-12-17T00:00:00Z",
        capsule_dir="capsules",
    )


def test_capsule_schema_is_frozen_from_model() -> None:
    mod: Any = load_script_module("export_contracts", ROOT / "scripts" / "export_contracts.py")
    assert mod.capsule_schema() == _schema("capsule-v1.1.schema.json")
    _validate(_schema("capsule-v1.1.schema.json"), capsule().model_dump(mode="json"))


def test_report_json_matches_frozen_schema() -> None:
    payload = render_json(_report())
    _validate(_schema("report-v1.schema.json"), payload)
    assert payload["schema"] == "hos-ares.report/v1"


def test_report_manifest_matches_frozen_schema() -> None:
    manifest = build_manifest(
        markdown="# report\n",
        sarif={"version": "2.1.0", "runs": []},
        js={"schema": "hos-ares.report/v1", "findings": []},
        extra_files={"bounds.json": "f" * 64},
    )
    _validate(_schema("report-manifest-v1.schema.json"), manifest)


def test_doctor_cli_json_matches_frozen_schema() -> None:
    proc = subprocess.run(
        [sys.executable, "-m", "hos_ares_cli.cmd_doctor", "--json", "--only", "python"],
        cwd=str(ROOT), capture_output=True, text=True, encoding="utf-8", errors="replace",
    )
    payload: Any = json.loads(proc.stdout)
    _validate(_schema("cli-doctor-v1.schema.json"), payload)
    assert payload["exit"] in (0, 1)
