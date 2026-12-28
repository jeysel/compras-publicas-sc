{{
    config(
        indexes=[
            {'columns': ['ramo_atividade', 'dt_inicio']},
            {'columns': ['fl_valor_suspeito']},
        ]
    )
}}

-- ─────────────────────────────────────────────────────────────────────────────
-- fct_contratos_ramo.sql
-- Contratos individuais com classificação por ramo de atividade
-- Exclui contratos de teste (objeto 'teste') e valores abaixo de R$ 1.000.
-- Regra de classificação centralizada na macro classificar_ramo_atividade.
-- ─────────────────────────────────────────────────────────────────────────────

with contratos as (

    select * from {{ ref('stg_contratos') }}

),

classificado as (

    select
        nu_contrato,
        id_contratado,
        nm_contratado,
        cod_unidade_gestora,
        nm_unidade_gestora,
        nm_modalidade,
        ds_objeto,
        dt_assinatura,
        dt_inicio,
        dt_fim_atual,
        ano_assinatura,
        vl_original,
        vl_atual,
        coalesce(vl_aditado, 0)     as vl_aditado,
        ds_situacao,
        fl_valor_suspeito,

        {{ classificar_ramo_atividade('ds_objeto_original') }} as ramo_atividade

    from contratos
    -- Exclui contratos de teste e valores abaixo de R$ 1.000
    where lower(ds_objeto) not in ('teste', 'teste.')
      and lower(trim(ds_objeto)) != 'teste'
      and vl_original > 1000

)

select * from classificado
