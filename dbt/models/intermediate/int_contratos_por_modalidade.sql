-- ─────────────────────────────────────────────────────────────────────────────
-- int_contratos_por_modalidade.sql
-- Agregação de contratos por modalidade de licitação
-- Pregão Eletrônico das Leis 10.520/2002 e 14.133/2021 são concatenados
-- pois representam a mesma modalidade em legislações diferentes
-- ─────────────────────────────────────────────────────────────────────────────

with contratos as (

    select * from {{ ref('stg_contratos') }}

),

normalizado as (

    select
        *,
        {{ normalizar_modalidade('nm_modalidade') }} as nm_modalidade_norm

    from contratos

),

agregado as (

    select
        nm_modalidade_norm                              as nm_modalidade,

        count(*)                                        as qt_contratos,
        count(distinct cod_unidade_gestora)             as qt_orgaos_distintos,
        count(distinct id_contratado)                   as qt_fornecedores_distintos,

        -- Agrega valores monetários excluindo fl_valor_suspeito=true (spec 021)
        -- via FILTER para proteger totais/rankings contra outliers sem perder
        -- a contagem bruta de contratos por modalidade (qt_contratos).
        coalesce(sum(vl_original) filter (where coalesce(fl_valor_suspeito, false) = false), 0)  as vl_total_original,
        coalesce(sum(vl_atual) filter (where coalesce(fl_valor_suspeito, false) = false), 0)     as vl_total_atual,
        coalesce(sum(vl_aditado) filter (where coalesce(fl_valor_suspeito, false) = false), 0)   as vl_total_aditado,
        coalesce(sum(vl_variacao) filter (where coalesce(fl_valor_suspeito, false) = false), 0)  as vl_total_variacao,

        coalesce(avg(vl_original) filter (where coalesce(fl_valor_suspeito, false) = false), 0)  as vl_medio_contrato,
        coalesce(max(vl_atual) filter (where coalesce(fl_valor_suspeito, false) = false), 0)     as vl_maior_contrato,
        coalesce(min(vl_atual) filter (where coalesce(fl_valor_suspeito, false) = false), 0)     as vl_menor_contrato,

        coalesce(
            count(case when vl_aditado > 0 then 1 end) * 100.0
                / nullif(count(*), 0),
            0
        )                                               as perc_contratos_com_aditivo

    from normalizado
    group by 1

),

com_ranking as (

    select
        *,
        rank() over (order by qt_contratos desc)        as rank_por_quantidade,
        rank() over (order by vl_total_atual desc)      as rank_por_valor

    from agregado

)

select * from com_ranking