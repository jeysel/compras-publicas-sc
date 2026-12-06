import time

from app.cache import TTLCache


def test_ttl_cache_hit_and_miss():
    cache = TTLCache(ttl_seconds=60.0)
    assert cache.get("k") == (False, None)

    cache.set("k", {"valor": 42})
    assert cache.get("k") == (True, {"valor": 42})


def test_ttl_cache_expires(monkeypatch):
    now = [100.0]
    monkeypatch.setattr(time, "monotonic", lambda: now[0])

    cache = TTLCache(ttl_seconds=10.0)
    cache.set("k", "ok")
    assert cache.get("k") == (True, "ok")

    now[0] = 111.0
    assert cache.get("k") == (False, None)


def test_ttl_cache_disabled_when_zero():
    cache = TTLCache(ttl_seconds=0)
    cache.set("k", "ok")
    assert cache.get("k") == (False, None)


def test_ttl_cache_evicts_oldest_on_maxsize():
    cache = TTLCache(ttl_seconds=60.0, maxsize=2)
    cache.set("a", 1)
    cache.set("b", 2)
    cache.set("c", 3)

    assert cache.get("a") == (False, None)
    assert cache.get("b") == (True, 2)
    assert cache.get("c") == (True, 3)
