-- O que foi carregado é igual ao que foi ligado mais o que ficou sem ligação, por
-- etapa, ano e sistema, em linhas e em valor (spec 055). E o que foi ligado a
-- contrato do site chega inteiro às tabelas por contrato.

with carregado as (

    select
        etapa,
        extract(year from mes)::integer as ano,
        sistema_origem,
        sum(qt_linhas) as qt,
        sum(vl_documentos) as vl
    from {{ ref('stg_documentos_contrato') }}
    group by etapa, extract(year from mes), sistema_origem

),

cobertura as (

    select
        etapa,
        ano,
        sistema_origem,
        sum(qt_linhas) as qt,
        sum(vl_documentos) as vl
    from {{ ref('mart_documentos_cobertura') }}
    group by etapa, ano, sistema_origem

),

no_site as (

    select
        ano,
        coalesce(sum(vl_documentos) filter (where etapa = 'empenho'), 0) as vl_empenhado,
        coalesce(sum(vl_documentos) filter (where etapa = 'pagamento'), 0) as vl_pago
    from {{ ref('mart_documentos_cobertura') }}
    where fl_no_site
    group by ano

),

por_contrato as (

    select
        ano,
        coalesce(sum(vl_empenhado_ano), 0) as vl_empenhado,
        coalesce(sum(vl_pago), 0) as vl_pago
    from {{ ref('mart_contrato_execucao_ano') }}
    group by ano

),

meses as (

    select
        etapa,
        extract(year from mes)::integer as ano,
        sum(qt_com_contrato) as qt
    from {{ ref('stg_documentos_mes') }}
    group by etapa, extract(year from mes)

),

linhas as (

    select
        etapa,
        ano,
        sum(qt) as qt
    from cobertura
    group by etapa, ano

)

select
    'carregado x cobertura' as conferencia,
    coalesce(carregado.ano, cobertura.ano) as ano
from carregado
full join cobertura
    on carregado.etapa = cobertura.etapa
    and carregado.ano = cobertura.ano
    and carregado.sistema_origem = cobertura.sistema_origem
where (carregado.qt, carregado.vl) is distinct from (cobertura.qt, cobertura.vl)
union all
select
    'cobertura x contratos' as conferencia,
    coalesce(no_site.ano, por_contrato.ano) as ano
from no_site
full join por_contrato on no_site.ano = por_contrato.ano
where
    (no_site.vl_empenhado, no_site.vl_pago)
    is distinct from (por_contrato.vl_empenhado, por_contrato.vl_pago)
union all
select
    'arquivos x cobertura' as conferencia,
    coalesce(meses.ano, linhas.ano) as ano
from meses
full join linhas
    on meses.etapa = linhas.etapa
    and meses.ano = linhas.ano
where coalesce(meses.qt, 0) <> coalesce(linhas.qt, 0)
