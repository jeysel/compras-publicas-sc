{{ config(indexes=[{'columns': ['cod_unidade_gestora', 'nu_contrato', 'ano'], 'unique': true}]) }}

-- ─────────────────────────────────────────────────────────────────────────────
-- mart_contrato_execucao_ano.sql
-- Empenhado e pago de cada contrato em cada ano (spec 055).
--
-- O empenhado vale só para o ano: o que não foi usado pode ser cancelado e
-- empenhado de novo no ano seguinte. Nunca some os anos do empenhado. O pago
-- pode ser somado, e o total já está em mart_contrato_pagamento.
-- O pago fica separado: pela unidade do contrato, que é o que a ficha oficial
-- soma, e por outra unidade gestora.
-- Obra lançada nos dois sistemas reúne os documentos dos dois números no
-- registro que conta na soma, o do SICOP.
-- ─────────────────────────────────────────────────────────────────────────────

with documentos as (

    select
        coalesce(repetidos.cod_unidade_gestora_sicop, ligacao.cod_ug_contrato) as cod_unidade_gestora,
        coalesce(repetidos.nu_contrato_sicop, ligacao.nu_contrato) as nu_contrato,
        ligacao.ano,
        ligacao.mes,
        ligacao.etapa,
        ligacao.fl_outra_unidade,
        ligacao.vl_documentos
    from {{ ref('int_documentos_ligacao') }} as ligacao
    left join {{ ref('int_contratos_repetidos') }} as repetidos
        on ligacao.cod_ug_contrato = repetidos.cod_unidade_gestora
        and ligacao.nu_contrato = repetidos.nu_contrato
    where ligacao.fl_ligado

)

select
    documentos.cod_unidade_gestora,
    documentos.nu_contrato,
    documentos.ano,
    sum(documentos.vl_documentos) filter (where documentos.etapa = 'empenho') as vl_empenhado_ano,
    sum(documentos.vl_documentos) filter (
        where documentos.etapa = 'pagamento' and not documentos.fl_outra_unidade
    ) as vl_pago_unidade,
    sum(documentos.vl_documentos) filter (
        where documentos.etapa = 'pagamento' and documentos.fl_outra_unidade
    ) as vl_pago_outra_unidade,
    sum(documentos.vl_documentos) filter (where documentos.etapa = 'pagamento') as vl_pago,
    min(documentos.mes) filter (where documentos.etapa = 'pagamento') as mes_primeiro_pagamento,
    max(documentos.mes) filter (where documentos.etapa = 'pagamento') as mes_ultimo_pagamento
from documentos
inner join {{ ref('mart_contrato') }} as contratos
    on documentos.cod_unidade_gestora = contratos.cod_unidade_gestora
    and documentos.nu_contrato = contratos.nu_contrato
group by documentos.cod_unidade_gestora, documentos.nu_contrato, documentos.ano
