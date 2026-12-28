{{ config(materialized='table') }}

-- ─────────────────────────────────────────────────────────────────────────────
-- int_documentos_ligacao.sql
-- Liga cada soma de documentos ao registro do contrato (spec 055, R13 e R14). O
-- número se repete entre unidades gestoras: nunca liga só por ele, salvo a obra.
--
-- Ligados (regra):
--   mesma_unidade         documento e empenho original na mesma unidade: unidade e número
--   so_unidade_documento  unidades diferentes, e só a do documento tem o contrato
--   so_unidade_empenho    unidades diferentes, e só a do empenho original tem
--   credor                as duas têm, e o credor é o contratado de uma só
--   obra_outra_unidade    obra com número em uma única unidade da base, mesmo credor
-- Sem ligação (regra):
--   duvida                as duas têm, e o credor não decide
--   duas_gestoes          o par unidade e número existe em duas gestões
--   obra_varias_unidades, obra_outro_credor, numero_em_outra_unidade
--   fora_da_base          nenhuma unidade da base tem o número
-- A comparação do credor é feita na carga; o documento dele não é gravado.
-- ─────────────────────────────────────────────────────────────────────────────

with base as (

    select * from {{ ref('stg_contratos_chave') }}

),

numeros as (

    select
        nu_contrato,
        count(*) as qt_unidades
    from base
    group by nu_contrato

),

candidatos as (

    select
        documentos.*,
        coalesce(documentos.cod_ug_empenho, documentos.cod_ug_documento)
        <> documentos.cod_ug_documento as fl_unidades_diferentes,
        no_documento.nu_contrato is not null as fl_no_documento,
        no_empenho.nu_contrato is not null as fl_no_empenho,
        greatest(no_documento.qt_gestoes, no_empenho.qt_gestoes) as qt_gestoes,
        coalesce(numeros.qt_unidades, 0) as qt_unidades
    from {{ ref('stg_documentos_contrato') }} as documentos
    left join base as no_documento
        on documentos.cod_ug_documento = no_documento.cod_unidade_gestora
        and documentos.nu_contrato = no_documento.nu_contrato
    left join base as no_empenho
        on documentos.cod_ug_empenho = no_empenho.cod_unidade_gestora
        and documentos.nu_contrato = no_empenho.nu_contrato
    left join numeros
        on documentos.nu_contrato = numeros.nu_contrato

),

regras as (

    select
        candidatos.*,
        case
            when qt_gestoes > 1 then 'duas_gestoes'
            when not fl_unidades_diferentes and fl_no_documento then 'mesma_unidade'
            when fl_no_documento and not fl_no_empenho then 'so_unidade_documento'
            when fl_no_empenho and not fl_no_documento then 'so_unidade_empenho'
            when fl_no_documento and fl_no_empenho and fl_credor_ug_documento <> fl_credor_ug_empenho then 'credor'
            when fl_no_documento and fl_no_empenho then 'duvida'
            when sistema_origem = 'SICOP' and qt_unidades = 1 and cod_ug_obra is not null then 'obra_outra_unidade'
            when qt_unidades = 0 then 'fora_da_base'
            when sistema_origem = 'SIGEF' then 'numero_em_outra_unidade'
            when qt_unidades > 1 then 'obra_varias_unidades'
            else 'obra_outro_credor'
        end as regra
    from candidatos

),

ligados as (

    select
        regras.*,
        case
            when regra in ('mesma_unidade', 'so_unidade_documento') then cod_ug_documento
            when regra = 'so_unidade_empenho' then cod_ug_empenho
            when regra = 'credor' and fl_credor_ug_documento then cod_ug_documento
            when regra = 'credor' then cod_ug_empenho
            when regra = 'obra_outra_unidade' then cod_ug_obra
        end as cod_ug_contrato
    from regras

)

select
    etapa,
    mes,
    extract(year from mes)::integer as ano,
    sistema_origem,
    nu_contrato,
    cod_ug_documento,
    cod_ug_empenho,
    cod_ug_contrato,
    regra,
    cod_ug_contrato is not null as fl_ligado,
    cod_ug_contrato <> cod_ug_documento as fl_outra_unidade,
    fl_dois_numeros,
    tipo_documento,
    vl_documentos,
    qt_linhas
from ligados
