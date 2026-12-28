{{ config(materialized='table', indexes=[{'columns': ['cod_unidade_gestora', 'nu_contrato'], 'unique': true}]) }}

-- ─────────────────────────────────────────────────────────────────────────────
-- int_contratos_ramo.sql
-- Ramo de atividade de cada contrato (specs 051 e 056):
-- 1. Registro do SICOP é obra.
-- 2. O código da classificação oficial define o ramo.
-- 3. Se o código é amplo e o texto indica um dos ramos que ele aceita, vale o
--    ramo do texto. Se indica outro, ou nenhum, vale o do código.
-- 4. Alguns códigos têm correções próprias, na macro ajuste_de_ramo.
-- 5. Sem código, ou com código fora da tabela, vale o texto.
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
        contratos.sistema_origem,
        codigos.ramos_do_texto,
        case
            when lidos.cod_classificacao in ('1', '161', '164', '167', '174', '180', '184', '186', '214', '255') then
                ' ' || trim(regexp_replace(
                    {{ sem_acento("coalesce(contratos.ds_resumo, '') || ' ' || coalesce(contratos.ds_objeto, '')") }},
                    '[^a-z0-9]+', ' ', 'g'
                )) || ' '
        end as texto_do_ajuste
    from contratos
    inner join pelo_texto on contratos.chave = pelo_texto.chave
    left join {{ ref('stg_contratos_classificacao') }} as lidos
        on
            contratos.sistema_origem = 'SIGEF'
            and contratos.cod_unidade_gestora = lidos.cod_unidade_gestora
            and contratos.nu_contrato = lidos.nu_contrato
    left join {{ ref('stg_classificacao_ramo') }} as codigos on lidos.cod_classificacao = codigos.cod_classificacao

),

ajustado as (

    select
        *,
        {{ ajuste_de_ramo('cod_classificacao', 'ramo_do_texto', 'texto_do_ajuste') }} as ramo_do_ajuste
    from com_codigo

),

com_origem as (

    select
        *,
        case
            when sistema_origem = 'SICOP' then 'obra'
            when nm_classificacao is null then 'texto'
            when ramo_do_ajuste = ramo_do_codigo then 'oficial'
            when ramo_do_ajuste is not null then 'oficial_e_texto'
            when
                ramo_do_texto <> ramo_do_codigo
                and string_to_array(ramos_do_texto, '|') && array[ramo_do_texto, '*']
                then 'oficial_e_texto'
            else 'oficial'
        end as origem_ramo
    from ajustado

),

escolhido as (

    select
        *,
        case origem_ramo
            when 'oficial' then ramo_do_codigo
            when 'oficial_e_texto' then coalesce(ramo_do_ajuste, ramo_do_texto)
            else ramo_do_texto
        end as ramo
    from com_origem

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
