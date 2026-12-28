{{ config(indexes=[
    {'columns': ['cod_unidade_gestora'], 'unique': true},
    {'columns': ['slug_orgao'], 'unique': true}
]) }}

-- ─────────────────────────────────────────────────────────────────────────────
-- mart_orgao.sql
-- Um órgão por linha, com nome único e endereço fixo (spec 051). Está ativo quem
-- assinou algum contrato nos 24 meses anteriores ao corte.
-- O mesmo órgão pode ter mudado de código: em lista e filtro, o nome repetido leva
-- os anos em que o código foi usado e, se ainda houver empate, o próprio código.
-- ─────────────────────────────────────────────────────────────────────────────

with registros as (

    select
        cod_unidade_gestora,
        count(*) as qt_registros,
        min(dt_assinatura) as dt_primeiro_contrato,
        max(dt_assinatura) as dt_ultimo_contrato,
        concat_ws(' a ', min(ano_assinatura), nullif(max(ano_assinatura), min(ano_assinatura))) as periodo
    from {{ ref('mart_contrato') }}
    group by cod_unidade_gestora

),

totais as (

    select
        cod_unidade_gestora,
        sum(qt_contratos) as qt_contratos,
        sum(vl_original) as vl_original
    from {{ ref('mart_orgao_ano') }}
    group by cod_unidade_gestora

)

select
    orgaos.cod_unidade_gestora,
    orgaos.nm_orgao,
    orgaos.nm_orgao || case
        when count(*) over (partition by orgaos.nm_orgao) = 1 then ''
        when count(*) over (partition by orgaos.nm_orgao, registros.periodo) = 1
            then ' (' || registros.periodo || ')'
        else ' (' || registros.periodo || ', código ' || orgaos.cod_unidade_gestora || ')'
    end as nm_orgao_lista,
    orgaos.sigla_orgao,
    orgaos.slug_orgao,
    registros.dt_ultimo_contrato > (corte.dt_corte - interval '24 months')::date as fl_ativo,
    registros.dt_primeiro_contrato,
    registros.dt_ultimo_contrato,
    registros.qt_registros,
    coalesce(totais.qt_contratos, 0)::bigint as qt_contratos,
    coalesce(totais.vl_original, 0) as vl_original
from {{ ref('int_orgaos') }} as orgaos
inner join registros
    on orgaos.cod_unidade_gestora = registros.cod_unidade_gestora
left join totais
    on orgaos.cod_unidade_gestora = totais.cod_unidade_gestora
cross join {{ ref('mart_corte') }} as corte
