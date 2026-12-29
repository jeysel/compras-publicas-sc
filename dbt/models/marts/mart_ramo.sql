{{ config(indexes=[
    {'columns': ['slug_ramo'], 'unique': true}
]) }}

-- ─────────────────────────────────────────────────────────────────────────────
-- mart_ramo.sql
-- Um ramo por linha, com totais desde 2016 e datas extremas (spec 063).
-- ─────────────────────────────────────────────────────────────────────────────

with registros as (

    select
        ramo,
        slug_ramo,
        count(*) as qt_registros,
        min(dt_assinatura) as dt_primeiro_contrato,
        max(dt_assinatura) as dt_ultimo_contrato
    from {{ ref('mart_contrato') }}
    group by ramo, slug_ramo

),

totais as (

    select
        slug_ramo,
        sum(qt_contratos) as qt_contratos,
        sum(vl_original) as vl_original
    from {{ ref('mart_ramo_ano') }}
    group by slug_ramo

)

select
    registros.ramo,
    registros.slug_ramo,
    registros.dt_primeiro_contrato,
    registros.dt_ultimo_contrato,
    registros.qt_registros,
    coalesce(totais.qt_contratos, 0)::bigint as qt_contratos,
    coalesce(totais.vl_original, 0) as vl_original
from registros
left join totais
    on registros.slug_ramo = totais.slug_ramo
