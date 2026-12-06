-- ─────────────────────────────────────────────────────────────────────────────
-- int_contratos_evolucao_por_modalidade.sql
-- Evolução de contratos por ano/mês de assinatura, recortada por modalidade
-- (spec 007 — recorte que faltava em int_contratos_evolucao_anual).
-- Aplica a mesma macro normalizar_modalidade usada em dim_modalidades e
-- mart_escalada_custo para garantir compatibilidade com o filtro /modalidades.
-- ─────────────────────────────────────────────────────────────────────────────

with contratos as (

    select
        *,
        {{ normalizar_modalidade('nm_modalidade') }} as nm_modalidade_norm
    from {{ ref('stg_contratos') }}

),

mensal as (

    select
        ano_assinatura,
        mes_assinatura,
        nm_modalidade_norm                              as nm_modalidade,

        count(*)                                        as qt_contratos,
        count(distinct cod_unidade_gestora)             as qt_orgaos_distintos,

        coalesce(sum(vl_original), 0)                   as vl_total_original,
        coalesce(sum(vl_atual), 0)                      as vl_total_atual,
        coalesce(sum(vl_variacao), 0)                   as vl_total_variacao

    from contratos
    where ano_assinatura is not null
      -- exclui linhas com fl_valor_suspeito=true (spec 021) — mesmo motivo
      -- de int_contratos_evolucao_anual.sql, filtro precisa vir antes do SUM.
      and coalesce(fl_valor_suspeito, false) = false
    group by ano_assinatura, mes_assinatura, nm_modalidade_norm

)

select * from mensal
order by nm_modalidade, ano_assinatura, mes_assinatura
