{{ config(indexes=[{'columns': ['cod_unidade_gestora', 'nu_contrato', 'ano'], 'unique': true}]) }}

-- ─────────────────────────────────────────────────────────────────────────────
-- mart_contrato_alteracao_ano.sql
-- Alterações da ficha oficial somadas por ano (spec 059), só dos contratos de
-- mart_contrato_assinatura. A soma dos anos é vl_alteracoes de lá, no centavo.
-- datas_prazo: datas das alterações de prazo do ano, sem repetir, separadas por ";".
-- ─────────────────────────────────────────────────────────────────────────────

with linhas as (

    select
        contas.cod_unidade_gestora,
        contas.nu_contrato,
        split_part(alteracao.linha, ';', 1) as dt_alteracao,
        string_to_array(split_part(alteracao.linha, ';', 3), ', ') as itens,
        split_part(alteracao.linha, ';', 4)::numeric as vl_alteracao
    from {{ ref('mart_contrato_assinatura') }} as contas
    cross join lateral unnest(string_to_array(contas.alteracoes, '|')) as alteracao (linha)

)

select
    cod_unidade_gestora,
    nu_contrato,
    left(dt_alteracao, 4)::integer as ano,
    coalesce(
        string_agg(distinct dt_alteracao, ';' order by dt_alteracao) filter (where 'Prazo' = any(itens)), ''
    ) as datas_prazo,
    sum(vl_alteracao) as vl_alteracoes
from linhas
group by cod_unidade_gestora, nu_contrato, left(dt_alteracao, 4)
