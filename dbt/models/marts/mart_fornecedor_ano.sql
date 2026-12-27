{{ config(indexes=[
    {'columns': ['cod_fornecedor', 'ano'], 'unique': true},
    {'columns': ['ano', 'vl_original']}
]) }}

-- ─────────────────────────────────────────────────────────────────────────────
-- mart_fornecedor_ano.sql
-- Totais de cada fornecedor por ano, juntando matriz e filiais pela raiz do CNPJ
-- (spec 051). Pessoa física fica fora.
-- ─────────────────────────────────────────────────────────────────────────────

with contratos as (

    {{ contratos_das_somas('contratos.fl_conta_no_total and contratos.cod_fornecedor is not null') }}

)

select
    cod_fornecedor,
    ano_assinatura as ano,
    fl_incompleto,
    count(*) as qt_contratos,
    sum(vl_original) as vl_original,
    count(distinct cod_unidade_gestora) as qt_orgaos,
    min(dt_assinatura) as dt_primeira_assinatura
from contratos
group by cod_fornecedor, ano_assinatura, fl_incompleto
