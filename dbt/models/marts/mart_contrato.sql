{{ config(
    indexes=[
        {'columns': ['cod_unidade_gestora', 'nu_contrato'], 'unique': true},
        {'columns': ['slug_orgao', 'slug_contrato'], 'unique': true},
        {'columns': ['dt_assinatura']},
        {'columns': ['slug_orgao', 'ano_assinatura']},
        {'columns': ['slug_ramo', 'ano_assinatura']},
        {'columns': ['cod_fornecedor']},
        {'columns': ['motivo_fora']},
        {'columns': ['ano_assinatura', 'vl_original']}
    ],
    post_hook=["{{ indice_de_busca('texto_busca') }}", "analyze {{ this }}"]
) }}

-- ─────────────────────────────────────────────────────────────────────────────
-- mart_contrato.sql
-- Um contrato por linha, com tudo o que a ficha, a lista e a busca mostram
-- (spec 051). fl_conta_no_total é a única porta para as somas do site.
-- motivo_fora diz por que um registro não conta, um motivo só por registro, na
-- ordem abaixo (spec 053). É o que a aba "Fora da soma" lista. Em ata fica nulo:
-- ela tem filtro próprio.
--
-- vl_original é a medida oficial entre anos. Ata de registro de preços é limite
-- de compra, não gasto: seu valor fica só em vl_limite_ata.
-- vl_diferenca é quanto o contrato mudou. No recadastro, só o registro principal
-- tem diferença, medida contra vl_atual_recente (ver int_contratos_recadastro).
-- ─────────────────────────────────────────────────────────────────────────────

with contratos as (

    select
        stg.*,
        repetidos.nu_contrato is not null as fl_repetido_outro_sistema,
        repetidos.cod_unidade_gestora_sicop,
        repetidos.nu_contrato_sicop,
        coalesce(recadastro.fl_recadastrado, false) as fl_recadastrado,
        recadastro.nu_contrato is not null as fl_em_grupo_de_recadastro,
        recadastro.nu_contrato_principal,
        recadastro.nu_contrato_recente,
        recadastro.vl_atual_recente
    from {{ ref('stg_contratos') }} as stg
    left join {{ ref('int_contratos_repetidos') }} as repetidos
        on stg.cod_unidade_gestora = repetidos.cod_unidade_gestora
        and stg.nu_contrato = repetidos.nu_contrato
    left join {{ ref('int_contratos_recadastro') }} as recadastro
        on stg.cod_unidade_gestora = recadastro.cod_unidade_gestora
        and stg.nu_contrato = recadastro.nu_contrato

),

com_valores as (

    select
        contratos.*,
        case when contratos.tipo_instrumento <> 'ata' then contratos.vl_original end as vl_original_contrato,
        case when contratos.tipo_instrumento <> 'ata' then contratos.vl_atual end as vl_atual_contrato,
        case when contratos.tipo_instrumento = 'ata' then contratos.vl_original end as vl_limite_ata,
        case
            when
                contratos.tipo_instrumento = 'ata'
                or contratos.fl_recadastrado
                or coalesce(contratos.fl_valor_suspeito, false)
                then null
            when contratos.fl_em_grupo_de_recadastro then contratos.vl_atual_recente - contratos.vl_original
            else contratos.vl_atual - contratos.vl_original
        end as vl_diferenca,
        case
            when contratos.tipo_instrumento = 'ata' then null
            when contratos.fl_inativo then 'inativo'
            when contratos.fl_repetido_outro_sistema then 'repetido'
            when contratos.fl_recadastrado then 'recadastro'
            when contratos.fl_valor_suspeito then 'em_conferencia'
            when contratos.fl_teste then 'teste'
            when contratos.fl_em_edicao then 'em_edicao'
            when contratos.fl_sem_execucao then 'sem_execucao'
        end as motivo_fora,
        {{ slug('contratos.nu_contrato') }} as slug_numero
    from contratos

)

select
    contratos.cod_unidade_gestora,
    contratos.nu_contrato,
    contratos.slug_numero
    || case
        when
            row_number() over (
                partition by contratos.cod_unidade_gestora, contratos.slug_numero order by contratos.nu_contrato
            ) > 1
            then '-' || row_number() over (
                partition by contratos.cod_unidade_gestora, contratos.slug_numero order by contratos.nu_contrato
            )
        else ''
    end as slug_contrato,

    -- Órgão
    contratos.cod_gestao,
    orgaos.nm_orgao,
    orgaos.sigla_orgao,
    orgaos.slug_orgao,

    -- Fornecedor. Pessoa física não tem código: não ganha página nem ranking.
    contratos.id_contratado,
    contratos.nm_contratado,
    contratos.raiz_cnpj,
    case
        when contratos.fl_pessoa_fisica then null
        else coalesce(contratos.raiz_cnpj, nullif({{ slug('contratos.id_contratado') }}, ''))
    end as cod_fornecedor,
    contratos.fl_pessoa_fisica,

    -- O que é
    contratos.ds_resumo,
    contratos.ds_objeto,
    {{ titulo_do_contrato('contratos.ds_resumo', 'contratos.ds_objeto') }} as ds_titulo,
    contratos.fl_texto_omitido,
    ramo.ramo,
    ramo.slug_ramo,
    contratos.tipo_instrumento,
    contratos.nm_modalidade,
    contratos.nm_regime_execucao,
    contratos.nm_local_execucao,
    contratos.nu_processo,
    contratos.nu_edital,
    contratos.ds_situacao,
    contratos.sistema_origem,

    -- Valores
    contratos.vl_original_contrato as vl_original,
    contratos.vl_atual_contrato as vl_atual,
    contratos.vl_limite_ata,
    contratos.vl_atual_recente,
    contratos.vl_diferenca,

    -- Datas
    contratos.dt_assinatura,
    contratos.ano_assinatura::integer as ano_assinatura,
    contratos.dt_inicio,
    contratos.dt_fim,
    contratos.dt_fim_atual,
    contratos.dt_inclusao,

    -- Marcações
    contratos.tipo_instrumento <> 'ata' and contratos.motivo_fora is null as fl_conta_no_total,
    contratos.motivo_fora,
    contratos.dt_assinatura > corte.dt_corte as fl_depois_do_corte,
    contratos.fl_inativo,
    contratos.fl_repetido_outro_sistema,
    contratos.cod_unidade_gestora_sicop as cod_unidade_gestora_outro_sistema,
    contratos.nu_contrato_sicop as nu_contrato_outro_sistema,
    contratos.fl_recadastrado,
    contratos.nu_contrato_principal,
    contratos.nu_contrato_recente,
    coalesce(contratos.fl_valor_suspeito, false) as fl_valor_suspeito,
    coalesce(contratos.fl_reconferir, false) as fl_reconferir,
    coalesce(contratos.fl_em_edicao, false) as fl_em_edicao,
    coalesce(contratos.fl_sem_execucao, false) as fl_sem_execucao,
    contratos.fl_aditivo_inconsistente,

    contratos.texto_busca
from com_valores as contratos
inner join {{ ref('int_orgaos') }} as orgaos
    on contratos.cod_unidade_gestora = orgaos.cod_unidade_gestora
inner join {{ ref('int_contratos_ramo') }} as ramo
    on contratos.cod_unidade_gestora = ramo.cod_unidade_gestora
    and contratos.nu_contrato = ramo.nu_contrato
cross join {{ ref('mart_corte') }} as corte
