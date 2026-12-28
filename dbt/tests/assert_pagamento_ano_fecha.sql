-- O pago por ano de cada órgão e de cada empresa soma o pago total dos mesmos contratos
-- que entram na soma da página (spec 058). Falha com quem diverge.

with contratos as (

    {{ contratos_das_somas() }}

),

pagos as (

    select
        contratos.cod_unidade_gestora,
        contratos.cod_fornecedor,
        pagamentos.vl_pago
    from contratos
    inner join {{ ref('mart_contrato_pagamento') }} as pagamentos
        on contratos.cod_unidade_gestora = pagamentos.cod_unidade_gestora
        and contratos.nu_contrato = pagamentos.nu_contrato

),

esperado as (

    select
        'orgao' as pagina,
        cod_unidade_gestora as chave,
        sum(vl_pago) as vl_pago
    from pagos
    group by cod_unidade_gestora
    union all
    select
        'empresa',
        cod_fornecedor,
        sum(vl_pago)
    from pagos
    where cod_fornecedor is not null
    group by cod_fornecedor

),

publicado as (

    select
        'orgao' as pagina,
        cod_unidade_gestora as chave,
        sum(vl_pago) as vl_pago
    from {{ ref('mart_orgao_pagamento_ano') }}
    group by cod_unidade_gestora
    union all
    select
        'empresa',
        cod_fornecedor,
        sum(vl_pago)
    from {{ ref('mart_fornecedor_pagamento_ano') }}
    group by cod_fornecedor

)

select
    coalesce(esperado.pagina, publicado.pagina) as pagina,
    coalesce(esperado.chave, publicado.chave) as chave,
    esperado.vl_pago as vl_esperado,
    publicado.vl_pago as vl_publicado
from esperado
full join publicado
    on esperado.pagina = publicado.pagina
    and esperado.chave = publicado.chave
where esperado.vl_pago is distinct from publicado.vl_pago
