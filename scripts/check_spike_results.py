"""G6 · 对照 contracts/corpus 检查 Go/Rust spike 输出；不执行候选代码本身。"""

from __future__ import annotations

import argparse
import json
from pathlib import Path
from typing import Any, Mapping

import jsonschema  # type: ignore[import-untyped]

ROOT = Path(__file__).resolve().parents[1]


def _load(path: Path) -> dict[str, Any]:
    raw: Any = json.loads(path.read_text(encoding="utf-8"))
    assert isinstance(raw, dict)
    return raw


def check(
    language: str, result: Mapping[str, Any], corpus: Mapping[str, Any],
    *, report_schema: Mapping[str, Any] | None = None,
    manifest_schema: Mapping[str, Any] | None = None,
    allow_partial: bool = False,
) -> list[str]:
    expected_steps = {str(step["name"]): str(step["expect"]) for step in corpus["steps"]}
    expected_exec = {
        "default": corpus["exec_isolation"]["default_isolation"],
        "container": corpus["exec_isolation"]["container_tier"],
        "non_container": corpus["exec_isolation"]["non_container_tier"],
    }
    problems: list[str] = []
    if result.get("language") != language:
        problems.append(f"language={result.get('language')} != {language}")
    if result.get("approval_steps") != expected_steps:
        problems.append("approval_steps != corpus")
    if result.get("approval_rows") != corpus["expected_rows"]:
        problems.append("approval_rows != corpus")
    if result.get("chain") != corpus["expected_chain"]:
        problems.append("chain != corpus")
    if result.get("tamper_detected") != corpus["tamper_detected"]:
        problems.append("tamper_detected != corpus")
    if result.get("exec_isolation") != expected_exec:
        problems.append("exec_isolation != corpus")
    if result.get("sqlite") != "pass":
        problems.append("sqlite != pass")
    report = result.get("report")
    if report == "not-run":
        if not allow_partial:
            problems.append("report=not-run (partial spike, not language decision ready)")
    elif not isinstance(report, dict):
        problems.append("report missing or not an object")
    else:
        if report_schema is not None:
            try:
                jsonschema.validate(instance=report, schema=dict(report_schema))
            except jsonschema.ValidationError as exc:
                problems.append(f"report schema: {exc.message[:160]}")
        expected = corpus["report_expected"]
        if report.get("schema") != expected["report_schema"]:
            problems.append("report.schema != corpus")
        findings = report.get("findings")
        if not isinstance(findings, list) or not findings:
            problems.append("report.findings empty")
        else:
            first = findings[0]
            if not isinstance(first, dict):
                problems.append("report.findings[0] not object")
            else:
                if first.get("id") != expected["finding_id"]:
                    problems.append("report finding id != corpus")
                if first.get("ruleId") != expected["rule_id"]:
                    problems.append("report ruleId != corpus")
                if first.get("outcome") != expected["outcome"]:
                    problems.append("report outcome != corpus")
        if len(findings or []) != expected["finding_count"]:
            problems.append("report finding_count != corpus")
    manifest = result.get("manifest")
    if not isinstance(manifest, dict):
        problems.append("manifest missing or not an object")
    else:
        if manifest_schema is not None:
            try:
                jsonschema.validate(instance=manifest, schema=dict(manifest_schema))
            except jsonschema.ValidationError as exc:
                problems.append(f"manifest schema: {exc.message[:160]}")
        if manifest != corpus["manifest_expected"]:
            problems.append("manifest != corpus")
    return problems


def _corpus(root: Path) -> tuple[dict[str, Any], dict[str, Any], dict[str, Any]]:
    base = root / "contracts" / "corpus"
    return (
        _load(base / "approval-flow-v1.json"),
        _load(base / "capsule-chain-v1.json"),
        _load(base / "exec-isolation-v1.json"),
    )


def main() -> int:
    parser = argparse.ArgumentParser(description="检查 G6 Go/Rust spike 结果")
    parser.add_argument("--go", required=True, help="Go spike result JSON")
    parser.add_argument("--rust", required=True, help="Rust spike result JSON")
    parser.add_argument("--root", default=str(ROOT))
    parser.add_argument("--allow-partial", action="store_true")
    args = parser.parse_args()
    root = Path(args.root)
    approval, capsule, exec_doc = _corpus(root)
    report_expected = _load(root / "contracts" / "corpus" / "report-v1.json")["expected"]
    report_schema = _load(root / "contracts" / "report-v1.schema.json")
    manifest_schema = _load(root / "contracts" / "report-manifest-v1.schema.json")
    merged = {
        **approval,
        **capsule,
        "exec_isolation": exec_doc,
        "report_expected": report_expected,
        "manifest_expected": report_expected["manifest_expected"],
    }
    failed = 0
    for language, path in (("go", Path(args.go)), ("rust", Path(args.rust))):
        problems = check(
            language, _load(path), merged, report_schema=report_schema,
            manifest_schema=manifest_schema, allow_partial=args.allow_partial,
        )
        for problem in problems:
            print(f"{language}: {problem}")
        if problems:
            failed += 1
        else:
            print(f"{language}: PASS")
    print("spike-check: PASS" if failed == 0 else f"spike-check: {failed} candidate(s) have problems")
    return 0 if failed == 0 else 1


if __name__ == "__main__":
    raise SystemExit(main())
