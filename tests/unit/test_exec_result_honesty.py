"""B618 · `ExecResult.isolation` 的默认值不能替容器档执行体撒谎。

`parallel.run_parallel_containers` 直接把 `ExecResult.isolation` 复制到
`ContainerRun.isolation`。默认值写死 ``container`` 时，`DockerRunner` 的
`FileNotFoundError` / 宿主超时返回路径会漏填字段，报告就变成「容器隔离成功/失败」，
即使容器根本没有确认启动。默认改为空串，失败路径显式标空；正常返回仍标执行体档位。
"""

from __future__ import annotations

import subprocess

import pytest

from hos_ares_core.sandbox.runner import DockerRunner, ExecResult


def test_default_isolation_is_unknown() -> None:
    assert ExecResult(0).isolation == ""


def test_missing_binary_does_not_claim_container(monkeypatch: pytest.MonkeyPatch) -> None:
    runner = DockerRunner(binary="docker", assume_alive=True)

    def missing(*_a: object, **_kw: object) -> object:
        raise FileNotFoundError("docker disappeared")

    monkeypatch.setattr(subprocess, "run", missing)
    result = runner.run(["echo", "x"], image="img")

    assert result.outcome == "blocked"
    assert result.isolation == ""


def test_host_timeout_does_not_claim_container(monkeypatch: pytest.MonkeyPatch) -> None:
    runner = DockerRunner(binary="docker", assume_alive=True)

    def slow(*_a: object, **_kw: object) -> object:
        raise subprocess.TimeoutExpired(cmd="docker", timeout=1)

    monkeypatch.setattr(subprocess, "run", slow)
    result = runner.run(["echo", "x"], image="img", timeout_s=1)

    assert result.outcome == "error"
    assert result.isolation == ""


def test_normal_container_exit_keeps_executor_label(monkeypatch: pytest.MonkeyPatch) -> None:
    runner = DockerRunner(binary="docker", assume_alive=True)

    def ok(*_a: object, **_kw: object) -> subprocess.CompletedProcess[str]:
        return subprocess.CompletedProcess(args=["docker"], returncode=0, stdout="ok", stderr="")

    monkeypatch.setattr(subprocess, "run", ok)
    result = runner.run(["echo", "x"], image="img")

    assert result.outcome == "ok"
    assert result.isolation == "container"
