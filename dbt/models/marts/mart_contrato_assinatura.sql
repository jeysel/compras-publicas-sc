{{ config(indexes=[{'columns': ['cod_unidade_gestora', 'nu_contrato'], 'unique': true}]) }}

-- ─────────────────────────────────────────────────────────────────────────────
-- mart_contrato_assinatura.sql
-- Alterações da ficha oficial por contrato (specs 058 e 060):
--   fl_corrigido = true   contratos em que o original publicado já incluía alterações
--                         (mostra "Como chegamos ao valor na assinatura" + alterações)
--   fl_corrigido = false  contratos com original certo e alterações na ficha oficial
--                         (mostra só "Alterações por ano", sem alterar valor nem prazo)
-- fl_conta_fecha: falso quando o atualizado (ou o original, em fl_corrigido = false)
-- mudou depois da leitura. A página então não mostra a conta nem a tabela.
-- Quem tem o valor lido no contrato (conta = documento) ou conta pelo empenhado não entra.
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
    fichas.alteracoes,
    true as fl_corrigido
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
    and fichas.alteracoes is not null
    and fichas.conta is distinct from 'documento'
    and contratos.origem_valor_cadeia is null
    and conferencia.tipo = 'assinatura'
    and conferencia.vl_conta = fichas.vl_assinatura

union all

select
    fichas.cod_unidade_gestora,
    fichas.nu_contrato,
    contratos.vl_original as vl_original_publicado,
    fichas.vl_atual_conferido,
    fichas.vl_atual_conferido - fichas.vl_original_conferido as vl_alteracoes,
    fichas.vl_original_conferido as vl_assinatura,
    contratos.vl_atual = fichas.vl_atual_conferido
    and contratos.vl_original = fichas.vl_original_conferido
    and contratos.vl_assinatura = fichas.vl_original_conferido as fl_conta_fecha,
    'Ficha do contrato no Portal da Transparência de SC'::text as fonte,
    fichas.dt_leitura,
    fichas.alteracoes,
    false as fl_corrigido
from {{ ref('stg_ficha_assinatura') }} as fichas
inner join {{ ref('mart_contrato') }} as contratos
    on fichas.cod_unidade_gestora = contratos.cod_unidade_gestora
    and fichas.nu_contrato = contratos.nu_contrato
left join {{ ref('int_conferencia_registro') }} as conferencia
    on fichas.cod_unidade_gestora = conferencia.cod_unidade_gestora
    and fichas.cod_gestao = conferencia.cod_gestao
    and fichas.nu_contrato = conferencia.nu_contrato
where
    fichas.tipo in ('prazo', 'alteracoes')
    and fichas.alteracoes is not null
    and fichas.conta is distinct from 'documento'
    and contratos.origem_valor_cadeia is null
    and contratos.tipo_instrumento <> 'ata'
    and contratos.origem_valor <> 'empenhado'
    and coalesce(conferencia.tipo, '') not in (
        'assinatura', 'assinatura_sem_final', 'empenhado', 'original_sem_final'
    )
