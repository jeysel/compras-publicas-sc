{{ config(
    indexes=[
        {'columns': ['cod_unidade_gestora', 'nu_contrato'], 'unique': true},
        {'columns': ['slug_orgao', 'slug_contrato'], 'unique': true},
        {'columns': ['dt_assinatura']},
        {'columns': ['slug_orgao', 'ano_assinatura']},
        {'columns': ['slug_ramo', 'ano_assinatura']},
        {'columns': ['cod_fornecedor']},
        {'columns': ['motivo_fora']},
        {'columns': ['cod_grupo']},
        {'columns': ['ano_assinatura', 'vl_conta']},
        {'columns': ['slug_forma_contratacao']},
        {'columns': ['fl_bens_servicos', 'ds_situacao', 'dt_fim_atual']}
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
-- vl_original é o que a fonte publica. vl_conta é o que as somas usam, com a
-- origem em origem_valor (ver int_contratos_valor):
--   original   quase todos
--   final      encerrado que passou o saldo para outro registro do contrato
--              ou, conferido um a um, com o original publicado que não serve
--   empenhado  aberto que passou o contrato adiante, conferido um a um
--   assinatura o original publicado já inclui alterações; conferido um a um
-- Ata de registro de preços compromete o fornecedor com as condições registradas,
-- mas não obriga o órgão a comprar (Lei 14.133/2021, art. 83). O valor dela é o
-- máximo que pode ser comprado, não gasto: fica só em vl_limite_ata.
-- Todo registro conta no ano da assinatura que a fonte informa, também a renovação
-- e o aditivo com número próprio: o contrato passa a valer na assinatura.
-- vl_diferenca compara o valor na assinatura (o original, salvo o conferido) e o
-- atual do mesmo registro. É nula em quem
-- passou o contrato adiante: ali a diferença é saldo, não redução.
-- vl_assinatura é o valor na assinatura que a página mostra, também quando o registro
-- conta pelo final ou pelo empenhado: o conferido ou, sem conferência, o original.
-- fl_valor_suspeito aqui é o valor que segue em conferência: quem foi conferido e
-- conta, ou passou o saldo adiante, sai dela. Quando o atual publicado não serve
-- (original_sem_final, assinatura_sem_final), ele também não prova que o contrato ficou sem execução.
-- vl_equivalente é uma conta do site, não um dado oficial (macros/prazo.sql). Só bens e
-- serviços têm: em obra, o valor é o da obra inteira. dt_fim_assinatura é o fim original
-- publicado, salvo em contrato com a ficha lida (stg_ficha_assinatura); nula quando o
-- prazo na assinatura falta, não é válido ou não foi confirmado.
-- Registro ainda em edição, ou encerrado com o atual zerado, sai por esse motivo: ali o
-- valor não chegou a valer, e não há o que conferir.
-- ─────────────────────────────────────────────────────────────────────────────

with veio_de_unidade as (

    select distinct on (cod_unidade_destino_final, nu_contrato_destino_final)
        cod_unidade_destino_final,
        nu_contrato_destino_final,
        cod_unidade_primeiro as cod_unidade_origem,
        nu_contrato_primeiro as nu_contrato_origem,
        cod_unidade_valor,
        nu_contrato_valor,
        vl_cadeia,
        origem_valor_cadeia
    from {{ ref('int_contratos_mudanca_unidade') }}
    where caso in ('repetido', 'cadeia_mesma_data')
    order by
        cod_unidade_destino_final asc,
        nu_contrato_destino_final asc,
        case when caso = 'cadeia_mesma_data' then 0 else 1 end asc,
        cod_unidade_origem desc,
        nu_contrato_origem desc

),

veio_de_recadastro as (

    select distinct on (cod_unidade_gestora, nu_contrato_destino_final)
        cod_unidade_gestora,
        nu_contrato_destino_final,
        nu_contrato_primeiro,
        cod_unidade_valor,
        nu_contrato_valor,
        vl_recadastro,
        origem_valor_recadastro
    from {{ ref('int_contratos_recadastro') }}
    order by
        cod_unidade_gestora asc,
        nu_contrato_destino_final asc

),

contratos as (

    select
        stg.*,
        repetidos.nu_contrato is not null as fl_repetido_outro_sistema,
        repetidos.cod_unidade_gestora_sicop,
        repetidos.nu_contrato_sicop,
        mudou_para.nu_contrato_destino_final is not null as fl_mudou_unidade,
        recad_para.nu_contrato_destino_final is not null as fl_outro_numero,
        coalesce(mudou_para.cod_unidade_destino_final, recad_para.cod_unidade_gestora) as cod_unidade_destino_final,
        coalesce(mudou_para.nu_contrato_destino_final, recad_para.nu_contrato_destino_final) as nu_contrato_destino_final,
        coalesce(veio_recad.cod_unidade_gestora, renov.cod_unidade_gestora, veio_de.cod_unidade_origem) as cod_unidade_origem_mudanca,
        coalesce(veio_recad.nu_contrato_primeiro, renov.nu_contrato_primeiro, veio_de.nu_contrato_origem) as nu_contrato_origem_mudanca,
        veio_recad.nu_contrato_primeiro is not null as fl_recadastrado,
        (
            veio_recad.nu_contrato_primeiro is not null
            or renov.nu_contrato is not null
            or (
                veio_de.nu_contrato_origem is not null
                and not (
                    stg.cod_unidade_gestora = '520001'
                    and stg.nu_contrato = '2024CT000746'
                )
            )
        ) as fl_juntou_cadastros,
        coalesce(veio_recad.vl_recadastro, renov.vl_periodo_novo, veio_de.vl_cadeia) as vl_cadeia,
        coalesce(
            veio_recad.origem_valor_recadastro,
            case when renov.nu_contrato is not null then 'renovacao_periodo_novo' end,
            veio_de.origem_valor_cadeia
        ) as origem_valor_cadeia,
        renov.dt_inicio_periodo as dt_inicio_periodo_novo,
        renov.dt_fim_periodo as dt_fim_periodo_novo,
        stg_valor.dt_inicio as dt_inicio_valor_cadeia,
        stg_valor.dt_fim as dt_fim_valor_cadeia,
        ficha_valor.nu_contrato is not null as fl_ficha_valor_cadeia,
        ficha_valor.dt_fim_assinatura as dt_fim_lido_valor_cadeia,
        grupo.cod_grupo,
        valor.vl_conta as vl_conta_conferido,
        coalesce(valor.origem_valor, 'original') as origem_valor,
        valor.nu_contrato_seguinte,
        coalesce(conferencia.tipo = 'em_dobro', false) as fl_em_dobro,
        case when conferencia.tipo <> 'final' then conferencia.vl_original_mantido end as vl_assinatura_conferido,
        mantido.vl_original_mantido as vl_original_mantido_carga,
        case when conferencia.tipo = 'em_dobro' then conferencia.nu_contrato_relacionado end as nu_contrato_principal,
        coalesce(conferencia.tipo = 'alteracao_unica', false) as fl_alteracao_unica,
        coalesce(conferencia.tipo in ('original_sem_final', 'assinatura_sem_final'), false) as fl_sem_final,
        coalesce(stg.fl_valor_suspeito, false)
        and not coalesce(conferencia.tipo in ('original', 'original_sem_final', 'final', 'assinatura_sem_final'), false)
        and coalesce(valor.origem_valor, '') <> 'final'
        and not coalesce(stg.fl_em_edicao, false)
        and not (coalesce(stg.fl_sem_execucao, false) and stg.vl_atual = 0) as fl_em_conferencia,
        -- Só o registro em dobro sai da lista, quando o que ficaria no lugar deixa de contar
        lista.nu_contrato is not null and conferencia.nu_contrato is null
        or coalesce(conferencia.fl_reconferir, false) as fl_a_reconferir,
        ficha.nu_contrato is not null as fl_ficha_do_prazo,
        ficha.dt_fim_assinatura as dt_fim_lido,
        coalesce(ficha.fl_prorrogado, false) or coalesce(stg.dt_fim_atual > stg.dt_fim, false) as fl_prorrogado
    from {{ ref('stg_contratos') }} as stg
    left join {{ ref('int_contratos_repetidos') }} as repetidos
        on stg.cod_unidade_gestora = repetidos.cod_unidade_gestora
        and stg.nu_contrato = repetidos.nu_contrato
    left join {{ ref('int_contratos_mudanca_unidade') }} as mudou_para
        on stg.cod_unidade_gestora = mudou_para.cod_unidade_origem
        and stg.nu_contrato = mudou_para.nu_contrato_origem
        and mudou_para.caso in ('repetido', 'cadeia_mesma_data')
    left join {{ ref('int_contratos_recadastro') }} as recad_para
        on stg.cod_unidade_gestora = recad_para.cod_unidade_gestora
        and stg.nu_contrato = recad_para.nu_contrato_origem
    left join veio_de_unidade as veio_de
        on stg.cod_unidade_gestora = veio_de.cod_unidade_destino_final
        and stg.nu_contrato = veio_de.nu_contrato_destino_final
    left join veio_de_recadastro as veio_recad
        on stg.cod_unidade_gestora = veio_recad.cod_unidade_gestora
        and stg.nu_contrato = veio_recad.nu_contrato_destino_final
    left join {{ ref('stg_renovacao_valor_total') }} as renov
        on stg.cod_unidade_gestora = renov.cod_unidade_gestora
        and stg.nu_contrato = renov.nu_contrato
    left join {{ ref('stg_contratos') }} as stg_valor
        on coalesce(veio_recad.cod_unidade_valor, veio_de.cod_unidade_valor) = stg_valor.cod_unidade_gestora
        and coalesce(veio_recad.nu_contrato_valor, veio_de.nu_contrato_valor) = stg_valor.nu_contrato
    left join {{ ref('stg_ficha_assinatura') }} as ficha_valor
        on stg_valor.cod_unidade_gestora = ficha_valor.cod_unidade_gestora
        and stg_valor.cod_gestao is not distinct from ficha_valor.cod_gestao
        and stg_valor.nu_contrato = ficha_valor.nu_contrato
        and ficha_valor.tipo <> 'alteracoes'
    left join {{ ref('int_contratos_grupo') }} as grupo
        on stg.cod_unidade_gestora = grupo.cod_unidade_gestora
        and stg.cod_gestao is not distinct from grupo.cod_gestao
        and stg.nu_contrato = grupo.nu_contrato
    left join {{ ref('int_contratos_valor') }} as valor
        on stg.cod_unidade_gestora = valor.cod_unidade_gestora
        and stg.cod_gestao is not distinct from valor.cod_gestao
        and stg.nu_contrato = valor.nu_contrato
    left join {{ ref('stg_conferencia_registro') }} as lista
        on stg.cod_unidade_gestora = lista.cod_unidade_gestora
        and stg.cod_gestao is not distinct from lista.cod_gestao
        and stg.nu_contrato = lista.nu_contrato
    left join {{ ref('int_conferencia_registro') }} as conferencia
        on stg.cod_unidade_gestora = conferencia.cod_unidade_gestora
        and stg.cod_gestao is not distinct from conferencia.cod_gestao
        and stg.nu_contrato = conferencia.nu_contrato
    left join {{ ref('stg_ficha_assinatura') }} as ficha
        on stg.cod_unidade_gestora = ficha.cod_unidade_gestora
        and stg.cod_gestao is not distinct from ficha.cod_gestao
        and stg.nu_contrato = ficha.nu_contrato
        and ficha.tipo <> 'alteracoes'
    left join {{ ref('stg_valor_original_mantido') }} as mantido
        on stg.cod_unidade_gestora = mantido.cod_unidade_gestora
        and stg.cod_gestao is not distinct from mantido.cod_gestao
        and stg.nu_contrato = mantido.nu_contrato

),

com_valores as (

    select
        contratos.*,
        case when contratos.tipo_instrumento <> 'ata' then contratos.vl_original end as vl_original_contrato,
        case when contratos.tipo_instrumento <> 'ata' then contratos.vl_atual end as vl_atual_contrato,
        case when contratos.tipo_instrumento = 'ata' then contratos.vl_original end as vl_limite_ata,
        case
            when contratos.tipo_instrumento <> 'ata' then coalesce(contratos.vl_conta_conferido, contratos.vl_original)
        end as vl_conta,
        case
            when
                contratos.tipo_instrumento = 'ata'
                or contratos.fl_em_dobro
                or contratos.fl_mudou_unidade
                or contratos.fl_outro_numero
                or contratos.fl_juntou_cadastros
                or contratos.origem_valor not in ('original', 'assinatura')
                or contratos.fl_em_conferencia
                or contratos.fl_sem_final
                then null
            else contratos.vl_atual - coalesce(contratos.vl_conta_conferido, contratos.vl_original)
        end as vl_diferenca,
        case
            when contratos.tipo_instrumento = 'ata' then null
            when contratos.fl_inativo then 'inativo'
            when contratos.fl_repetido_outro_sistema then 'repetido'
            when contratos.fl_em_dobro then 'em_dobro'
            when contratos.fl_mudou_unidade then 'mudou_unidade'
            when contratos.fl_outro_numero then 'outro_numero'
            when contratos.fl_em_conferencia then 'em_conferencia'
            when contratos.fl_teste then 'teste'
            when contratos.fl_em_edicao then 'em_edicao'
            when contratos.fl_sem_execucao and not contratos.fl_sem_final then 'sem_execucao'
        end as motivo_fora,
        {{ slug('contratos.nu_contrato') }} as slug_numero,
        case
            when contratos.dt_inicio_periodo_novo is not null then contratos.dt_inicio_periodo_novo
            when contratos.origem_valor_cadeia is not null then contratos.dt_inicio_valor_cadeia
            else contratos.dt_inicio
        end as dt_inicio_prazo,
        case
            when contratos.dt_fim_periodo_novo is not null then contratos.dt_fim_periodo_novo
            when contratos.origem_valor_cadeia is not null then
                case
                    when contratos.fl_ficha_valor_cadeia then contratos.dt_fim_lido_valor_cadeia
                    else contratos.dt_fim_valor_cadeia
                end
            when contratos.fl_ficha_do_prazo then contratos.dt_fim_lido
            else contratos.dt_fim
        end as dt_fim_assinatura
    from contratos

),

com_prazo as (

    select
        com_valores.*,
        ramo.ramo,
        ramo.slug_ramo,
        ramo.origem_ramo,
        ramo.cod_classificacao,
        ramo.nm_classificacao,
        com_valores.sistema_origem = 'SIGEF'
        and com_valores.tipo_instrumento <> 'ata'
        and ramo.ramo <> 'Obras e construção' as fl_bens_servicos,
        case
            when
                com_valores.dt_fim_assinatura >= com_valores.dt_inicio_prazo
                and com_valores.dt_fim_assinatura <= com_valores.dt_inicio_prazo + interval '50 years'
                then {{ meses_do_prazo('com_valores.dt_inicio_prazo', 'com_valores.dt_fim_assinatura') }}
        end as qt_meses
    from com_valores
    inner join {{ ref('int_contratos_ramo') }} as ramo
        on com_valores.cod_unidade_gestora = ramo.cod_unidade_gestora
        and com_valores.nu_contrato = ramo.nu_contrato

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
    contratos.ramo,
    contratos.slug_ramo,
    contratos.origem_ramo,
    contratos.cod_classificacao,
    contratos.nm_classificacao,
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
    contratos.vl_diferenca,
    contratos.vl_conta,
    contratos.origem_valor,

    -- Datas
    contratos.dt_assinatura,
    contratos.ano_assinatura::integer as ano_assinatura,
    contratos.dt_inicio,
    contratos.dt_fim,
    contratos.dt_fim_atual,
    contratos.dt_inclusao,

    -- Outros registros do mesmo contrato
    contratos.cod_grupo,
    contratos.nu_contrato_seguinte,
    contratos.nu_contrato_principal,

    -- Marcações
    contratos.tipo_instrumento <> 'ata' and contratos.motivo_fora is null as fl_conta_no_total,
    contratos.motivo_fora,
    case
        when contratos.sistema_origem = 'SICOP' then contratos.dt_assinatura > corte.dt_carga_sicop
        else contratos.dt_assinatura > corte.dt_carga_sigef
    end as fl_depois_do_corte,
    contratos.fl_inativo,
    contratos.fl_repetido_outro_sistema,
    contratos.cod_unidade_gestora_sicop as cod_unidade_gestora_outro_sistema,
    contratos.nu_contrato_sicop as nu_contrato_outro_sistema,
    contratos.fl_em_dobro,
    contratos.fl_alteracao_unica,
    contratos.fl_em_conferencia as fl_valor_suspeito,
    coalesce(contratos.fl_reconferir, false) or contratos.fl_a_reconferir as fl_reconferir,
    coalesce(contratos.fl_em_edicao, false) as fl_em_edicao,
    coalesce(contratos.fl_sem_execucao, false) and not contratos.fl_sem_final as fl_sem_execucao,
    contratos.fl_aditivo_inconsistente,

    contratos.texto_busca,

    -- Lidas só pela versão anterior da API, para a troca não derrubar o site.
    -- Saem quando ela sair de produção.
    null::numeric as vl_atual_recente,
    null::text as nu_contrato_recente,

    -- Prazo na assinatura e equivalente a 12 meses (spec 058)
    contratos.fl_bens_servicos,
    case when contratos.qt_meses is not null then contratos.dt_fim_assinatura end as dt_fim_assinatura,
    round(contratos.qt_meses, 2) as qt_meses_assinatura,
    contratos.qt_meses is not null as fl_prazo_confirmado,
    case
        when contratos.fl_bens_servicos
            then {{ equivalente_12_meses('contratos.vl_conta', 'contratos.qt_meses', 'contratos.origem_valor') }}
    end as vl_equivalente,
    contratos.fl_prorrogado,
    case
        when contratos.tipo_instrumento <> 'ata'
            then coalesce(
                contratos.vl_cadeia,
                contratos.vl_assinatura_conferido,
                contratos.vl_original_mantido_carga,
                contratos.vl_original
            )
    end as vl_assinatura,

    -- Mudança de unidade gestora (spec 062)
    contratos.cod_unidade_destino_final as cod_unidade_gestora_destino,
    contratos.nu_contrato_destino_final as nu_contrato_destino,
    contratos.cod_unidade_origem_mudanca as cod_unidade_gestora_origem,
    contratos.nu_contrato_origem_mudanca as nu_contrato_origem,
    contratos.origem_valor_cadeia,

    -- Diferença omitida em cadastros reunidos e forma de contratação (spec 063)
    contratos.fl_juntou_cadastros,
    contratos.fl_recadastrado,
    contratos.dt_inicio_periodo_novo,
    contratos.dt_fim_periodo_novo,
    {{ forma_contratacao('contratos.nm_modalidade') }} as forma_contratacao,
    {{ slug(forma_contratacao('contratos.nm_modalidade')) }} as slug_forma_contratacao,

    -- Início efetivo do prazo na assinatura (spec 065)
    case when contratos.qt_meses is not null then contratos.dt_inicio_prazo end as dt_inicio_assinatura
from com_prazo as contratos
inner join {{ ref('int_orgaos') }} as orgaos
    on contratos.cod_unidade_gestora = orgaos.cod_unidade_gestora
cross join {{ ref('mart_corte') }} as corte
