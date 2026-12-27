{{ config(indexes=[{'columns': ['cod_fornecedor'], 'unique': true}, {'columns': ['vl_original']}]) }}

-- ─────────────────────────────────────────────────────────────────────────────
-- mart_fornecedor.sql
-- Um fornecedor por linha, pela raiz do CNPJ (spec 051). Quem não tem CNPJ usa o
-- código da fonte. O nome é o do contrato mais recente. Pessoa física fica fora.
-- ─────────────────────────────────────────────────────────────────────────────

with registros as (

    select
        cod_fornecedor,
        max(raiz_cnpj) as raiz_cnpj,
        count(*) as qt_registros,
        count(distinct id_contratado) as qt_estabelecimentos,
        max(dt_assinatura) as dt_ultima_assinatura
    from {{ ref('mart_contrato') }}
    where cod_fornecedor is not null
    group by cod_fornecedor

),

nomes as (

    select distinct on (cod_fornecedor)
        cod_fornecedor,
        nm_contratado as nm_fornecedor
    from {{ ref('mart_contrato') }}
    where cod_fornecedor is not null
    order by cod_fornecedor asc, dt_assinatura desc, nu_contrato desc

),

totais as (

    {{ contratos_das_somas('contratos.fl_conta_no_total and contratos.cod_fornecedor is not null') }}

),

somas as (

    select
        cod_fornecedor,
        count(*) as qt_contratos,
        sum(vl_original) as vl_original,
        count(distinct cod_unidade_gestora) as qt_orgaos,
        min(dt_assinatura) as dt_primeira_assinatura
    from totais
    group by cod_fornecedor

)

select
    registros.cod_fornecedor,
    registros.raiz_cnpj,
    nomes.nm_fornecedor,
    registros.qt_registros,
    registros.qt_estabelecimentos,
    coalesce(somas.qt_contratos, 0) as qt_contratos,
    coalesce(somas.vl_original, 0) as vl_original,
    coalesce(somas.qt_orgaos, 0) as qt_orgaos,
    somas.dt_primeira_assinatura,
    registros.dt_ultima_assinatura
from registros
inner join nomes on registros.cod_fornecedor = nomes.cod_fornecedor
left join somas on registros.cod_fornecedor = somas.cod_fornecedor
