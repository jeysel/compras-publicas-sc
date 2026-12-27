-- ─────────────────────────────────────────────────────────────────────────────
-- stg_contratos.sql
-- Padronização e tipagem dos dados brutos de contratos públicos de SC
-- Fonte: raw.contratos (Transparência SC — 2016 a 2026)
-- ─────────────────────────────────────────────────────────────────────────────
 
with source as (
 
    select
        contratos.*,
        pessoa_fisica.cod_pessoa_fisica
    from {{ source('raw', 'contratos') }} as contratos
    left join {{ ref('stg_codigo_pessoa_fisica') }} as pessoa_fisica
        on contratos.idcontratado = pessoa_fisica.id_origem
 
),
 
renamed as (
 
    select
        -- ── Unidade Gestora ──────────────────────────────────────────────
        cdunidadegestora                            as cod_unidade_gestora,
        nmunidadegestora                            as nm_unidade_gestora,
        cdgestao                                    as cod_gestao,
        nmgestao                                    as nm_gestao,
 
        -- ── Identificação do Contrato ────────────────────────────────────
        nucontrato                                  as nu_contrato,
        nuprocesso                                  as nu_processo,
        nuedital                                    as nu_edital,
        nudocumentolegal                            as nu_documento_legal,
        nuautorizacaoorgao                          as nu_autorizacao_orgao,
        nutitulo                                    as nu_titulo,
        nuprazo                                     as nu_prazo,
 
        -- ── Contratado (Fornecedor) ──────────────────────────────────────
        -- Pessoa física sai com código e nome genérico; nos demais nomes, sai
        -- o número pessoal que a fonte acrescenta ao de microempreendedores.
        case
            when {{ eh_pessoa_fisica('idcontratado') }} then cod_pessoa_fisica
            else idcontratado
        end                                         as id_contratado,
        case
            when {{ eh_pessoa_fisica('idcontratado') }} then 'Pessoa física'
            else {{ limpar_identificador_pessoal('contratado', nome=true) }}
        end                                         as nm_contratado,
 
        -- ── Descrição do Contrato ────────────────────────────────────────
        {{ limpar_identificador_pessoal('resumo') }} as ds_resumo,
        {{ limpar_identificador_pessoal('objeto') }} as ds_objeto,
 
        -- ── Datas ────────────────────────────────────────────────────────
        cast(dtinicio       as date)                as dt_inicio,
        cast(dtfim          as date)                as dt_fim,
        cast(dtfimatual     as date)                as dt_fim_atual,
        cast(dtassinatura   as date)                as dt_assinatura,
        cast(dtautorizacao  as date)                as dt_autorizacao,
        cast(dtinclusao     as date)                as dt_inclusao,
        cast(dtlimiteproposta as date)              as dt_limite_proposta,
        cast(dataproposta   as date)                as dt_proposta,
 
        -- ── Prazos (dias) ────────────────────────────────────────────────
        cast(diasoriginais  as integer)             as dias_originais,
        cast(diasaditados   as integer)             as dias_aditados,
        cast(diasatuais     as integer)             as dias_atuais,
 
        -- ── Valores ──────────────────────────────────────────────────────
        cast(vloriginal     as numeric(18, 2))      as vl_original,
        cast(vlatual        as numeric(18, 2))      as vl_atual,
        cast(vladitado      as numeric(18, 2))      as vl_aditado,
        cast(vlgarantia     as numeric(18, 2))      as vl_garantia,
        cast(vlpercgarantia as numeric(5, 2))       as vl_perc_garantia,
        cast(vlpercmulta    as numeric(5, 2))       as vl_perc_multa,
 
        -- ── Classificações ───────────────────────────────────────────────
        situacao                                    as ds_situacao,
        nmmodalidade                                as nm_modalidade,
        detipocontrato                              as de_tipo_contrato,
        detipodocumentolegal                        as de_tipo_documento_legal,
        nmregimeexecucao                            as nm_regime_execucao,
        demulta                                     as de_multa,
        deesptitulo                                 as de_esp_titulo,
 
        -- ── Bem Público ──────────────────────────────────────────────────
        nmbempublico                                as nm_bem_publico,
        bempublico                                  as fl_bem_publico,
 
        -- ── Interveniente ────────────────────────────────────────────────
        -- Os nomes de fiscais e representantes ficam só em raw.contratos.
        nminterveniente                             as nm_interveniente,
 
        -- ── Local de Execução ────────────────────────────────────────────
        {{ limpar_identificador_pessoal('nmlocalexecucao') }} as nm_local_execucao,
 
        -- ── Fiscalizador ─────────────────────────────────────────────────
        cdugfiscalizador                            as cod_ug_fiscalizador,
        ugfiscalizador                              as nm_ug_fiscalizador,
        cdgestaofiscalizador                        as cod_gestao_fiscalizador,
        gestaofiscalizador                          as nm_gestao_fiscalizador,
 
        -- ── Campos derivados ─────────────────────────────────────────────
        extract(year from cast(dtassinatura as date))   as ano_assinatura,
        extract(month from cast(dtassinatura as date))  as mes_assinatura,
        cast(vlatual as numeric(18,2))
            - cast(vloriginal as numeric(18,2))         as vl_variacao

    from source

),

com_flags as (

    select
        *,
        -- vl_variacao (vl_atual - vl_original) é a métrica oficial de escalada
        -- de custo (spec 013/014). vl_aditado diverge dela em ~24% dos
        -- contratos com aditivo, em magnitude acima de arredondamento —
        -- sinal de qualidade de dado da fonte, não descartado, só marcado.
        case
            when vl_aditado is null or vl_aditado = 0        then null
            when abs(vl_variacao - vl_aditado) > 0.01         then true
            else false
        end                                              as fl_aditivo_inconsistente,

        -- fl_valor_suspeito (spec 021): três padrões de corrupção de valor,
        -- nenhum coberto por fl_aditivo_inconsistente (calculado a partir de
        -- aditivo, não de magnitude absoluta). Padrão A: só vl_original
        -- explode (razão original/atual > 100x, ex. CT-00269/2022, 4.378x).
        -- Padrão C: só vl_atual explode, inverso de A (vl_atual > R$500mi
        -- com razão bem distante de 1 — exclui padrão B, que também tem
        -- vl_atual alto mas com os dois campos praticamente iguais).
        -- Padrão B: os dois campos explodem juntos (razão ≈ 1, ambos na
        -- casa de bilhões) — não é pego por nenhum teste de razão, então
        -- não dá pra generalizar por limiar; lista fechada dos 4 nu_contrato
        -- confirmados por inspeção manual linha a linha (spec 021, item 1:
        -- objeto/órgão de cada um é incompatível com um contrato genuíno na
        -- casa de bilhões — nenhum é obra de infraestrutura ou PPP real).
        case
            when vl_original is null or vl_atual is null           then null
            when vl_original < 0 or vl_atual < 0                   then true
            when vl_original / nullif(vl_atual, 0) > {{ var('valor_suspeito_razao_max') }}
                                                                     then true
            when vl_atual / nullif(vl_original, 0) > {{ var('valor_suspeito_razao_max') }}
                                                                     then true
            when vl_original > {{ var('valor_suspeito_teto_zero') }} and vl_atual = 0
                                                                     then true
            when vl_atual > {{ var('valor_suspeito_teto_atual') }}
                and abs(vl_original / nullif(vl_atual, 0) - 1) >= {{ var('valor_suspeito_tolerancia_razao') }}
                                                                     then true
            when nu_contrato in (
                {%- for contrato in var('valor_suspeito_contratos_excecao') %}
                '{{ contrato }}'{{ ',' if not loop.last else '' }}
                {%- endfor %}
            )                                                        then true
            else false
        end                                              as fl_valor_suspeito

    from renamed

),

cobertura_oficial as (

    -- Fronteira de cobertura temporal (spec 034): 2016 é o piso oficial —
    -- mesma data que a metodologia (/metodologia) e a home já publicavam.
    -- raw.contratos acumulou registros de 1994 em diante via upsert manual
    -- (spec 030), mas antes de ~2013 são linhas esparsas com anos inteiros
    -- ausentes (nada em 1995-2000, 2002-2003) e sem auditoria contra fonte
    -- oficial. 1994-2015 é tratado como cauda documentada: continua em
    -- raw.contratos e no seed, é cortado aqui num ponto só, e os 14 models a
    -- jusante herdam o recorte via ref(). O backfill oficial pré-2016 é a
    -- spec 006 (pendente), não este corte.
    -- coalesce(..., 9999): linha sem dt_assinatura (logo ano_assinatura nulo)
    -- passa adiante e é pega pelo teste not_null de ano_assinatura no yml,
    -- em vez de sumir em silêncio por causa deste filtro.
    select *
    from com_flags
    where coalesce(ano_assinatura, 9999) >= 2016

)

select * from cobertura_oficial