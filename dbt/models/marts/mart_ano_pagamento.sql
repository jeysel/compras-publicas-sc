-- ─────────────────────────────────────────────────────────────────────────────
-- mart_ano_pagamento.sql
-- Contratado e pago até a data dos dados, sempre dos mesmos contratos: os que
-- entram nas somas, pelo ano da assinatura (spec 055). Só há linha para ano
-- coberto desde janeiro pelos pagamentos. Contratos recentes ainda têm pagamentos
-- por vir: a parte paga de um ano não se compara com a de outro.
-- ─────────────────────────────────────────────────────────────────────────────

with contratos as (

    {{ contratos_das_somas() }}

)

select
    contratos.ano_assinatura as ano,
    contratos.tipo_instrumento,
    count(*) as qt_contratos,
    sum(contratos.vl_conta) as vl_contratado,
    count(pagamentos.nu_contrato) as qt_com_pagamento,
    coalesce(sum(pagamentos.vl_pago), 0) as vl_pago
from contratos
inner join {{ ref('mart_documentos_corte') }} as periodo
    on make_date(contratos.ano_assinatura, 1, 1) >= periodo.mes_pago_inicio
left join {{ ref('mart_contrato_pagamento') }} as pagamentos
    on contratos.cod_unidade_gestora = pagamentos.cod_unidade_gestora
    and contratos.nu_contrato = pagamentos.nu_contrato
group by contratos.ano_assinatura, contratos.tipo_instrumento
