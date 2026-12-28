{{ config(indexes=[{'columns': ['cod_fornecedor', 'ano'], 'unique': true}]) }}

-- ─────────────────────────────────────────────────────────────────────────────
-- mart_fornecedor_pagamento_ano.sql
-- Pago em cada ano nos contratos do fornecedor, juntando matriz e filiais (spec 058).
-- São os mesmos contratos da soma da página, de qualquer ano de assinatura: o ano aqui
-- é o do pagamento. Não é tudo o que foi pago: falta o que não tem contrato na base. Pessoa física fica fora.
-- O empenhado não entra: não pode ser somado entre anos.
-- ─────────────────────────────────────────────────────────────────────────────

with contratos as (

    {{ contratos_das_somas('contratos.fl_conta_no_total and contratos.cod_fornecedor is not null') }}

)

select
    contratos.cod_fornecedor,
    execucao.ano,
    sum(execucao.vl_pago) as vl_pago,
    count(*) as qt_contratos,
    execucao.ano = extract(year from corte.dt_pago_ate) as fl_incompleto
from contratos
inner join {{ ref('mart_contrato_execucao_ano') }} as execucao
    on contratos.cod_unidade_gestora = execucao.cod_unidade_gestora
    and contratos.nu_contrato = execucao.nu_contrato
cross join {{ ref('mart_documentos_corte') }} as corte
where execucao.vl_pago is not null
group by contratos.cod_fornecedor, execucao.ano, corte.dt_pago_ate
