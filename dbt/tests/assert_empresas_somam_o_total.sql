-- A soma das empresas mais a das pessoas físicas, que não têm página, é o total do ano.

with contratos as (

    {{ contratos_das_somas() }}

),

totais as (

    select
        ano_assinatura as ano,
        count(*) as qt,
        sum(vl_conta) as vl
    from contratos
    group by ano_assinatura

),

partes as (

    select
        ano,
        sum(qt) as qt,
        sum(vl) as vl
    from (
        select
            ano,
            qt_contratos as qt,
            vl_original as vl
        from {{ ref('mart_fornecedor_ano') }}
        union all
        select
            ano_assinatura,
            1,
            vl_conta
        from contratos
        where cod_fornecedor is null
    ) as linhas
    group by ano

)

select
    totais.ano,
    totais.vl as vl_total,
    partes.vl as vl_partes
from totais
left join partes on totais.ano = partes.ano
where (totais.qt, totais.vl) is distinct from (partes.qt, partes.vl)
