"""B621 · 演示录制的媒体工具：优先 ffmpeg/ffprobe，缺少 ffprobe 时用 ffmpeg 解析时长。"""

from __future__ import annotations

import importlib
import re
import shutil
import subprocess
from pathlib import Path

_DURATION = re.compile(r"Duration:\s*(\d+):(\d+):(\d+(?:\.\d+)?)")


def find_ffmpeg() -> str | None:
    found = shutil.which("ffmpeg")
    if found:
        return found
    try:
        module = importlib.import_module("imageio_ffmpeg")
        get_exe = getattr(module, "get_ffmpeg_exe", None)
        if callable(get_exe):
            candidate = get_exe()
            if isinstance(candidate, str) and Path(candidate).is_file():
                return candidate
    except Exception:  # noqa: BLE001 - 可选依赖，缺失就按不可用处理
        return None
    return None


def duration_from_ffmpeg_stderr(text: str) -> float | None:
    match = _DURATION.search(text)
    if match is None:
        return None
    hours, minutes, seconds = match.groups()
    return int(hours) * 3600 + int(minutes) * 60 + float(seconds)


def probe_duration(path: str | Path) -> float:
    ffprobe = shutil.which("ffprobe")
    if ffprobe:
        proc = subprocess.run(
            [ffprobe, "-v", "error", "-show_entries", "format=duration",
             "-of", "default=nw=1:nk=1", str(path)],
            capture_output=True, text=True, check=True,
        )
        return float((proc.stdout or "").strip() or 0)
    ffmpeg = find_ffmpeg()
    if not ffmpeg:
        raise RuntimeError("缺 ffprobe 且找不到 ffmpeg")
    proc = subprocess.run(
        [ffmpeg, "-i", str(path)],
        capture_output=True, text=True, encoding="utf-8", errors="replace", check=False,
    )
    duration = duration_from_ffmpeg_stderr(proc.stderr or "")
    if duration is None:
        raise RuntimeError(f"读不出视频时长：{path}")
    return duration
