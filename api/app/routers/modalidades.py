from fastapi import APIRouter

from app.cache import TTLCache
from app.config import settings
from app.db import get_connection
from app.schemas.modalidades import Modalidade

router = APIRouter(tags=["modalidades"])
_cache = TTLCache(ttl_seconds=settings.cache_ttl_seconds)


@router.get(
    "/modalidades",
    response_model=list[Modalidade],
    description=(
        "Lista de modalidades de licitação (dim_modalidades, spec 007) — usada para popular filtro de "
        "modalidade no frontend, incluindo a categoria 'Não informado'."
    ),
)
async def get_modalidades() -> list[dict]:
    hit, cached = _cache.get("modalidades")
    if hit:
        return cached

    sql = "SELECT * FROM marts.dim_modalidades ORDER BY nm_modalidade"

    async with get_connection() as conn:
        async with conn.cursor() as cur:
            await cur.execute(sql)
            rows = await cur.fetchall()
    _cache.set("modalidades", rows)
    return rows
