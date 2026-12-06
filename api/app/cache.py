"""Cache TTL simples em memória para endpoints de metadados e KPIs estáveis.

Os dados analíticos só mudam quando o pipeline dbt é executado, então manter um
cache curto (padrão 300s) evita consultas repetidas ao PostgreSQL em cada
carregamento de página, sem depender de infraestrutura externa (Redis).
"""

from __future__ import annotations

import time
from typing import Any


class TTLCache:
    def __init__(self, ttl_seconds: float = 300.0, maxsize: int = 128) -> None:
        self.ttl_seconds = ttl_seconds
        self.maxsize = maxsize
        self._store: dict[Any, tuple[float, Any]] = {}

    def get(self, key: Any) -> tuple[bool, Any]:
        if self.ttl_seconds <= 0:
            return False, None
        entry = self._store.get(key)
        if entry is None:
            return False, None
        expires_at, value = entry
        if time.monotonic() >= expires_at:
            self._store.pop(key, None)
            return False, None
        return True, value

    def set(self, key: Any, value: Any) -> None:
        if self.ttl_seconds <= 0:
            return
        if len(self._store) >= self.maxsize and key not in self._store:
            # Evict oldest entry (insertion order in Python 3.7+)
            oldest_key = next(iter(self._store))
            self._store.pop(oldest_key, None)
        self._store[key] = (time.monotonic() + self.ttl_seconds, value)

    def clear(self) -> None:
        self._store.clear()
