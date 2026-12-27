-- ─────────────────────────────────────────────────────────────────────────────
-- int_contratos_por_ramo.sql
-- Classificação de contratos por ramo de atividade
-- baseada em palavras-chave do campo ds_objeto (objeto do contrato), por falta
-- de dados cadastrais dos fornecedores. Regra centralizada na macro
-- classificar_ramo_atividade (fonte única com fct_contratos_ramo).
-- ─────────────────────────────────────────────────────────────────────────────

with contratos as (

    select * from {{ ref('stg_contratos') }}

),

classificado as (

    select
        *,
        {{ classificar_ramo_atividade('ds_objeto_original') }} as ramo_atividade

    from contratos

),

agregado as (

    select
        ramo_atividade,

        count(*)                                        as qt_contratos,
        count(distinct id_contratado)                   as qt_fornecedores,
        count(distinct cod_unidade_gestora)             as qt_orgaos,

        -- Exclui fl_valor_suspeito=true das agregações monetárias (spec 021)
        coalesce(sum(vl_original) filter (where coalesce(fl_valor_suspeito, false) = false), 0)  as vl_total_original,
        coalesce(sum(vl_atual) filter (where coalesce(fl_valor_suspeito, false) = false), 0)     as vl_total_atual,
        coalesce(sum(vl_aditado) filter (where coalesce(fl_valor_suspeito, false) = false), 0)   as vl_total_aditado,

        coalesce(avg(vl_original) filter (where coalesce(fl_valor_suspeito, false) = false), 0)  as vl_medio_contrato,
        coalesce(max(vl_atual) filter (where coalesce(fl_valor_suspeito, false) = false), 0)     as vl_maior_contrato

    from classificado
    group by 1

),

com_ranking as (

    select
        *,
        rank() over (order by qt_contratos desc)        as rank_por_quantidade,
        rank() over (order by vl_total_atual desc)      as rank_por_valor,
        round(
            qt_contratos * 100.0 / nullif(sum(qt_contratos) over (), 0),
            2
        )                                               as perc_sobre_total_qt,
        round(
            vl_total_atual * 100.0 / nullif(sum(vl_total_atual) over (), 0),
            2
        )                                               as perc_sobre_total_valor

    from agregado

)

select * from com_ranking
