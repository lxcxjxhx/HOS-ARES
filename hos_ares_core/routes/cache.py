"""RouteSet 缓存与 single-flight（27 §3.7）。

- 内容寻址：``routeset_sha256`` 即缓存身份。
- TTL：过期**不删**，只标 stale（审计要能看旧解析）。
- 容量：默认最多 1024 条，超出按 LRU 淘汰；进程内缓存不能随资产数无限增长。
- 失败缓存：``ROUTE_UNRESOLVED`` 结果只缓存 60s，防止对目标连打。
- single-flight：同键并发只有一个真跑；结果与异常都共享给当前等待者。
"""

from __future__ import annotations

import threading
from collections import OrderedDict
from concurrent.futures import Future
from typing import Callable, TypeVar, cast

from .types import RouteSet

T = TypeVar("T")
SHORT_TTL_S = 60
DEFAULT_MAX_ENTRIES = 1024


def cache_key(asset_id: str, query_hash: str, profile_hash: str, resolver_version: str) -> str:
    return f"{asset_id}|{query_hash}|{profile_hash}|{resolver_version}"


class RouteSetCache:
    """进程内有界 LRU 缓存：{key -> RouteSet}，另按 key 记录短缓存 TTL。"""

    def __init__(self, max_entries: int = DEFAULT_MAX_ENTRIES) -> None:
        if max_entries < 1:
            raise ValueError("max_entries must be at least 1")
        self._max_entries = max_entries
        self._by_key: OrderedDict[str, RouteSet] = OrderedDict()
        self._short: dict[str, int] = {}  # key -> 失败缓存的 expiries_at
        self._lock = threading.Lock()

    def get(self, key: str) -> RouteSet | None:
        with self._lock:
            rs = self._by_key.get(key)
            if rs is not None:
                self._by_key.move_to_end(key)
            return rs

    def put(self, key: str, rs: RouteSet) -> None:
        with self._lock:
            self._short.pop(key, None)
            self._store(key, rs)

    def put_short(self, key: str, rs: RouteSet, now: int) -> None:
        with self._lock:
            self._short[key] = now + SHORT_TTL_S
            self._store(key, rs)

    def _store(self, key: str, rs: RouteSet) -> None:
        self._by_key[key] = rs
        self._by_key.move_to_end(key)
        while len(self._by_key) > self._max_entries:
            evicted, _ = self._by_key.popitem(last=False)
            self._short.pop(evicted, None)

    def is_short(self, key: str) -> bool:
        with self._lock:
            return key in self._short

    def short_alive(self, key: str, now: int) -> bool:
        with self._lock:
            exp = self._short.get(key)
            return exp is not None and now < exp

    def invalidate(self, key: str) -> None:
        with self._lock:
            self._by_key.pop(key, None)
            self._short.pop(key, None)


class SingleFlight:
    """同键并发去重：只有一个线程真跑，其余等待并共享结果或异常。"""

    def __init__(self) -> None:
        self._lock = threading.Lock()
        self._flights: dict[str, Future[object]] = {}
        self.executed = 0  # 供测试观测“真的跑了几次”

    def do(self, key: str, fn: Callable[[], T]) -> T:
        with self._lock:
            flight = self._flights.get(key)
            owner = flight is None
            if owner:
                flight = Future()
                self._flights[key] = flight
        assert flight is not None
        if not owner:
            return cast(T, flight.result())

        try:
            with self._lock:
                self.executed += 1
            result = fn()
        except BaseException as exc:
            flight.set_exception(exc)
            raise
        else:
            flight.set_result(result)
            return result
        finally:
            with self._lock:
                if self._flights.get(key) is flight:
                    self._flights.pop(key, None)

    def reset(self) -> None:
        with self._lock:
            self._flights.clear()
            self.executed = 0
