import logging

import psycopg
from fastapi import APIRouter

from app.cache import TTLCache
from app.config import settings
from app.db import get_connection
from app.schemas.kpis_resumo import KpisResumo

logger = logging.getLogger(__name__)

router = APIRouter(tags=["kpis-resumo"])
_cache = TTLCache(ttl_seconds=settings.cache_ttl_seconds)

_METADATA_QUERIES = (
    (
        "marts.mart_pipeline_metadata",
        "SELECT dt_ultima_atualizacao AS ultima_atualizacao FROM marts.mart_pipeline_metadata",
    ),
    (
        "control.pipeline_metadata",
        "SELECT max(atualizado_em)::date AS ultima_atualizacao FROM control.pipeline_metadata",
    ),
)


@router.get(
    "/kpis-resumo",
    response_model=KpisResumo,
    description=(
        "KPIs resumo da home (spec 026 + hardening de outliers) — agregado em 1 linha sobre "
        "marts.mart_escalada_custo, incluindo valor_total_atual (excluindo fl_valor_suspeito) "
        "e ultima_atualizacao (data do último insert via marts.mart_pipeline_metadata / "
        "control.pipeline_metadata, com fallback para MAX(dt_assinatura))."
    ),
)
async def get_kpis_resumo() -> dict:
    hit, cached = _cache.get("kpis_resumo")
    if hit:
        return cached

    sql = """
        SELECT
            count(*) AS total_contratos,
            count(DISTINCT id_contratado) AS fornecedores_distintos,
            count(DISTINCT cod_unidade_gestora) AS orgaos_distintos,
            count(*) FILTER (WHERE vl_variacao <> 0) AS contratos_com_aditivo,
            coalesce(sum(vl_atual) FILTER (WHERE fl_valor_suspeito IS NOT TRUE), 0) AS valor_total_atual,
            max(dt_assinatura) FILTER (WHERE dt_assinatura <= CURRENT_DATE) AS ultima_atualizacao
        FROM marts.mart_escalada_custo
    """

    async with get_connection() as conn, conn.cursor() as cur:
        await cur.execute(sql)
        result = dict(await cur.fetchone())
        for origem, meta_sql in _METADATA_QUERIES:
            try:
                await cur.execute(meta_sql)
                meta = await cur.fetchone()
                if meta and meta.get("ultima_atualizacao") is not None:
                    result["ultima_atualizacao"] = meta["ultima_atualizacao"]
                    break
            except psycopg.Error as exc:
                # Tabela pode não existir em testes/CI ou a role da API
                # pode não ter GRANT no schema control (spec 022).
                logger.warning("Não foi possível ler %s para ultima_atualizacao: %s", origem, exc)
                await conn.rollback()

    _cache.set("kpis_resumo", result)
    return result
