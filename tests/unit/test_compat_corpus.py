"""B629 · G6 兼容性语料：用当前 Python 实现执行 JSON 向量，给未来 Rust/Go 对照。"""

from __future__ import annotations

import json
from pathlib import Path
from typing import Any

import pytest
from capsule_fixture import capsule

from hos_ares.report.lint import build_manifest
from hos_ares.report.render import render_json
from hos_ares_core.blackboard import EventLog
from hos_ares_core.evidence import chain_capsules, verify_chain, verify_self_sha
from hos_ares_core.guard.approval import ApprovalGate, ApprovalRequired
from hos_ares_core.guard.errors import NoApprovalGate
from hos_ares_core.sandbox.runner import ExecResult
from hos_ares_core.store import Store

ROOT = Path(__file__).resolve().parents[2]
CORPUS = ROOT / "contracts" / "corpus"


def _load(name: str) -> dict[str, Any]:
    raw: Any = json.loads((CORPUS / name).read_text(encoding="utf-8"))
    assert isinstance(raw, dict)
    return raw


def test_approval_flow_corpus_matches_reference(tmp_path: Path) -> None:
    data = _load("approval-flow-v1.json")
    store = Store(str(tmp_path / "approval.db")).init()
    gate = ApprovalGate.from_spec(
        data["gate_spec"], store=store, events=EventLog(store), task_id="T-CORPUS",
    )
    default_gate = ApprovalGate.from_spec([])
    action = str(data["action_class"])
    for step in data["steps"]:
        expect = str(step["expect"])
        if step["op"] == "require_default":
            with pytest.raises(NoApprovalGate):
                default_gate.require(action, now=int(step["now"]))
        elif step["op"] == "require":
            with pytest.raises(ApprovalRequired):
                gate.require(action, now=int(step["now"]), impact=step["impact"])
        elif step["op"] == "decide":
            args: dict[str, Any] = {
                "approved": bool(step["approved"]), "by": str(step["by"]),
                "lease_owner": str(step["lease_owner"]), "now": int(step["now"]),
            }
            if expect == "PermissionError":
                with pytest.raises(PermissionError):
                    gate.decide(action, **args)
            else:
                gate.decide(action, **args)
        else:
            raise AssertionError(f"未知步骤：{step['op']}")
    rows = store.conn.execute(
        "SELECT action_class, impact_json, state, decided_by, reason FROM approvals ORDER BY rowid"
    ).fetchall()
    got = [
        {
            "action_class": row["action_class"],
            "impact": json.loads(row["impact_json"]),
            "state": row["state"],
            "decided_by": row["decided_by"],
            "reason": row["reason"] or "",
        }
        for row in rows
    ]
    assert got == data["expected_rows"]


def test_capsule_payload_fixtures_match_reference() -> None:
    for body, name in (("a", "capsule-a.payload.json"), ("b", "capsule-b.payload.json")):
        fixture: Any = json.loads((CORPUS / "fixtures" / name).read_text(encoding="utf-8"))
        assert fixture == capsule(probe_body=body).hash_payload()


def test_capsule_chain_corpus_matches_reference() -> None:
    data = _load("capsule-chain-v1.json")
    caps = [capsule(probe_body=str(body)) for body in data["probe_bodies"]]
    chain = chain_capsules(caps)
    assert chain[0].chain.prev_sha256 == data["genesis_prev_sha256"]
    assert [
        {"self_sha256": cap.chain.self_sha256, "prev_sha256": cap.chain.prev_sha256}
        for cap in chain
    ] == data["expected_chain"]
    assert verify_chain(chain).ok is data["verify_ok"]
    tampered = chain[0].model_copy(update={"confidence": chain[0].confidence + 0.01})
    assert verify_self_sha(tampered) is not data["tamper_detected"]


def test_report_corpus_matches_reference() -> None:
    from test_contract_freeze import _report

    expected = _load("report-v1.json")["expected"]
    payload = render_json(_report())
    finding = payload["findings"][0]
    manifest = build_manifest(
        markdown="# m\n", sarif={"version": "2.1.0", "runs": []}, js=payload,
        extra_files={"bounds.json": "f" * 64},
    )
    assert payload["schema"] == expected["report_schema"]
    assert finding["id"] == expected["finding_id"]
    assert finding["ruleId"] == expected["rule_id"]
    assert finding["outcome"] == expected["outcome"]
    assert len(payload["findings"]) == expected["finding_count"]
    assert manifest["version"] == expected["manifest_version"]
    assert sorted(manifest["sections"]) == sorted(expected["manifest_sections"])
    assert sorted(manifest["files"]) == sorted(expected["manifest_files"])


def test_report_manifest_fixture_matches_reference() -> None:
    fixture: Any = json.loads(
        (CORPUS / "fixtures" / "report-manifest-input-v1.json").read_text(encoding="utf-8")
    )
    expected = _load("report-v1.json")["expected"]["manifest_expected"]
    manifest = build_manifest(
        markdown=fixture["markdown"], sarif=fixture["sarif"], js=fixture["findings"],
    )
    assert manifest == expected


def test_exec_isolation_corpus_is_honest() -> None:
    data = _load("exec-isolation-v1.json")
    result = ExecResult(exit_code=0)
    assert result.isolation == data["default_isolation"]
    assert ExecResult(exit_code=0, isolation=data["container_tier"]).isolation == "container"
    assert ExecResult(exit_code=0, isolation=data["non_container_tier"]).isolation != "container"
    assert len(data["invariants"]) == 3
