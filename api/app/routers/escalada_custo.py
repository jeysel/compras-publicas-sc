from collections.abc import AsyncIterator
from typing import Literal
from uuid import uuid4

from fastapi import APIRouter, Query
from fastapi.responses import StreamingResponse
from pydantic import TypeAdapter

from app.db import get_connection
from app.schemas.escalada_custo import EscaladaCusto, EscaladaCustoResumo

router = APIRouter(tags=["escalada-custo"])

_adapter = TypeAdapter(list[EscaladaCusto])

_BATCH_SIZE = 2_000


async def _stream_rows(sql: str, params: dict) -> AsyncIterator[bytes]:
    # Cursor nomeado (server-side): o Postgres mantém o result set e entrega em
    # lotes via fetchmany, em vez do driver puxar as 76 mil linhas de uma vez
    # (fetchall) para dentro do processo Python. Cada lote é validado e
    # serializado isoladamente — nunca existe, ao mesmo tempo, a lista completa
    # de instâncias Pydantic nem a string JSON completa em memória. Causa do
    # OOM em produção em 2026-08-21: TypeAdapter+Response (fetchall + validate
    # + dump_json de uma vez) resolveu contratos-temporal/diversidade-vencedores
    # (10810/51812 linhas) mas piorou o pico de memória em escalada_custo
    # (76041-95508 linhas) — confirmado sob container com limite de 512Mi
    # (mesmo teto do pod em produção): código antigo sobrevive, TypeAdapter
    # não-streaming morre com OOMKilled já na primeira requisição.
    yield b"["
    first = True
    async with get_connection() as conn:
        async with conn.cursor(name=f"escalada_custo_{uuid4().hex}") as cur:
            await cur.execute(sql, params)
            while True:
                batch = await cur.fetchmany(_BATCH_SIZE)
                if not batch:
                    break
                # dump_json de uma lista produz "[...]" — removemos os colchetes
                # para colar os lotes com vírgula e formar um único array JSON.
                chunk = _adapter.dump_json(_adapter.validate_python(batch))
                inner = chunk[1:-1]
                if not inner:
                    continue
                if not first:
                    yield b","
                yield inner
                first = False
    yield b"]"


@router.get(
    "/escalada-custo",
    response_model=list[EscaladaCusto],
    description="Escalada de custo por contrato (mart_escalada_custo, spec 007/013/014).",
)
async def get_escalada_custo(
    cod_unidade_gestora: str | None = Query(None, description="Código da unidade gestora"),
    nm_modalidade: str | None = Query(None, description="Modalidade de licitação"),
    ano_inicio: int | None = Query(None, description="Ano inicial de assinatura do contrato (inclusive)"),
    ano_fim: int | None = Query(None, description="Ano final de assinatura do contrato (inclusive)"),
    limit: int = Query(
        500,
        ge=1,
        le=5_000,
        description=(
            "Quantidade máxima de contratos retornados por página (teto de 5.000 para "
            "proteger memória/banda; o painel consome /escalada-custo/resumo)."
        ),
    ),
    offset: int = Query(0, ge=0, description="Deslocamento para paginação"),
) -> StreamingResponse:
    conditions = []
    params: dict = {"limit": limit, "offset": offset}
    if cod_unidade_gestora is not None:
        conditions.append("cod_unidade_gestora = %(cod_unidade_gestora)s")
        params["cod_unidade_gestora"] = cod_unidade_gestora
    if nm_modalidade is not None:
        conditions.append("(nm_modalidade_norm = %(nm_modalidade)s OR nm_modalidade = %(nm_modalidade)s)")
        params["nm_modalidade"] = nm_modalidade
    if ano_inicio is not None:
        conditions.append("ano_assinatura >= %(ano_inicio)s")
        params["ano_inicio"] = ano_inicio
    if ano_fim is not None:
        conditions.append("ano_assinatura <= %(ano_fim)s")
        params["ano_fim"] = ano_fim

    where = f"WHERE {' AND '.join(conditions)}" if conditions else ""
    sql = f"""
        SELECT * FROM marts.mart_escalada_custo
        {where}
        ORDER BY cod_unidade_gestora, nu_contrato
        LIMIT %(limit)s OFFSET %(offset)s
    """

    return StreamingResponse(_stream_rows(sql, params), media_type="application/json")


@router.get(
    "/escalada-custo/resumo",
    response_model=EscaladaCustoResumo,
    description=(
        "Agregação anual server-side de escalada de custo sobre marts.mart_escalada_custo "
        "(evita trafegar ~80 mil contratos ao navegador apenas para plotar a série anual). "
        "Exclui fl_aditivo_inconsistente e fl_valor_suspeito das métricas e retorna as contagens "
        "exatas de exclusão para transparência na legenda."
    ),
)
async def get_escalada_custo_resumo(
    cod_unidade_gestora: str | None = Query(None, description="Código da unidade gestora"),
    nm_modalidade: str | None = Query(None, description="Modalidade de licitação (normalizada ou bruta)"),
    ano_inicio: int | None = Query(None, description="Ano inicial de assinatura do contrato (inclusive)"),
    ano_fim: int | None = Query(None, description="Ano final de assinatura do contrato (inclusive)"),
    tipo_variacao: Literal["acrescimo", "reducao", "todos"] = Query(
        "todos",
        description=(
            "Sentido da variação de valor: 'acrescimo' (vl_variacao > 0), "
            "'reducao' (vl_variacao < 0) ou 'todos' (saldo líquido, vl_variacao <> 0)."
        ),
    ),
) -> dict:
    conditions = []
    params: dict = {}
    if cod_unidade_gestora is not None:
        conditions.append("cod_unidade_gestora = %(cod_unidade_gestora)s")
        params["cod_unidade_gestora"] = cod_unidade_gestora
    if nm_modalidade is not None:
        conditions.append("(nm_modalidade_norm = %(nm_modalidade)s OR nm_modalidade = %(nm_modalidade)s)")
        params["nm_modalidade"] = nm_modalidade
    if ano_inicio is not None:
        conditions.append("ano_assinatura >= %(ano_inicio)s")
        params["ano_inicio"] = ano_inicio
    if ano_fim is not None:
        conditions.append("ano_assinatura <= %(ano_fim)s")
        params["ano_fim"] = ano_fim

    where = f"WHERE {' AND '.join(conditions)}" if conditions else ""
    sql_totais = f"""
        SELECT
            count(*) AS total_contratos,
            count(*) FILTER (WHERE fl_aditivo_inconsistente IS TRUE) AS excluidos_aditivo,
            count(*) FILTER (WHERE fl_valor_suspeito IS TRUE) AS excluidos_valor,
            count(*) FILTER (
                WHERE fl_aditivo_inconsistente IS TRUE OR fl_valor_suspeito IS TRUE
            ) AS total_excluidos
        FROM marts.mart_escalada_custo
        {where}
    """

    valid_conditions = [
        *conditions,
        "ano_assinatura IS NOT NULL",
        "fl_aditivo_inconsistente IS NOT TRUE",
        "fl_valor_suspeito IS NOT TRUE",
    ]
    if tipo_variacao == "acrescimo":
        valid_conditions.append("vl_variacao > 0")
        perc_filter = "vl_variacao > 0"
    elif tipo_variacao == "reducao":
        valid_conditions.append("vl_variacao < 0")
        perc_filter = "vl_variacao < 0"
    else:
        perc_filter = "vl_variacao <> 0"

    where_valid = f"WHERE {' AND '.join(valid_conditions)}"
    sql_series = f"""
        SELECT
            ano_assinatura::int AS ano_assinatura,
            count(*) AS qt_contratos,
            coalesce(sum(vl_variacao), 0) AS vl_variacao_total,
            coalesce(
                round(avg(perc_variacao) FILTER (WHERE {perc_filter}), 2),
                0
            ) AS perc_variacao_media,
            coalesce(
                round(
                    (
                        percentile_cont(0.5) WITHIN GROUP (ORDER BY perc_variacao)
                        FILTER (WHERE {perc_filter})
                    )::numeric,
                    2
                ),
                0
            ) AS perc_variacao_mediana,
            coalesce(
                round(
                    sum(vl_variacao) FILTER (WHERE {perc_filter}) * 100.0
                    / nullif(sum(vl_original) FILTER (WHERE {perc_filter}), 0),
                    2
                ),
                0
            ) AS perc_variacao_ponderada
        FROM marts.mart_escalada_custo
        {where_valid}
        GROUP BY ano_assinatura
        ORDER BY ano_assinatura
    """

    async with get_connection() as conn:
        async with conn.cursor() as cur:
            await cur.execute(sql_totais, params)
            totais = dict(await cur.fetchone())
            await cur.execute(sql_series, params)
            series = await cur.fetchall()

    totais["series"] = series
    return totais

