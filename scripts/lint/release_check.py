"""B620 · 发布一致性闸门：版本号、R00F00SP00 标识、说明文件与 tag 必须对齐。"""

from __future__ import annotations

import argparse
import os
import re
import tomllib
from pathlib import Path
from typing import Sequence

ROOT = Path(__file__).resolve().parents[2]
_VERSION_RE = re.compile(r"^(?P<major>0|[1-9]\d*)\.(?P<minor>0|[1-9]\d*)\.(?P<patch>0|[1-9]\d*)$")


def parse_version(text: str) -> tuple[int, int, int]:
    match = _VERSION_RE.fullmatch(text.strip())
    if match is None:
        raise ValueError(f"版本号不是 MAJOR.MINOR.PATCH：{text!r}")
    parts: tuple[int, int, int] = (
        int(match.group("major")), int(match.group("minor")), int(match.group("patch")),
    )
    if any(part > 99 for part in parts):
        raise ValueError("版本号的每一段必须在 0..99（R00F00SP00 格式只容纳两位）")
    return parts


def release_id(version: str) -> str:
    """SemVer → 内部发布标识：R<major:02>F<minor:02>SP<patch:02>。"""
    major, minor, patch = parse_version(version)
    return f"R{major:02d}F{minor:02d}SP{patch:02d}"


def _version_from(root: Path) -> str:
    data = tomllib.loads((root / "pyproject.toml").read_text(encoding="utf-8"))
    raw = data.get("project", {}).get("version")
    if not isinstance(raw, str) or not raw:
        raise ValueError("pyproject.toml 缺 [project].version")
    return raw


def _capture(path: Path, pattern: str, label: str, problems: list[str]) -> str | None:
    if not path.exists():
        problems.append(f"缺文件：{path.relative_to(path.parents[2])}")
        return None
    match = re.search(pattern, path.read_text(encoding="utf-8"))
    if match is None:
        problems.append(f"{label} 没找到版本字段：{path.name}")
        return None
    return match.group(1)


def check(root: Path = ROOT, *, tag: str | None = None) -> list[str]:
    problems: list[str] = []
    try:
        version = _version_from(root)
        parse_version(version)
    except (OSError, ValueError) as exc:
        return [str(exc)]

    expected = [
        (root / "hos_ares_cli" / "__init__.py", r'__version__\s*=\s*"([^"]+)"', "CLI"),
        (root / "hos_ares_core" / "mcp" / "client.py",
         r'"clientInfo"\s*:\s*\{"name":\s*"hos-ares",\s*"version":\s*"([^"]+)"\}', "MCP clientInfo"),
        (root / "packaging" / "HOS-ARES.iss", r'#define\s+MyAppVersion\s+"([^"]+)"', "安装器"),
    ]
    for path, pattern, label in expected:
        found = _capture(path, pattern, label, problems)
        if found is not None and found != version:
            problems.append(f"{label} 版本 {found} ≠ pyproject {version}")

    notes = root / "docs" / "delivery" / f"release-v{version}.md"
    if not notes.exists():
        problems.append(f"缺当前版本发布说明：{notes.relative_to(root).as_posix()}")

    changelog = root / "CHANGELOG.md"
    if not changelog.exists():
        problems.append("缺 CHANGELOG.md")
    elif f"## [{version}]" not in changelog.read_text(encoding="utf-8"):
        problems.append(f"CHANGELOG.md 缺 [{version}] 段落")

    if tag is not None and tag != f"v{version}":
        problems.append(f"tag {tag} ≠ v{version}")
    return problems


def _write_github_output(version: str, notes_path: str) -> None:
    target = os.environ.get("GITHUB_OUTPUT")
    if not target:
        return
    with open(target, "a", encoding="utf-8", newline="\n") as handle:
        handle.write(f"version={version}\n")
        handle.write(f"release_id={release_id(version)}\n")
        handle.write(f"notes_path={notes_path}\n")


def main(argv: Sequence[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description="检查版本、发布说明、CHANGELOG 与 tag 一致性")
    parser.add_argument("--root", default=str(ROOT))
    parser.add_argument("--tag", default=None, help="发布标签（例如 v0.5.0）；给定时必须与版本一致")
    parser.add_argument("--github-output", action="store_true", help="把 version/release_id/notes_path 写入 GITHUB_OUTPUT")
    args = parser.parse_args(argv)
    root = Path(args.root).resolve()
    problems = check(root, tag=args.tag)
    if problems:
        for problem in problems:
            print(f"release-check: FAIL · {problem}")
        return 1
    version = _version_from(root)
    notes_path = f"docs/delivery/release-v{version}.md"
    if args.github_output:
        _write_github_output(version, notes_path)
    print(f"release-check: OK v{version} = {release_id(version)}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
