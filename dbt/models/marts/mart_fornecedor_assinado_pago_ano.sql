{{ config(indexes=[{'columns': ['cod_fornecedor', 'ano'], 'unique': true}]) }}

-- ─────────────────────────────────────────────────────────────────────────────
-- mart_fornecedor_assinado_pago_ano.sql
-- O que a página da empresa mostra em "Assinado e pago por ano" (spec 059): uma
-- linha por ano, também quando não houve contrato novo. A regra está em
-- macros/periodos.sql. Contratos em vigência não se somam entre anos: o mesmo
-- contrato aparece em cada ano em que vigora.
-- ─────────────────────────────────────────────────────────────────────────────

{{ assinado_e_pago_por_ano('cod_fornecedor', 'mart_fornecedor_pagamento_ano') }}
