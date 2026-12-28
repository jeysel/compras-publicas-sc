{{ config(materialized='table', indexes=[{'columns': ['cod_unidade_gestora', 'nu_contrato'], 'unique': true}]) }}

-- ─────────────────────────────────────────────────────────────────────────────
-- int_contratos_ramo.sql
-- Ramo de atividade de cada contrato (spec 051). A regra está na macro
-- classificar_ramo; a amostra rotulada por um agente de IA, em
-- tests/assert_ramo_amostra_rotulada.sql. Lê o texto original, que não sai do staging. As marts antigas seguem com
-- classificar_ramo_atividade até o site novo entrar.
-- ─────────────────────────────────────────────────────────────────────────────

with contratos as materialized (

    select
        cod_unidade_gestora,
        nu_contrato,
        cod_unidade_gestora || '|' || nu_contrato as chave,
        sistema_origem,
        ds_resumo_original as ds_resumo,
        ds_objeto_original as ds_objeto
    from {{ ref('stg_contratos') }}

),

classificado as (

    {{ classificar_ramo('contratos') }}

)

select
    contratos.cod_unidade_gestora,
    contratos.nu_contrato,
    classificado.ramo,
    {{ slug('classificado.ramo') }} as slug_ramo
from contratos
inner join classificado on contratos.chave = classificado.chave
