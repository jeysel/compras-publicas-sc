{{ config(materialized='table', pre_hook="set local enable_nestloop = off") }}

-- ─────────────────────────────────────────────────────────────────────────────
-- int_contratos_recadastro.sql
-- Contratos recadastrados com outro número dentro da mesma unidade gestora e
-- gestão, sem novo período nem dinheiro novo (spec 064).
--
-- Chave de agrupamento:
--   (cod_unidade_gestora, cod_gestao, raiz_cnpj/id_contratado, documento
--    normalizado, dt_assinatura, dt_inicio)
--   com registros cadastrados em momentos diferentes (ano do número diferente
--   ou dt_inclusao com mais de 60 dias de distância).
--
-- Só classifica como 'recadastro' quando TODAS as condições valem:
--   1. Grupo de 2 ou 3 registros compatíveis no objeto (grupos maiores são
--      lotes/regionais/unidades).
--   2. Mesma data de fim original (dt_fim) em toda a cadeia — fim maior no
--      número novo indica renovação e fica fora desta regra.
--   3. Registros anteriores não receberam prorrogação além do fim original
--      (dt_fim_atual <= dt_fim).
--   4. Não são todos encerrados com valor final já ajustado por período.
--   5. O primeiro registro não exauriu >= 90% do valor na assinatura em
--      pagamentos antes da abertura do novo número.
--   6. Sobreposição de meses com pagamento <= 2 meses entre qualquer par.
--   7. Se algum registro não tem empenho nem pagamento, objeto, vigência
--      (original e atual) e valor na assinatura precisam ser idênticos.
--   8. Se ambos pagaram, o primeiro não continuou pagando após o fim do novo
--      quando o novo pagou por <= 2 meses.
--   9. Valor na assinatura do novo <= 115% do valor na assinatura/original do
--      primeiro (compatível com o primeiro cadastro ou seu saldo, sem incluir
--      renovações de anos seguintes).
--
-- Quando confirmado, conta o registro mais recente pelo valor na assinatura do
-- primeiro cadastro (já corrigido pela spec 058 e integrado a eventuais cadeias
-- da spec 062). Os anteriores saem da soma com motivo_fora = 'outro_numero'.
-- ─────────────────────────────────────────────────────────────────────────────

with mudanca_saida as (

    select distinct
        cod_unidade_origem,
        nu_contrato_origem
    from {{ ref('int_contratos_mudanca_unidade') }}
    where caso in ('repetido', 'cadeia_mesma_data')

),

mudanca_destino as (

    select distinct on (cod_unidade_destino_final, nu_contrato_destino_final)
        cod_unidade_destino_final,
        nu_contrato_destino_final,
        cod_unidade_valor,
        nu_contrato_valor,
        vl_cadeia
    from {{ ref('int_contratos_mudanca_unidade') }}
    where caso in ('repetido', 'cadeia_mesma_data')
    order by
        cod_unidade_destino_final asc,
        nu_contrato_destino_final asc,
        case when caso = 'cadeia_mesma_data' then 0 else 1 end asc

),

pagos_mes as materialized (

    select
        cod_ug_contrato as cod_unidade_gestora,
        nu_contrato,
        array_agg(distinct mes order by mes) as meses_pago,
        count(distinct mes) as qt_meses_pago,
        max(mes) as mes_ultimo_pago,
        sum(vl_documentos)::numeric(18, 2) as vl_pago
    from {{ ref('int_documentos_ligacao') }}
    where
        fl_ligado
        and etapa = 'pagamento'
        and vl_documentos > 0
    group by cod_ug_contrato, nu_contrato

),

emp_mes as materialized (

    select
        cod_ug_contrato as cod_unidade_gestora,
        nu_contrato,
        count(distinct mes) as qt_meses_emp
    from {{ ref('int_documentos_ligacao') }}
    where
        fl_ligado
        and etapa = 'empenho'
        and vl_documentos > 0
    group by cod_ug_contrato, nu_contrato

),

base as materialized (

    select
        stg.cod_unidade_gestora,
        coalesce(stg.cod_gestao, '') as cod_gestao_chave,
        stg.cod_gestao,
        stg.nu_contrato,
        left(stg.nu_contrato, 4)::integer as exercicio,
        coalesce(stg.raiz_cnpj, stg.id_contratado) as empresa_chave,
        {{ numero_do_grupo(numeros_do_texto('stg.nu_documento_legal'), 'stg.ano_assinatura') }} as numero_documento,
        coalesce(
            {{ ano_do_grupo(numeros_do_texto('stg.nu_documento_legal'), 'stg.ano_assinatura') }},
            ''
        ) as ano_documento,
        stg.dt_assinatura,
        stg.dt_inicio,
        stg.dt_fim,
        coalesce(stg.dt_fim_atual, stg.dt_fim) as dt_fim_atual_efetivo,
        stg.dt_inclusao,
        stg.ds_situacao,
        stg.vl_original,
        stg.vl_atual,
        coalesce(mud_dest.vl_cadeia, conferencia.vl_original_mantido, stg.vl_original) as vl_assinatura,
        coalesce(mud_dest.cod_unidade_valor, stg.cod_unidade_gestora) as cod_unidade_valor_base,
        coalesce(mud_dest.nu_contrato_valor, stg.nu_contrato) as nu_contrato_valor_base,
        left(regexp_replace(lower(coalesce(stg.ds_objeto, '')), '\s+', ' ', 'g'), 80) as obj_norm,
        lower(coalesce(stg.ds_objeto, '')) like '%dívida de exercício%'
            or lower(coalesce(stg.ds_objeto, '')) like '%divida de exercicio%' as fl_divida_exercicio,
        (
            select coalesce(array_agg(distinct tok), array[]::text[])
            from unnest(
                regexp_split_to_array(
                    regexp_replace(lower(coalesce(stg.ds_objeto, '')), '[^a-z0-9áéíóúâêôãõç]+', ' ', 'g'),
                    '\s+'
                )
            ) as tok
            where length(tok) > 3
        ) as obj_tokens,
        coalesce(pag.meses_pago, array[]::date[]) as meses_pago,
        coalesce(pag.qt_meses_pago, 0) as qt_meses_pago,
        pag.mes_ultimo_pago,
        coalesce(pag.vl_pago, 0::numeric) as vl_pago,
        coalesce(emp.qt_meses_emp, 0) as qt_meses_emp
    from {{ ref('stg_contratos') }} as stg
    left join {{ ref('int_contratos_repetidos') }} as repetidos
        on stg.cod_unidade_gestora = repetidos.cod_unidade_gestora
        and stg.nu_contrato = repetidos.nu_contrato
    left join {{ ref('int_conferencia_registro') }} as conferencia
        on stg.cod_unidade_gestora = conferencia.cod_unidade_gestora
        and stg.cod_gestao is not distinct from conferencia.cod_gestao
        and stg.nu_contrato = conferencia.nu_contrato
    left join mudanca_saida
        on stg.cod_unidade_gestora = mudanca_saida.cod_unidade_origem
        and stg.nu_contrato = mudanca_saida.nu_contrato_origem
    left join mudanca_destino as mud_dest
        on stg.cod_unidade_gestora = mud_dest.cod_unidade_destino_final
        and stg.nu_contrato = mud_dest.nu_contrato_destino_final
    left join pagos_mes as pag
        on stg.cod_unidade_gestora = pag.cod_unidade_gestora
        and stg.nu_contrato = pag.nu_contrato
    left join emp_mes as emp
        on stg.cod_unidade_gestora = emp.cod_unidade_gestora
        and stg.nu_contrato = emp.nu_contrato
    where
        stg.sistema_origem = 'SIGEF'
        and stg.tipo_instrumento <> 'ata'
        and stg.dt_assinatura is not null
        and stg.dt_inicio is not null
        and not coalesce(stg.fl_inativo, false)
        and not coalesce(stg.fl_em_edicao, false)
        and not coalesce(stg.fl_sem_execucao, false)
        and not coalesce(stg.fl_teste, false)
        and repetidos.nu_contrato is null
        and mudanca_saida.nu_contrato_origem is null
        and coalesce(conferencia.tipo, '') <> 'em_dobro'
        and not (
            coalesce(stg.fl_valor_suspeito, false)
            and not coalesce(
                conferencia.tipo in ('original', 'original_sem_final', 'final', 'assinatura_sem_final'),
                false
            )
        )

),

grupos_candidatos as (

    select
        cod_unidade_gestora,
        cod_gestao_chave,
        empresa_chave,
        numero_documento,
        ano_documento,
        dt_assinatura,
        dt_inicio
    from base
    where
        numero_documento is not null
        and empresa_chave is not null
    group by
        cod_unidade_gestora,
        cod_gestao_chave,
        empresa_chave,
        numero_documento,
        ano_documento,
        dt_assinatura,
        dt_inicio
    having
        count(*) between 2 and 3
        and (
            count(distinct exercicio) > 1
            or (max(dt_inclusao) - min(dt_inclusao)) > 60
        )

),

membros_brutos as (

    select
        b.*,
        row_number() over (
            partition by
                b.cod_unidade_gestora,
                b.cod_gestao_chave,
                b.empresa_chave,
                b.numero_documento,
                b.ano_documento,
                b.dt_assinatura,
                b.dt_inicio
            order by
                b.exercicio asc,
                b.dt_inclusao asc nulls first,
                b.nu_contrato asc
        ) as ord_bruto
    from base as b
    inner join grupos_candidatos as g
        on b.cod_unidade_gestora = g.cod_unidade_gestora
        and b.cod_gestao_chave = g.cod_gestao_chave
        and b.empresa_chave = g.empresa_chave
        and b.numero_documento = g.numero_documento
        and b.ano_documento = g.ano_documento
        and b.dt_assinatura = g.dt_assinatura
        and b.dt_inicio = g.dt_inicio

),

membros_compativeis as (

    select
        m.*,
        row_number() over (
            partition by
                m.cod_unidade_gestora,
                m.cod_gestao_chave,
                m.empresa_chave,
                m.numero_documento,
                m.ano_documento,
                m.dt_assinatura,
                m.dt_inicio
            order by
                m.exercicio asc,
                m.dt_inclusao asc nulls first,
                m.nu_contrato asc
        ) as ord,
        count(*) over (
            partition by
                m.cod_unidade_gestora,
                m.cod_gestao_chave,
                m.empresa_chave,
                m.numero_documento,
                m.ano_documento,
                m.dt_assinatura,
                m.dt_inicio
        ) as qt_membros
    from membros_brutos as m
    inner join membros_brutos as p
        on m.cod_unidade_gestora = p.cod_unidade_gestora
        and m.cod_gestao_chave = p.cod_gestao_chave
        and m.empresa_chave = p.empresa_chave
        and m.numero_documento = p.numero_documento
        and m.ano_documento = p.ano_documento
        and m.dt_assinatura = p.dt_assinatura
        and m.dt_inicio = p.dt_inicio
        and p.ord_bruto = 1
    where
        m.fl_divida_exercicio = p.fl_divida_exercicio
        and (
            coalesce(array_length(m.obj_tokens, 1), 0) = 0
            or coalesce(array_length(p.obj_tokens, 1), 0) = 0
            or (
                select count(*)::numeric
                from unnest(m.obj_tokens) as t
                where t = any(p.obj_tokens)
            ) / least(array_length(m.obj_tokens, 1), array_length(p.obj_tokens, 1))::numeric >= 0.35
        )

),

sobreposicao_grupo as (

    select
        a.cod_unidade_gestora,
        a.cod_gestao_chave,
        a.empresa_chave,
        a.numero_documento,
        a.ano_documento,
        a.dt_assinatura,
        a.dt_inicio,
        max(
            (
                select count(*)
                from unnest(a.meses_pago) as m
                where m = any(b.meses_pago)
            )
        ) as max_meses_juntos
    from membros_compativeis as a
    inner join membros_compativeis as b
        on a.cod_unidade_gestora = b.cod_unidade_gestora
        and a.cod_gestao_chave = b.cod_gestao_chave
        and a.empresa_chave = b.empresa_chave
        and a.numero_documento = b.numero_documento
        and a.ano_documento = b.ano_documento
        and a.dt_assinatura = b.dt_assinatura
        and a.dt_inicio = b.dt_inicio
        and a.ord < b.ord
    where a.qt_membros >= 2
    group by
        a.cod_unidade_gestora,
        a.cod_gestao_chave,
        a.empresa_chave,
        a.numero_documento,
        a.ano_documento,
        a.dt_assinatura,
        a.dt_inicio

),

resumo_grupo as (

    select
        m.cod_unidade_gestora,
        m.cod_gestao_chave,
        m.empresa_chave,
        m.numero_documento,
        m.ano_documento,
        m.dt_assinatura,
        m.dt_inicio,
        count(*) as qt_membros,
        min(m.dt_fim) as min_dt_fim,
        max(m.dt_fim) as max_dt_fim,
        bool_and(m.dt_fim is not null) as fl_todos_tem_fim,
        bool_and(
            m.ord = m.qt_membros
            or m.dt_fim_atual_efetivo <= m.dt_fim
        ) as fl_antigos_sem_prorrogacao,
        bool_and(
            m.ds_situacao = 'Encerrado'
            and m.vl_original > 0
            and m.vl_atual < 0.99 * m.vl_original
        ) as fl_todos_encerrados_final,
        bool_or(m.vl_pago = 0 and m.qt_meses_emp = 0) as fl_tem_sem_execucao,
        count(distinct m.dt_fim_atual_efetivo) = 1 as fl_mesmo_fim_atual,
        count(distinct m.obj_norm) = 1 as fl_mesmo_obj_exato,
        (max(m.vl_assinatura) - min(m.vl_assinatura)) < 0.01 as fl_mesmo_valor_exato,
        max(case when m.ord = 1 then m.nu_contrato end) as nu_contrato_primeiro,
        max(case when m.ord = 1 then m.cod_unidade_valor_base end) as cod_unidade_valor,
        max(case when m.ord = 1 then m.nu_contrato_valor_base end) as nu_contrato_valor,
        max(case when m.ord = 1 then m.vl_assinatura end) as vl_assinatura_primeiro,
        max(case when m.ord = 1 then m.vl_original end) as vl_original_primeiro,
        max(case when m.ord = 1 then m.vl_pago end) as vl_pago_primeiro,
        max(case when m.ord = 1 then m.mes_ultimo_pago end) as mes_ultimo_pago_primeiro,
        max(case when m.ord = m.qt_membros then m.nu_contrato end) as nu_contrato_destino_final,
        max(case when m.ord = m.qt_membros then m.vl_assinatura end) as vl_assinatura_ultimo,
        max(case when m.ord = m.qt_membros then m.mes_ultimo_pago end) as mes_ultimo_pago_ultimo,
        max(case when m.ord = m.qt_membros then m.qt_meses_pago end) as qt_meses_pago_ultimo,
        coalesce(ov.max_meses_juntos, 0) as max_meses_juntos
    from membros_compativeis as m
    left join sobreposicao_grupo as ov
        on m.cod_unidade_gestora = ov.cod_unidade_gestora
        and m.cod_gestao_chave = ov.cod_gestao_chave
        and m.empresa_chave = ov.empresa_chave
        and m.numero_documento = ov.numero_documento
        and m.ano_documento = ov.ano_documento
        and m.dt_assinatura = ov.dt_assinatura
        and m.dt_inicio = ov.dt_inicio
    where m.qt_membros >= 2
    group by
        m.cod_unidade_gestora,
        m.cod_gestao_chave,
        m.empresa_chave,
        m.numero_documento,
        m.ano_documento,
        m.dt_assinatura,
        m.dt_inicio,
        ov.max_meses_juntos

),

confirmados as (

    select *
    from resumo_grupo
    where
        fl_todos_tem_fim
        and min_dt_fim = max_dt_fim
        -- Prazo original acima de 5 anos fica fora da regra automática (spec 064):
        -- em contratos de 10 ou 30 anos, o fim igual não prova recadastro.
        and min_dt_fim <= dt_inicio + interval '5 years'
        and fl_antigos_sem_prorrogacao
        and not fl_todos_encerrados_final
        and max_meses_juntos <= 2
        and (
            vl_assinatura_primeiro <= 0
            or vl_pago_primeiro < 0.90 * vl_assinatura_primeiro
        )
        and (
            not fl_tem_sem_execucao
            or (fl_mesmo_valor_exato and fl_mesmo_fim_atual and fl_mesmo_obj_exato)
        )
        and not (
            mes_ultimo_pago_primeiro is not null
            and mes_ultimo_pago_ultimo is not null
            and mes_ultimo_pago_primeiro > mes_ultimo_pago_ultimo
            and qt_meses_pago_ultimo <= 2
        )
        and greatest(vl_assinatura_primeiro, vl_original_primeiro) > 0
        and vl_assinatura_ultimo <= 1.15 * greatest(vl_assinatura_primeiro, vl_original_primeiro)

),

-- Lista versionada de recadastros conferidos cujo número novo mudou dentro do
-- primeiro ano e depois recebeu o valor acumulado no original publicado (spec 064).
conferidos_recadastro as (

    select
        lista.cod_unidade_gestora,
        lista.cod_gestao,
        lista.nu_contrato_origem,
        lista.nu_contrato_destino_final,
        lista.nu_contrato_origem as nu_contrato_primeiro,
        lista.cod_unidade_gestora as cod_unidade_valor,
        lista.nu_contrato_origem as nu_contrato_valor,
        lista.vl_recadastro,
        'primeiro_cadastro'::text as origem_valor_recadastro,
        'recadastro'::text as caso
    from (
        values
            -- 134/SAP/2020: 2021CT001332 pagou a partir de mar/2021 (8 meses antes da
            -- renovação de 11/11/2021); 2020CT004883 pagou 1 mês e registra o 1º ano.
            ('540096'::text, '54096'::text, '2020CT004883'::text, '2021CT001332'::text, 50355570.41::numeric(18, 2)),
            -- 127/SAP/2020: 2021CT001308 pagou a partir de mar/2021 (8 meses antes da
            -- renovação de 11/11/2021); 2020CT005001 pagou 1 mês e registra o 1º ano.
            ('540096'::text, '54096'::text, '2020CT005001'::text, '2021CT001308'::text, 17652256.37::numeric(18, 2))
    ) as lista (
        cod_unidade_gestora,
        cod_gestao,
        nu_contrato_origem,
        nu_contrato_destino_final,
        vl_recadastro
    )
    where
        exists (
            select 1
            from {{ ref('stg_contratos') }} as orig
            where
                orig.cod_unidade_gestora = lista.cod_unidade_gestora
                and orig.nu_contrato = lista.nu_contrato_origem
        )
        and exists (
            select 1
            from {{ ref('stg_contratos') }} as dest
            where
                dest.cod_unidade_gestora = lista.cod_unidade_gestora
                and dest.nu_contrato = lista.nu_contrato_destino_final
        )

)

select
    m.cod_unidade_gestora,
    m.cod_gestao,
    m.nu_contrato as nu_contrato_origem,
    c.nu_contrato_destino_final,
    c.nu_contrato_primeiro,
    c.cod_unidade_valor,
    c.nu_contrato_valor,
    c.vl_assinatura_primeiro as vl_recadastro,
    'primeiro_cadastro'::text as origem_valor_recadastro,
    'recadastro'::text as caso
from membros_compativeis as m
inner join confirmados as c
    on m.cod_unidade_gestora = c.cod_unidade_gestora
    and m.cod_gestao_chave = c.cod_gestao_chave
    and m.empresa_chave = c.empresa_chave
    and m.numero_documento = c.numero_documento
    and m.ano_documento = c.ano_documento
    and m.dt_assinatura = c.dt_assinatura
    and m.dt_inicio = c.dt_inicio
where
    m.ord < m.qt_membros
    and not exists (
        select 1
        from conferidos_recadastro as cr
        where
            cr.cod_unidade_gestora = m.cod_unidade_gestora
            and cr.nu_contrato_origem = m.nu_contrato
    )

union all

select * from conferidos_recadastro
