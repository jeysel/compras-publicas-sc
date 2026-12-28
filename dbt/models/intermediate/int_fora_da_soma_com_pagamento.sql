-- ─────────────────────────────────────────────────────────────────────────────
-- int_fora_da_soma_com_pagamento.sql
-- Contratos fora da soma do site que têm pagamento, para conferência interna
-- (spec 055, R20). Não muda nenhum número. O registro repetido entre os dois
-- sistemas não aparece: os documentos dele estão no registro do SICOP.
-- ─────────────────────────────────────────────────────────────────────────────

select
    contratos.cod_unidade_gestora,
    contratos.nu_contrato,
    contratos.motivo_fora,
    contratos.tipo_instrumento,
    contratos.ds_situacao,
    contratos.ano_assinatura,
    contratos.vl_original,
    contratos.vl_atual,
    pagamento.vl_pago
from {{ ref('mart_contrato_pagamento') }} as pagamento
inner join {{ ref('mart_contrato') }} as contratos
    on pagamento.cod_unidade_gestora = contratos.cod_unidade_gestora
    and pagamento.nu_contrato = contratos.nu_contrato
where not contratos.fl_conta_no_total
