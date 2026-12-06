from fastapi import APIRouter

from app.cache import TTLCache
from app.config import settings
from app.db import get_connection
from app.schemas.ramos import RamoAtividade

router = APIRouter(tags=["ramos"])
_cache = TTLCache(ttl_seconds=settings.cache_ttl_seconds)


@router.get(
    "/ramos",
    response_model=list[RamoAtividade],
    description=(
        "Lista de ramos de atividade (marts.dim_ramos) ordenada por valor total contratado "
        "(com 'Outros' ao final) — usada para popular dinamicamente o filtro de segmento em /segmentos."
    ),
)
async def get_ramos() -> list[dict]:
    hit, cached = _cache.get("ramos")
    if hit:
        return cached

    sql = """
        SELECT
            ramo_atividade,
            qt_contratos,
            vl_total_atual,
            perc_sobre_total_qt,
            perc_sobre_total_valor
        FROM marts.dim_ramos
        ORDER BY (ramo_atividade = 'Outros'), vl_total_atual DESC, ramo_atividade
    """

    async with get_connection() as conn:
        async with conn.cursor() as cur:
            await cur.execute(sql)
            rows = await cur.fetchall()
    _cache.set("ramos", rows)
    return rows
