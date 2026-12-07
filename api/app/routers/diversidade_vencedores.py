from fastapi import APIRouter, Query, Response
from pydantic import TypeAdapter

from app.db import get_connection
from app.schemas.diversidade_vencedores import DiversidadeVencedores, DiversidadeVencedoresResumo

router = APIRouter(tags=["diversidade-vencedores"])

_adapter = TypeAdapter(list[DiversidadeVencedores])


@router.get(
    "/diversidade-vencedores",
    response_model=list[DiversidadeVencedores],
    description=(
        "Diversidade de vencedores por processo licitatório (mart_diversidade_vencedores, spec 007). "
        "ano_inicio/ano_fim filtram por ano_abertura (ano de dt_primeiro_contrato, spec 029) — o grão "
        "continua sendo o processo, não período; processos multi-ano ficam atribuídos ao ano de abertura."
    ),
)
async def get_diversidade_vencedores(
    cod_unidade_gestora: str | None = Query(None, description="Código da unidade gestora"),
    ano_inicio: int | None = Query(None, description="Ano inicial de ano_abertura (inclusive)"),
    ano_fim: int | None = Query(None, description="Ano final de ano_abertura (inclusive)"),
    limit: int = Query(
        500,
        ge=1,
        le=5_000,
        description=(
            "Quantidade máxima de processos retornados por página (teto de 5.000 para "
            "proteger memória/banda; o painel consome /diversidade-vencedores/resumo)."
        ),
    ),
    offset: int = Query(0, ge=0, description="Deslocamento para paginação"),
) -> Response:
    conditions = []
    params: dict = {"limit": limit, "offset": offset}
    if cod_unidade_gestora is not None:
        conditions.append("cod_unidade_gestora = %(cod_unidade_gestora)s")
        params["cod_unidade_gestora"] = cod_unidade_gestora
    if ano_inicio is not None:
        conditions.append("ano_abertura >= %(ano_inicio)s")
        params["ano_inicio"] = ano_inicio
    if ano_fim is not None:
        conditions.append("ano_abertura <= %(ano_fim)s")
        params["ano_fim"] = ano_fim

    where = f"WHERE {' AND '.join(conditions)}" if conditions else ""
    sql = (
        f"SELECT * FROM marts.mart_diversidade_vencedores {where} "
        "ORDER BY cod_unidade_gestora, nu_processo LIMIT %(limit)s OFFSET %(offset)s"
    )

    async with get_connection() as conn, conn.cursor() as cur:
        await cur.execute(sql, params)
        rows = await cur.fetchall()

    # Retorna Response já serializado (bypassa a revalidação/jsonable_encoder
    # do response_model, que duplicava toda a lista em memória — causa do
    # OOM em produção em 2026-08-21 mesmo com dataset pequeno).
    return Response(content=_adapter.dump_json(_adapter.validate_python(rows)), media_type="application/json")


@router.get(
    "/diversidade-vencedores/resumo",
    response_model=list[DiversidadeVencedoresResumo],
    description=(
        "Agregação anual server-side de diversidade de vencedores por processo licitatório "
        "(evita trafegar ~44 mil processos ao navegador). Alimenta o gráfico de barras "
        "empilhadas 100% por ano de abertura."
    ),
)
async def get_diversidade_vencedores_resumo(
    cod_unidade_gestora: str | None = Query(None, description="Código da unidade gestora"),
    ano_inicio: int | None = Query(None, description="Ano inicial de ano_abertura (inclusive)"),
    ano_fim: int | None = Query(None, description="Ano final de ano_abertura (inclusive)"),
) -> list[dict]:
    conditions = ["ano_abertura IS NOT NULL"]
    params: dict = {}
    if cod_unidade_gestora is not None:
        conditions.append("cod_unidade_gestora = %(cod_unidade_gestora)s")
        params["cod_unidade_gestora"] = cod_unidade_gestora
    if ano_inicio is not None:
        conditions.append("ano_abertura >= %(ano_inicio)s")
        params["ano_inicio"] = ano_inicio
    if ano_fim is not None:
        conditions.append("ano_abertura <= %(ano_fim)s")
        params["ano_fim"] = ano_fim

    where = f"WHERE {' AND '.join(conditions)}"
    sql = f"""
        SELECT
            ano_abertura::int AS ano_abertura,
            count(*) FILTER (WHERE ds_diversidade = 'Fornecedor único') AS qt_fornecedor_unico,
            count(*) FILTER (WHERE ds_diversidade = 'Múltiplos fornecedores') AS qt_multiplos_fornecedores,
            count(*) AS qt_total,
            round(
                100.0 * count(*) FILTER (WHERE ds_diversidade = 'Múltiplos fornecedores')
                / nullif(count(*), 0),
                2
            ) AS perc_multiplos
        FROM marts.mart_diversidade_vencedores
        {where}
        GROUP BY ano_abertura
        ORDER BY ano_abertura
    """

    async with get_connection() as conn:
        async with conn.cursor() as cur:
            await cur.execute(sql, params)
            return await cur.fetchall()

