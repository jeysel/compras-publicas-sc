{{ config(indexes=[{'columns': ['cod_unidade_gestora', 'nu_contrato'], 'unique': true}]) }}

-- ─────────────────────────────────────────────────────────────────────────────
-- mart_contrato_pagamento.sql
-- Total pago de cada contrato com pagamento (spec 055). Só o pago tem total: o
-- empenhado fica por ano, em mart_contrato_execucao_ano. Contrato que não está
-- aqui não tem pagamento encontrado no período carregado.
-- ─────────────────────────────────────────────────────────────────────────────

select
    cod_unidade_gestora,
    nu_contrato,
    coalesce(sum(vl_pago_unidade), 0) as vl_pago_unidade,
    coalesce(sum(vl_pago_outra_unidade), 0) as vl_pago_outra_unidade,
    sum(vl_pago) as vl_pago,
    min(mes_primeiro_pagamento) as mes_primeiro_pagamento,
    max(mes_ultimo_pagamento) as mes_ultimo_pagamento
from {{ ref('mart_contrato_execucao_ano') }}
where vl_pago is not null
group by cod_unidade_gestora, nu_contrato
