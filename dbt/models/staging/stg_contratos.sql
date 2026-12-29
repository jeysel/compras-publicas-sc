-- ─────────────────────────────────────────────────────────────────────────────
-- stg_contratos.sql
-- Padronização e tipagem dos dados brutos de contratos públicos de SC
-- Fonte: raw.contratos (Transparência SC — 2016 a 2026)
-- ─────────────────────────────────────────────────────────────────────────────
 
with brutos_unicos as (

    -- Se o mesmo (unidade gestora, número) chegar com outra gestão (spec 057, R35),
    -- raw.contratos preserva os dois registros e o resumo lista o caso para decisão;
    -- no site, mantém-se o registro anterior (menor dtinclusao/cdgestao) para não
    -- alterar o contrato existente nem quebrar o índice único de mart_contrato.
    select distinct on (cdunidadegestora, nucontrato) *
    from {{ source('raw', 'contratos') }}
    order by
        cdunidadegestora asc,
        nucontrato asc,
        cast(dtinclusao as date) asc nulls last,
        cdgestao asc nulls last

),

com_acentos as (

    select
        contratos.*,
        pessoa_fisica.cod_pessoa_fisica,
        {{ corrigir_acentos('contratos.contratado') }} as contratado_com_acento,
        {{ corrigir_acentos('contratos.objeto') }} as objeto_com_acento,
        {{ corrigir_acentos('contratos.resumo') }} as resumo_com_acento,
        {{ corrigir_acentos('contratos.nmlocalexecucao') }} as local_execucao_corrigido
    from brutos_unicos as contratos
    left join {{ ref('stg_codigo_pessoa_fisica') }} as pessoa_fisica
        on contratos.idcontratado = pessoa_fisica.id_origem

),

source as (

    select
        com_acentos.*,
        {{ trocar_interrogacao('contratado_com_acento', 'contratado') }} as contratado_corrigido,
        {{ trocar_interrogacao('objeto_com_acento', 'objeto') }} as objeto_corrigido,
        {{ trocar_interrogacao('resumo_com_acento', 'resumo') }} as resumo_corrigido
    from com_acentos

),

com_texto_integral as (

    select
        source.*,
        concat_ws(' | ', source.resumo_corrigido, source.objeto_corrigido, source.local_execucao_corrigido) as texto_integral,
        regexp_replace(
            {{ sem_acento("concat_ws(' | ', source.resumo_corrigido, source.objeto_corrigido, source.local_execucao_corrigido)") }},
            '[\s\u00a0]+', ' ', 'g'
        ) as texto_normalizado
    from source
    -- Impede o Postgres de refazer a conta a cada uso da coluna.
    offset 0  -- noqa: AM09

),

com_protecao as (

    -- fl_texto_omitido marca o contrato que trata de uma pessoa determinada; o
    -- texto inteiro sai, porque apagar só o nome deixa o resto identificá-la.
    -- padrao_nome encontra o nome do contratado quando ele é pessoa física.
    select
        com_texto_integral.*,
        {{ trata_de_pessoa_determinada('texto_integral', 'texto_normalizado') }} as fl_texto_omitido,
        case
            when {{ eh_pessoa_fisica('idcontratado') }} then {{ padrao_do_nome('contratado_corrigido') }}
        end as padrao_nome
    from com_texto_integral
    offset 0  -- noqa: AM09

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
            else {{ limpar_identificador_pessoal('contratado_corrigido', nome=true) }}
        end                                         as nm_contratado,
        coalesce({{ eh_pessoa_fisica('idcontratado') }}, false) as fl_pessoa_fisica,
 
        -- ── Descrição do Contrato ────────────────────────────────────────
        fl_texto_omitido,
        case
            when fl_texto_omitido then {{ texto_omitido() }}
            else {{ limpar_texto_livre('resumo_corrigido', 'padrao_nome') }}
        end                                         as ds_resumo,
        case
            when fl_texto_omitido then {{ texto_omitido() }}
            else {{ limpar_texto_livre('objeto_corrigido', 'padrao_nome') }}
        end                                         as ds_objeto,
        -- Só para classificar o ramo: o texto original não sai do staging.
        resumo_corrigido                            as ds_resumo_original,
        objeto_corrigido                            as ds_objeto_original,
 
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
        case
            when not fl_texto_omitido then {{ limpar_texto_livre('local_execucao_corrigido', 'padrao_nome') }}
        end                                         as nm_local_execucao,
 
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

    from com_protecao

),

com_flags as (

    select
        renamed.*,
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
        -- não dá pra generalizar por limiar: os casos conferidos um a um ficam em
        -- stg_excecao_valor, por unidade gestora e número (spec 021, item 1:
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
            when excecao.nu_contrato is not null                    then true
            else false
        end                                              as fl_valor_suspeito,

        -- A exceção vale até uma nova conferência. Se o valor ou a situação mudar
        -- na fonte, o registro entra na lista de reconferir (spec 058).
        coalesce(
            excecao.nu_contrato is not null
            and (vl_original, vl_atual, ds_situacao)
            is distinct from (excecao.vl_original_conferido, excecao.vl_atual_conferido, excecao.ds_situacao_conferida),
            false
        )                                                as fl_reconferir,

        -- ── Registro que não virou contrato (spec 053) ───────────────────
        -- Ata fica fora: nela, valor atual zero é só saldo não usado.
        coalesce(
            ds_situacao = 'Em edição' and de_tipo_documento_legal is distinct from 'Ata de Registro de Preço', false
        )                                                as fl_em_edicao,
        coalesce(
            ds_situacao in ('Encerrado', 'Rescindido')
            and vl_atual <= {{ var('valor_sem_execucao_max') }}
            and de_tipo_documento_legal is distinct from 'Ata de Registro de Preço',
            false
        )                                                as fl_sem_execucao,
        -- Cadastro de teste: resumo e objeto trazem só a palavra "teste".
        -- "Teste de covid" e semelhantes são contratos reais.
        coalesce(
            {{ sem_acento('btrim(ds_resumo)') }} = 'teste' and {{ sem_acento('btrim(ds_objeto)') }} = 'teste', false
        )                                                as fl_teste,

        -- ── Classificação do registro (spec 051) ─────────────────────────
        -- O que compara um contrato com outro fica em int_contratos_repetidos,
        -- int_contratos_grupo e int_contratos_valor.
        case when {{ eh_sigef('renamed.nu_contrato') }} then 'SIGEF' else 'SICOP' end as sistema_origem,
        case
            when de_tipo_documento_legal = 'Ata de Registro de Preço' then 'ata'
            when de_tipo_documento_legal = 'Autorização Fornecimento' then 'autorizacao'
            when not {{ eh_sigef('renamed.nu_contrato') }} then 'obra'
            else 'contrato'
        end                                              as tipo_instrumento,
        -- A fonte inativa a obra no número ou só na situação
        coalesce(renamed.nu_contrato ilike '%inativo%' or ds_situacao = 'Inativado', false) as fl_inativo,
        case
            when length(regexp_replace(id_contratado, '[^0-9]', '', 'g')) = 14
                then left(regexp_replace(id_contratado, '[^0-9]', '', 'g'), 8)
        end                                              as raiz_cnpj,
        {{ sem_acento("concat_ws(' ', nm_contratado, renamed.nu_contrato, ds_objeto, ds_resumo)") }}
                                                         as texto_busca

    from renamed
    left join {{ ref('stg_excecao_valor') }} as excecao
        on renamed.cod_unidade_gestora = excecao.cod_unidade_gestora
        and renamed.nu_contrato = excecao.nu_contrato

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