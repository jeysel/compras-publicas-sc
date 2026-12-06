from fastapi import APIRouter

from app.cache import TTLCache
from app.config import settings
from app.db import get_connection
from app.schemas.kpis_resumo import KpisResumo

router = APIRouter(tags=["kpis-resumo"])
_cache = TTLCache(ttl_seconds=settings.cache_ttl_seconds)


@router.get(
    "/kpis-resumo",
    response_model=KpisResumo,
    description=(
        "KPIs resumo da home (spec 026 + hardening de outliers) — agregado em 1 linha sobre "
        "marts.mart_escalada_custo, incluindo valor_total_atual (excluindo fl_valor_suspeito) "
        "e ultima_atualizacao (control.pipeline_metadata com fallback para MAX(dt_assinatura))."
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

    async with get_connection() as conn:
        async with conn.cursor() as cur:
            await cur.execute(sql)
            result = dict(await cur.fetchone())
            try:
                await cur.execute(
                    "SELECT max(atualizado_em)::date AS ultima_atualizacao "
                    "FROM control.pipeline_metadata"
                )
                meta = await cur.fetchone()
                if meta and meta.get("ultima_atualizacao") is not None:
                    result["ultima_atualizacao"] = meta["ultima_atualizacao"]
            except Exception:
                # Tabela de controle pode não existir em ambientes de teste/CI
                # (ou o usuário da API pode ser somente leitura em marts).
                await conn.rollback()

    _cache.set("kpis_resumo", result)
    return result
