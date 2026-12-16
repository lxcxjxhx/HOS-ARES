"""B620 · 发布一致性闸门：SemVer ↔ R00F00SP00 标识、说明、CHANGELOG 与 tag。"""

from __future__ import annotations

import sys
from pathlib import Path

import pytest

ROOT = Path(__file__).resolve().parents[2]
LINT_DIR = ROOT / "scripts" / "lint"
if str(LINT_DIR) not in sys.path:
    sys.path.insert(0, str(LINT_DIR))

import release_check as R  # type: ignore[import-not-found]  # noqa: E402


def _mini(root: Path, *, version: str = "0.5.0", cli: str | None = None,
          notes: bool = True, changelog: bool = True, isst: str | None = None) -> None:
    (root / "hos_ares_cli").mkdir(parents=True)
    (root / "hos_ares_core" / "mcp").mkdir(parents=True)
    (root / "packaging").mkdir()
    (root / "docs" / "delivery").mkdir(parents=True)
    (root / "pyproject.toml").write_text(f'[project]\nname = "hos-ares"\nversion = "{version}"\n', encoding="utf-8")
    cli_version = cli or version
    (root / "hos_ares_cli" / "__init__.py").write_text(
        f'__version__ = "{cli_version}"\n', encoding="utf-8")
    (root / "hos_ares_core" / "mcp" / "client.py").write_text(
        f'{{"clientInfo": {{"name": "hos-ares", "version": "{version}"}}}}\n', encoding="utf-8")
    iss_version = isst or version
    (root / "packaging" / "HOS-ARES.iss").write_text(
        f'#define MyAppVersion "{iss_version}"\n', encoding="utf-8")
    if notes:
        (root / "docs" / "delivery" / f"release-v{version}.md").write_text("# notes\n", encoding="utf-8")
    if changelog:
        (root / "CHANGELOG.md").write_text(
            f"## [Unreleased]\n\n## [{version}] - 2026-12-16\n", encoding="utf-8")


@pytest.mark.parametrize(
    ("version", "expected"),
    [("0.5.0", "R00F05SP00"), ("1.2.3", "R01F02SP03"), ("10.20.99", "R10F20SP99")],
)
def test_release_id_maps_three_semver_parts(version: str, expected: str) -> None:
    assert R.release_id(version) == expected


@pytest.mark.parametrize("version", "0.5 v0.5.0 0.5.100 -1.0.0 01.2.3 1.2.3.4".split())
def test_invalid_versions_are_rejected(version: str) -> None:
    with pytest.raises(ValueError):
        R.parse_version(version)


def test_repository_release_metadata_is_consistent() -> None:
    version = R.parse_version(R._version_from(ROOT))
    text = ".".join(str(x) for x in version)
    assert R.check(ROOT, tag=f"v{text}") == []


def test_mismatched_versions_and_missing_docs_are_reported(tmp_path: Path) -> None:
    _mini(tmp_path, cli="0.4.9", isst="0.4.9", notes=False, changelog=False)
    problems = R.check(tmp_path, tag="v0.5.1")
    joined = "\n".join(problems)
    assert "CLI" in joined and "安装器" in joined
    assert "release-v0.5.0.md" in joined
    assert "CHANGELOG.md" in joined
    assert "tag v0.5.1" in joined


def test_github_output_writes_release_metadata(tmp_path: Path, monkeypatch: pytest.MonkeyPatch) -> None:
    _mini(tmp_path)
    out = tmp_path / "github-output.txt"
    monkeypatch.setenv("GITHUB_OUTPUT", str(out))
    assert R.main(["--root", str(tmp_path), "--tag", "v0.5.0", "--github-output"]) == 0
    assert out.read_text(encoding="utf-8").splitlines() == [
        "version=0.5.0", "release_id=R00F05SP00", "notes_path=docs/delivery/release-v0.5.0.md",
    ]


def test_bad_release_metadata_returns_nonzero(tmp_path: Path) -> None:
    _mini(tmp_path)
    (tmp_path / "docs" / "delivery" / "release-v0.5.0.md").unlink()
    assert R.main(["--root", str(tmp_path)]) == 1


def test_build_workflow_wires_release_metadata_and_checksums() -> None:
    text = (ROOT / ".github" / "workflows" / "build-exe.yml").read_text(encoding="utf-8")
    for marker in (
        "release_check.py --tag",
        "body_path: ${{ steps.ver.outputs.notes_path }}",
        "SHA256SUMS.txt",
        "fail_on_unmatched_files: true",
    ):
        assert marker in text, f"发布工作流缺少：{marker}"
