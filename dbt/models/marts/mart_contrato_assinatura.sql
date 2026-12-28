{{ config(indexes=[{'columns': ['cod_unidade_gestora', 'nu_contrato'], 'unique': true}]) }}

-- ─────────────────────────────────────────────────────────────────────────────
-- mart_contrato_assinatura.sql
-- Como se chegou ao valor na assinatura dos contratos em que o Portal da Transparência
-- publica, como original, um número que já inclui alterações (spec 058):
--   valor atualizado − alterações feitas depois da assinatura = valor na assinatura
-- fl_conta_fecha: falso quando o atualizado mudou depois da leitura. A página então não
-- mostra a conta. Quem tem o valor lido no contrato (conta = documento) não entra aqui.
-- alteracoes: data;tipo;item;valor, separadas por "|". Só as que mudam valor ou prazo.
-- ─────────────────────────────────────────────────────────────────────────────

select
    fichas.cod_unidade_gestora,
    fichas.nu_contrato,
    contratos.vl_original as vl_original_publicado,
    fichas.vl_atual_conferido,
    fichas.vl_atual_conferido - fichas.vl_assinatura as vl_alteracoes,
    fichas.vl_assinatura,
    contratos.vl_atual = fichas.vl_atual_conferido as fl_conta_fecha,
    conferencia.fonte,
    conferencia.dt_conferencia as dt_leitura,
    fichas.alteracoes
from {{ ref('stg_ficha_assinatura') }} as fichas
inner join {{ ref('int_conferencia_registro') }} as conferencia
    on fichas.cod_unidade_gestora = conferencia.cod_unidade_gestora
    and fichas.cod_gestao = conferencia.cod_gestao
    and fichas.nu_contrato = conferencia.nu_contrato
inner join {{ ref('mart_contrato') }} as contratos
    on fichas.cod_unidade_gestora = contratos.cod_unidade_gestora
    and fichas.nu_contrato = contratos.nu_contrato
where
    fichas.tipo = 'assinatura'
    and conferencia.tipo = 'assinatura'
    and conferencia.vl_conta = fichas.vl_assinatura
