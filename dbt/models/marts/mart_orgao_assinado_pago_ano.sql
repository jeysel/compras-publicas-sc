{{ config(indexes=[{'columns': ['cod_unidade_gestora', 'ano'], 'unique': true}]) }}

-- ─────────────────────────────────────────────────────────────────────────────
-- mart_orgao_assinado_pago_ano.sql
-- O que a página do órgão mostra em "Assinado e pago por ano" (spec 059): uma
-- linha por ano, também quando não houve contrato novo. A regra está em
-- macros/periodos.sql. Contratos em vigência não se somam entre anos: o mesmo
-- contrato aparece em cada ano em que vigora.
-- ─────────────────────────────────────────────────────────────────────────────

{{ assinado_e_pago_por_ano('cod_unidade_gestora', 'mart_orgao_pagamento_ano') }}
