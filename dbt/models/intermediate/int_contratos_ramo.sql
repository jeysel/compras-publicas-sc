{{ config(materialized='table', indexes=[{'columns': ['cod_unidade_gestora', 'nu_contrato'], 'unique': true}]) }}

-- ─────────────────────────────────────────────────────────────────────────────
-- int_contratos_ramo.sql
-- Ramo de atividade de cada contrato (specs 051 e 056):
-- 1. Registro do SICOP é obra.
-- 2. O código da classificação oficial define o ramo.
-- 3. Se o código é amplo e o texto indica um dos ramos que ele aceita, vale o
--    ramo do texto. Se indica outro, ou nenhum, vale o do código.
-- 4. Sem código, ou com código fora da tabela, vale o texto.
-- A regra do texto está na macro classificar_ramo; a amostra rotulada por um
-- agente de IA, em tests/assert_ramo_amostra_rotulada.sql. Lê o texto original,
-- que não sai do staging. As marts antigas seguem com classificar_ramo_atividade.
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

pelo_texto as (

    {{ classificar_ramo('contratos') }}

),

com_codigo as (

    select
        contratos.cod_unidade_gestora,
        contratos.nu_contrato,
        lidos.cod_classificacao,
        codigos.nm_classificacao,
        codigos.ramo as ramo_do_codigo,
        pelo_texto.ramo as ramo_do_texto,
        case
            when contratos.sistema_origem = 'SICOP' then 'obra'
            when codigos.cod_classificacao is null then 'texto'
            when
                pelo_texto.ramo <> codigos.ramo
                and string_to_array(codigos.ramos_do_texto, '|') && array[pelo_texto.ramo, '*']
                then 'oficial_e_texto'
            else 'oficial'
        end as origem_ramo
    from contratos
    inner join pelo_texto on contratos.chave = pelo_texto.chave
    left join {{ ref('stg_contratos_classificacao') }} as lidos
        on
            contratos.sistema_origem = 'SIGEF'
            and contratos.cod_unidade_gestora = lidos.cod_unidade_gestora
            and contratos.nu_contrato = lidos.nu_contrato
    left join {{ ref('stg_classificacao_ramo') }} as codigos on lidos.cod_classificacao = codigos.cod_classificacao

),

escolhido as (

    select
        *,
        case when origem_ramo = 'oficial' then ramo_do_codigo else ramo_do_texto end as ramo
    from com_codigo

)

select
    cod_unidade_gestora,
    nu_contrato,
    ramo,
    {{ slug('ramo') }} as slug_ramo,
    origem_ramo,
    cod_classificacao,
    nm_classificacao
from escolhido
