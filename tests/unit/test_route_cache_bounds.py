"""B615 · 路由缓存的容量边界与单飞异常传播。

`RouteSetCache` 服务多资产长跑，`SingleFlight` 服务同键并发。两者原先都没有上限：
缓存随资产/查询数增长，单飞结果表只增不减；并且单飞 owner 抛异常时，等待线程
醒后会读一个不存在的 key（KeyError），而不是拿到同一个异常。
"""

from __future__ import annotations

import threading
import time
from concurrent.futures import ThreadPoolExecutor
from typing import Callable

import pytest

from hos_ares_core.routes import RouteSet, RouteSetCache, SingleFlight


def _routeset(label: str) -> RouteSet:
    return RouteSet(
        resolver_version="test",
        asset_id=label,
        query_hash="q",
        created_at=0,
        expires_at=60,
        sources_used=(),
        sources_failed=(),
        unresolved=(),
        bindings=[],
    )


def _wait_for_waiter() -> None:
    """给已提交的等待线程一点时间进入 Future.result()。"""
    time.sleep(0.05)


def test_route_cache_evicts_lru_entry_and_its_short_marker() -> None:
    cache = RouteSetCache(max_entries=2)
    a, b, c = (_routeset(x) for x in "abc")

    cache.put("a", a)
    cache.put_short("b", b, now=10)
    assert cache.get("a") is a  # a 变成最近使用，b 成为最旧
    cache.put("c", c)

    assert cache.get("b") is None
    assert not cache.is_short("b")
    assert cache.get("a") is a
    assert cache.get("c") is c


def test_route_cache_keeps_expired_entries_within_capacity() -> None:
    """TTL 过期仍保留（审计可看旧解析），只有超出容量才淘汰。"""
    cache = RouteSetCache(max_entries=2)
    rs = _routeset("a")
    cache.put_short("a", rs, now=100)

    assert cache.short_alive("a", 159)
    assert not cache.short_alive("a", 160)
    assert cache.get("a") is rs


def test_route_cache_invalidate_removes_short_marker() -> None:
    cache = RouteSetCache(max_entries=2)
    cache.put_short("a", _routeset("a"), now=10)

    cache.invalidate("a")

    assert cache.get("a") is None
    assert not cache.is_short("a")


def test_route_cache_rejects_zero_capacity() -> None:
    with pytest.raises(ValueError, match="at least 1"):
        RouteSetCache(max_entries=0)


def test_single_flight_shares_result_and_releases_entry() -> None:
    sf = SingleFlight()
    started = threading.Event()
    release = threading.Event()

    def work() -> str:
        started.set()
        assert release.wait(2), "owner did not get released"
        return "first"

    with ThreadPoolExecutor(max_workers=2) as pool:
        first = pool.submit(sf.do, "same", work)
        assert started.wait(2)
        second = pool.submit(sf.do, "same", lambda: "second")
        _wait_for_waiter()
        release.set()

        assert first.result(2) == "first"
        assert second.result(2) == "first"

    assert sf.executed == 1
    assert sf._flights == {}


def test_single_flight_propagates_owner_exception_to_waiters() -> None:
    sf = SingleFlight()
    started = threading.Event()
    release = threading.Event()

    class Boom(RuntimeError):
        pass

    def boom() -> str:
        started.set()
        assert release.wait(2), "owner did not get released"
        raise Boom("shared failure")

    with ThreadPoolExecutor(max_workers=2) as pool:
        first = pool.submit(sf.do, "same", boom)
        assert started.wait(2)
        second = pool.submit(sf.do, "same", lambda: "second")
        _wait_for_waiter()
        release.set()

        for future in (first, second):
            with pytest.raises(Boom, match="shared failure"):
                future.result(2)

    assert sf.executed == 1
    assert sf._flights == {}


def test_single_flight_does_not_retain_finished_results() -> None:
    sf = SingleFlight()

    def constant(n: int) -> Callable[[], int]:
        def run() -> int:
            return n

        return run

    for n in range(50):
        assert sf.do(f"key-{n}", constant(n)) == n

    # 结束后同键的下一批请求必须重新执行，不能拿旧结果当缓存。
    assert sf.do("key-0", constant(1)) == 1
    assert sf.do("key-0", constant(2)) == 2
    assert sf.executed == 52
    assert sf._flights == {}
