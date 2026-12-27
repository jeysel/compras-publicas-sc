-- A mesma soma por caminhos diferentes (spec 051): direto de mart_contrato, por
-- ano, por órgão e na página inicial. Falha com o ano e as somas que divergem.

with corte as (

    select * from {{ ref('mart_corte') }}

),

contratos as (

    select
        contratos.ano_assinatura as ano,
        count(*) as qt,
        sum(contratos.vl_original) as vl
    from {{ ref('mart_contrato') }} as contratos
    cross join corte
    where
        contratos.fl_conta_no_total
        and contratos.dt_assinatura <= corte.dt_corte
    group by contratos.ano_assinatura

),

anos as (

    select
        ano,
        sum(qt_contratos) as qt,
        sum(vl_original) as vl
    from {{ ref('mart_ano') }}
    where tipo_instrumento <> 'ata'
    group by ano

),

orgaos as (

    select
        ano,
        sum(qt_contratos) as qt,
        sum(vl_original) as vl
    from {{ ref('mart_orgao_ano') }}
    group by ano

),

faixas as (

    select
        corte.ano_corte as ano,
        sum(home.qt_contratos) as qt,
        sum(home.vl_original) as vl
    from {{ ref('mart_home') }} as home
    cross join corte
    where home.bloco = 'faixa'
    group by corte.ano_corte

)

select
    coalesce(contratos.ano, anos.ano, orgaos.ano) as ano,
    contratos.vl as vl_contratos,
    anos.vl as vl_anos,
    orgaos.vl as vl_orgaos,
    faixas.vl as vl_faixas
from contratos
full join anos on contratos.ano = anos.ano
full join orgaos on contratos.ano = orgaos.ano
left join faixas on contratos.ano = faixas.ano
where
    (contratos.qt, contratos.vl) is distinct from (anos.qt, anos.vl)
    or (contratos.qt, contratos.vl) is distinct from (orgaos.qt, orgaos.vl)
    or (faixas.ano is not null and (contratos.qt, contratos.vl) is distinct from (faixas.qt, faixas.vl))
