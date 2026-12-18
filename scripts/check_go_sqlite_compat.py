"""Verify Python/Go SQLite approvals compatibility using only stdlib.

The Go binary must be built beforehand; this script intentionally does not
import the Python product package so it can run in the lightweight Go CI job.
"""

from __future__ import annotations

import argparse
import json
import sqlite3
import subprocess
import tempfile
from contextlib import closing
from pathlib import Path
from typing import Any

DDL = """
CREATE TABLE IF NOT EXISTS approvals (
  id           TEXT PRIMARY KEY,
  task_id      TEXT NOT NULL,
  action_class TEXT NOT NULL,
  impact_json  TEXT NOT NULL,
  state        TEXT NOT NULL DEFAULT 'PENDING',
  requested_at INTEGER NOT NULL,
  decided_at   INTEGER,
  decided_by   TEXT,
  reason       TEXT
);
CREATE INDEX IF NOT EXISTS ix_approvals_task ON approvals(task_id, state);
"""

REQUIRED_COLUMNS = {
    "id", "task_id", "action_class", "impact_json", "state",
    "requested_at", "decided_at", "decided_by", "reason",
}


def run_go(binary: Path, *args: str) -> subprocess.CompletedProcess[str]:
    return subprocess.run(
        [str(binary), *args],
        capture_output=True, text=True, encoding="utf-8", errors="replace",
        check=False,
    )


def parse_json(proc: subprocess.CompletedProcess[str]) -> dict[str, Any]:
    payload: Any = json.loads(proc.stdout)
    assert isinstance(payload, dict), payload
    return payload


def python_db(path: Path) -> None:
    with closing(sqlite3.connect(path)) as conn:
        conn.executescript(DDL)
        conn.execute(
            "INSERT INTO approvals (id, task_id, action_class, impact_json, state, requested_at, decided_at, decided_by, reason) VALUES (?,?,?,?,?,?,?,?,?)",
            ("py-id-1", "T-CROSS", "scope_expand", '{"target": "ASSET-A"}', "PENDING", 100, None, None, ""),
        )
        conn.commit()


def read_row(path: Path, task_id: str) -> dict[str, Any]:
    with closing(sqlite3.connect(path)) as conn:
        conn.row_factory = sqlite3.Row
        row = conn.execute(
            "SELECT id, task_id, action_class, impact_json, state, requested_at, decided_at, decided_by, reason FROM approvals WHERE task_id=?",
            (task_id,),
        ).fetchone()
        assert row is not None, task_id
        return dict(row)


def check_python_then_go(binary: Path, root: Path) -> None:
    db = root / "python-created.db"
    python_db(db)
    listed = run_go(binary, "approval", "list", "--db", str(db), "--task-id", "T-CROSS", "--json")
    assert listed.returncode == 0, listed.stderr
    records = parse_json(listed)["records"]
    assert len(records) == 1 and records[0]["state"] == "PENDING", records
    assert records[0]["id"] == "py-id-1"

    decided = run_go(
        binary, "approval", "decide", "--db", str(db), "--task-id", "T-CROSS",
        "--action-class", "scope_expand", "--by", "reviewer",
        "--lease-owner", "agent", "--approved=true", "--now", "103", "--json",
    )
    assert decided.returncode == 0, decided.stderr
    row = read_row(db, "T-CROSS")
    assert row["state"] == "APPROVED" and row["decided_by"] == "reviewer", row
    assert json.loads(row["impact_json"]) == {"target": "ASSET-A"}


def check_go_then_python(binary: Path, root: Path) -> None:
    db = root / "go-created.db"
    requested = run_go(
        binary, "approval", "request", "--db", str(db), "--task-id", "T-GO",
        "--action-class", "scope_expand", "--allow", "scope_expand",
        "--impact", '{"target":"ASSET-A"}', "--now", "100", "--json",
    )
    assert requested.returncode == 1, requested.stdout
    assert parse_json(requested)["error"] == "ApprovalRequired"
    row = read_row(db, "T-GO")
    assert row["state"] == "PENDING" and row["id"], row
    with closing(sqlite3.connect(db)) as conn:
        columns = {str(item[1]) for item in conn.execute("PRAGMA table_info(approvals)")}
        assert REQUIRED_COLUMNS <= columns, columns
        conn.execute(
            "UPDATE approvals SET state='APPROVED', decided_at=104, decided_by='python', reason='' WHERE task_id='T-GO'",
        )
        conn.commit()
    listed = run_go(binary, "approval", "list", "--db", str(db), "--task-id", "T-GO", "--json")
    assert listed.returncode == 0, listed.stderr
    updated = parse_json(listed)["records"][0]
    assert updated["state"] == "APPROVED" and updated["decided_by"] == "python", updated


def main() -> int:
    parser = argparse.ArgumentParser(description="检查 Python/Go SQLite 审批库双向兼容")
    parser.add_argument("--go-bin", required=True)
    args = parser.parse_args()
    binary = Path(args.go_bin).resolve()
    assert binary.is_file(), binary
    with tempfile.TemporaryDirectory(prefix="hos-ares-cross-") as temp:
        root = Path(temp)
        check_python_then_go(binary, root)
        check_go_then_python(binary, root)
    print("cross-sqlite-compat: PASS")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
