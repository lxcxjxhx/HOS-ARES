"""B621 · 录制媒体工具：ffmpeg 的 Duration 解析在缺少 ffprobe 时可独立兜底。"""

from __future__ import annotations

from pathlib import Path
from typing import Any

from script_module import load_script_module  # noqa: E402

ROOT = Path(__file__).resolve().parents[2]


def _media() -> Any:
    return load_script_module("demo_media", ROOT / "scripts" / "demo_media.py")


def test_duration_parser_reads_ffmpeg_stderr() -> None:
    text = "  Duration: 00:01:07.77, start: 0.000000, bitrate: 121 kb/s"
    assert _media().duration_from_ffmpeg_stderr(text) == 67.77


def test_duration_parser_returns_none_without_duration() -> None:
    assert _media().duration_from_ffmpeg_stderr("Input #0, mov,mp4") is None
