-- ─────────────────────────────────────────────────────────────────────────────
-- mart_corte.sql
-- Até que dia os dados vão (spec 051). Uma linha. A data de cada sistema é a da
-- última carga que trouxe registro dele (control.pipeline_metadata); sem esse
-- registro, a da assinatura mais recente. O corte é a menor das duas, e as somas
-- do ano corrente param nele para comparar com o mesmo período do ano anterior.
-- ─────────────────────────────────────────────────────────────────────────────

{% set metadados = adapter.get_relation(
    database=target.database, schema='control', identifier='pipeline_metadata'
) if execute else none %}

with assinaturas as (

    select
        max(dt_assinatura) filter (where sistema_origem = 'SIGEF') as dt_sigef,
        max(dt_assinatura) filter (where sistema_origem = 'SICOP') as dt_sicop
    from {{ ref('stg_contratos') }}

),

cargas as (

    {% if metadados is not none %}
    select
        max(valor) filter (where chave = 'carga_sigef')::date as dt_sigef,
        max(valor) filter (where chave = 'carga_sicop')::date as dt_sicop
    from {{ metadados }}
    {% else %}
    select
        null::date as dt_sigef,
        null::date as dt_sicop
    {% endif %}

),

datas as (

    select
        coalesce(cargas.dt_sigef, assinaturas.dt_sigef) as dt_carga_sigef,
        coalesce(cargas.dt_sicop, assinaturas.dt_sicop) as dt_carga_sicop
    from cargas
    cross join assinaturas

)

select
    dt_carga_sigef,
    dt_carga_sicop,
    least(dt_carga_sigef, dt_carga_sicop) as dt_corte,
    extract(year from least(dt_carga_sigef, dt_carga_sicop))::integer as ano_corte,
    (least(dt_carga_sigef, dt_carga_sicop) - interval '1 year')::date as dt_corte_ano_anterior
from datas
