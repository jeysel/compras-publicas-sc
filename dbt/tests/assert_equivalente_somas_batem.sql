-- O total, o equivalente a 12 meses e a contagem de prazo não confirmado são os mesmos
-- por três caminhos: por ano, por órgão e por empresa, mais as pessoas físicas, que não
-- têm página (spec 058). Falha com o ano que diverge.

with contratos as (

    {{ contratos_das_somas() }}

),

direto as (

    select
        ano_assinatura as ano,
        coalesce(sum(vl_conta) filter (where fl_bens_servicos), 0) as vl_assinado,
        coalesce(sum(vl_equivalente), 0) as vl_equivalente,
        count(*) filter (where fl_bens_servicos and not fl_prazo_confirmado) as qt_prazo
    from contratos
    group by ano_assinatura

),

caminhos as (

    select
        'ano' as caminho,
        ano,
        vl_assinado,
        vl_equivalente,
        qt_prazo_nao_confirmado as qt_prazo
    from {{ ref('mart_ano_equivalente') }}

    union all

    select
        'orgao',
        ano,
        sum(vl_bens_servicos),
        sum(vl_equivalente),
        sum(qt_prazo_nao_confirmado)
    from {{ ref('mart_orgao_ano') }}
    group by ano

    union all

    select
        'empresa',
        ano,
        sum(vl_assinado),
        sum(vl_equivalente),
        sum(qt_prazo)
    from (
        select
            ano,
            vl_bens_servicos as vl_assinado,
            vl_equivalente,
            qt_prazo_nao_confirmado as qt_prazo
        from {{ ref('mart_fornecedor_ano') }}
        union all
        select
            ano_assinatura,
            case when fl_bens_servicos then vl_conta else 0 end,
            coalesce(vl_equivalente, 0),
            case when fl_bens_servicos and not fl_prazo_confirmado then 1 else 0 end
        from contratos
        where cod_fornecedor is null
    ) as empresas
    group by ano

)

select
    caminhos.caminho,
    direto.ano,
    direto.vl_assinado,
    caminhos.vl_assinado as vl_assinado_caminho,
    direto.vl_equivalente,
    caminhos.vl_equivalente as vl_equivalente_caminho
from direto
inner join caminhos on direto.ano = caminhos.ano
where
    (direto.vl_assinado, direto.vl_equivalente, direto.qt_prazo)
    is distinct from (caminhos.vl_assinado, caminhos.vl_equivalente, caminhos.qt_prazo)
