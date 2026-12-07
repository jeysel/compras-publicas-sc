from typing import Literal

from fastapi import APIRouter, Query

from app.db import get_connection
from app.schemas.variacao_custo_modalidade import VariacaoCustoModalidade

router = APIRouter(tags=["variacao-custo-modalidade"])


@router.get(
    "/variacao-custo-modalidade",
    response_model=list[VariacaoCustoModalidade],
    description=(
        "Variação de custo por modalidade (spec 025) — agrega perc_variacao por nm_modalidade_norm "
        "direto no SQL sobre marts.mart_escalada_custo. Permite filtrar por sentido da variação "
        "('acrescimo': vl_variacao > 0, 'reducao': vl_variacao < 0, 'todos': vl_variacao <> 0). "
        "Exclui contratos com fl_aditivo_inconsistente ou fl_valor_suspeito, mesmo critério do gráfico "
        "escalada-custo."
    ),
)
async def get_variacao_custo_modalidade(
    ano_inicio: int | None = Query(None, description="Ano inicial do período (inclusive)"),
    ano_fim: int | None = Query(None, description="Ano final do período (inclusive)"),
    tipo_variacao: Literal["acrescimo", "reducao", "todos"] = Query(
        "todos",
        description=(
            "Sentido da variação de valor: 'acrescimo' (vl_variacao > 0), "
            "'reducao' (vl_variacao < 0) ou 'todos' (saldo líquido, vl_variacao <> 0)."
        ),
    ),
) -> list[dict]:
    variacao_clause = {
        "acrescimo": "vl_variacao > 0",
        "reducao": "vl_variacao < 0",
        "todos": "vl_variacao <> 0",
    }[tipo_variacao]
    conditions = [variacao_clause, "fl_aditivo_inconsistente IS NOT TRUE", "fl_valor_suspeito IS NOT TRUE"]
    params: dict = {}
    if ano_inicio is not None:
        conditions.append("ano_assinatura >= %(ano_inicio)s")
        params["ano_inicio"] = ano_inicio
    if ano_fim is not None:
        conditions.append("ano_assinatura <= %(ano_fim)s")
        params["ano_fim"] = ano_fim

    where = " AND ".join(conditions)
    sql = f"""
        SELECT
            nm_modalidade_norm AS nm_modalidade,
            count(*) AS qt_contratos_com_aditivo,
            coalesce(round(avg(perc_variacao), 2), 0) AS perc_variacao_media,
            coalesce(
                round((percentile_cont(0.5) WITHIN GROUP (ORDER BY perc_variacao))::numeric, 2),
                0
            ) AS perc_variacao_mediana,
            coalesce(
                round(sum(vl_variacao) * 100.0 / nullif(sum(vl_original), 0), 2),
                0
            ) AS perc_variacao_ponderada
        FROM marts.mart_escalada_custo
        WHERE {where}
        GROUP BY nm_modalidade_norm
        ORDER BY qt_contratos_com_aditivo DESC
    """

    async with get_connection() as conn:
        async with conn.cursor() as cur:
            await cur.execute(sql, params)
            return await cur.fetchall()
