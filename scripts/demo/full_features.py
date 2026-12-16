"""B621 · 全功能模块真实验收脚本（录屏与 CI 可复用）。

不打印预写结论：每一项都调用真实模块并断言，失败会返回非零。
覆盖审批权限/落库、证据哈希链、报告交付物、容器隔离与路由缓存边界。
"""

from __future__ import annotations

import json
import sys
from pathlib import Path
from typing import Callable

ROOT = Path(__file__).resolve().parents[2]
if str(ROOT) not in sys.path:
    sys.path.insert(0, str(ROOT))

OUT = ROOT / "out" / "demo" / "terminal"
RUN_DIR = OUT / "run"
DB_PATH = OUT / "full.db"


def _approval() -> list[str]:
    from hos_ares_core.blackboard import EventLog
    from hos_ares_core.guard.approval import (
        ApprovalGate,
        ApprovalRequired,
        ApprovalState,
    )
    from hos_ares_core.guard.errors import NoApprovalGate
    from hos_ares_core.store import Store

    denied = False
    try:
        ApprovalGate.from_spec([]).require("scope_expand", now=0)
    except NoApprovalGate:
        denied = True
    assert denied, "默认全拒没有生效"

    if DB_PATH.exists():
        DB_PATH.unlink()
    store = Store(str(DB_PATH)).init()
    gate = ApprovalGate.from_spec(
        [{"action_class": "scope_expand"}],
        store=store, events=EventLog(store), task_id="FULL-FEATURES",
    )
    impact: dict[str, object] = {"target": "lab", "action": "scope_expand"}
    try:
        gate.require("scope_expand", now=100, impact=impact)
    except ApprovalRequired:
        pass
    else:
        raise AssertionError("未审批动作直接放行")

    self_denied = False
    try:
        gate.decide("scope_expand", approved=True, by="agent", lease_owner="agent", now=101)
    except PermissionError:
        self_denied = True
    assert self_denied, "自批没有被拒绝"
    rows = store.conn.execute("SELECT state, impact_json FROM approvals ORDER BY rowid").fetchall()
    assert str(rows[0]["state"]) == ApprovalState.REJECTED.value
    assert json.loads(str(rows[0]["impact_json"])) == impact

    try:
        gate.require("scope_expand", now=102, impact=impact)
    except ApprovalRequired:
        pass
    gate.decide("scope_expand", approved=True, by="reviewer", lease_owner="agent", now=103)
    assert gate.approved("", "scope_expand")
    rows = store.conn.execute("SELECT state, impact_json FROM approvals ORDER BY rowid").fetchall()
    assert str(rows[-1]["state"]) == ApprovalState.APPROVED.value
    assert json.loads(str(rows[-1]["impact_json"])) == impact
    return [
        "PASS permissions  default-deny -> NoApprovalGate",
        "PASS approval     self-approval -> PermissionError + DB REJECTED",
        "PASS approval     reviewer -> DB APPROVED + impact persisted",
    ]


def _evidence() -> list[str]:
    from hos_ares_core.evidence import load_capsule, order_chain, verify_chain, verify_self_sha

    capsule_dir = RUN_DIR / "capsules"
    paths = sorted(capsule_dir.glob("*.json"))
    assert paths, f"没有真实 run capsule：{capsule_dir}"
    capsules = [load_capsule(path) for path in paths]
    chain = order_chain(capsules)
    report = verify_chain(chain)
    assert report.ok, f"哈希链校验失败：{report.breaks}"
    assert report.length == len(capsules)

    tampered = chain[0].model_copy(update={"confidence": chain[0].confidence + 0.01})
    assert not verify_self_sha(tampered), "篡改后 self_sha256 仍然通过"
    return [
        f"PASS evidence     chain ok links={report.length} head={report.head_sha256[:12]}",
        "PASS evidence     tamper -> self_sha256 mismatch",
    ]


def _deliverables() -> list[str]:
    names = ("report.md", "findings.json", "report.sarif", "report.manifest.json")
    missing = [name for name in names if not (RUN_DIR / name).is_file()]
    assert not missing, f"交付物缺失：{missing}"
    return ["PASS deliverables report.md/findings.json/report.sarif/manifest"]


def _isolation() -> list[str]:
    from hos_ares_core.sandbox.runner import select_executor

    executor = select_executor()
    assert executor is not None, "没有可用沙箱执行体"
    assert getattr(executor, "isolation", "") == "container", (
        f"当前执行体不是容器档：{getattr(executor, 'isolation', '')!r}"
    )
    result = executor.run(
        ["python", "-c", "print('container-isolated-ok')"],
        image="python:3.13-slim", timeout_s=120,
    )
    assert result.outcome == "ok" and result.exit_code == 0, result.reason
    assert result.isolation == "container", result.isolation
    assert "container-isolated-ok" in result.stdout
    return [
        f"PASS isolation    executor={executor.name} tier={result.isolation} "
        f"exit={result.exit_code} stdout=container-isolated-ok",
    ]


def _cache() -> list[str]:
    from hos_ares_core.routes import SingleFlight

    sf = SingleFlight()
    calls = 0

    def work() -> int:
        nonlocal calls
        calls += 1
        return 42

    assert sf.do("full-feature", work) == 42
    assert calls == 1 and sf.executed == 1 and not sf._flights
    return ["PASS route-cache  single-flight result=42 slot=released"]


CHECKS: tuple[tuple[str, Callable[[], list[str]]], ...] = (
    ("permissions/approval", _approval),
    ("evidence", _evidence),
    ("deliverables", _deliverables),
    ("isolation", _isolation),
    ("route-cache", _cache),
)


def main() -> int:
    passed = 0
    failed = 0
    print("全功能模块实际测试（真实模块 + 断言）")
    for name, check in CHECKS:
        try:
            lines = check()
        except Exception as exc:  # noqa: BLE001 - 报告失败原因并继续收集其它模块
            failed += 1
            print(f"FAIL {name:<20} {type(exc).__name__}: {exc}")
            continue
        passed += len(lines)
        for line in lines:
            print(line)
    print(f"全功能模块实际测试：{passed} PASS / {failed} FAIL")
    return 0 if failed == 0 else 1


if __name__ == "__main__":
    raise SystemExit(main())
