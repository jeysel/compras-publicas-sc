{{ config(
    indexes=[
        {'columns': ['cod_unidade_gestora', 'nu_contrato', 'ano'], 'unique': true},
        {'columns': ['ano_assinatura', 'ano']}
    ]
) }}

-- ─────────────────────────────────────────────────────────────────────────────
-- mart_contrato_parcela_ano.sql
-- Valor na assinatura distribuído pelos anos do prazo original (spec 065).
--
-- Conta do site (não é dado oficial):
--   parcela_ano = vl_conta * dias_no_ano / dias_totais
-- contando o primeiro e o último dia do prazo na assinatura (dt_inicio_assinatura
-- a dt_fim_assinatura). Prorrogações não entram. A sobra de arredondamento vai
-- para a última parcela, para a soma bater no centavo com vl_conta.
--
-- Entram apenas bens e serviços na soma, com prazo confirmado, contados pelo
-- valor original ou na assinatura, e com prazo original de até 10 anos e 1 mês.
-- ─────────────────────────────────────────────────────────────────────────────

with elegiveis as (

    select
        cod_unidade_gestora,
        nu_contrato,
        ano_assinatura,
        fl_depois_do_corte,
        vl_conta,
        dt_inicio_assinatura,
        dt_fim_assinatura,
        (dt_fim_assinatura - dt_inicio_assinatura) + 1 as qt_dias_total
    from {{ ref('mart_contrato') }}
    where
        fl_conta_no_total
        and fl_bens_servicos
        and fl_prazo_confirmado
        and origem_valor in ('original', 'assinatura')
        and vl_conta is not null
        and dt_inicio_assinatura is not null
        and dt_fim_assinatura is not null
        and dt_fim_assinatura >= dt_inicio_assinatura
        and dt_fim_assinatura <= (dt_inicio_assinatura + interval '10 years 1 month')::date

),

por_ano as (

    select
        elegiveis.cod_unidade_gestora,
        elegiveis.nu_contrato,
        elegiveis.ano_assinatura,
        elegiveis.fl_depois_do_corte,
        elegiveis.vl_conta,
        elegiveis.qt_dias_total,
        serie.ano::integer as ano,
        (
            least(elegiveis.dt_fim_assinatura, make_date(serie.ano::integer, 12, 31))
            - greatest(elegiveis.dt_inicio_assinatura, make_date(serie.ano::integer, 1, 1))
        ) + 1 as qt_dias_ano
    from elegiveis
    cross join lateral generate_series(
        extract(year from elegiveis.dt_inicio_assinatura)::integer,
        extract(year from elegiveis.dt_fim_assinatura)::integer
    ) as serie (ano)

),

calculado as (

    select
        cod_unidade_gestora,
        nu_contrato,
        ano_assinatura,
        fl_depois_do_corte,
        vl_conta,
        ano,
        qt_dias_ano,
        qt_dias_total,
        round(vl_conta * qt_dias_ano / qt_dias_total, 2) as vl_parcela_base,
        max(ano) over (partition by cod_unidade_gestora, nu_contrato) as ano_ultimo
    from por_ano

),

com_sobra as (

    select
        cod_unidade_gestora,
        nu_contrato,
        ano_assinatura,
        fl_depois_do_corte,
        ano,
        qt_dias_ano,
        qt_dias_total,
        case
            when ano = ano_ultimo
                then vl_parcela_base + (
                    vl_conta - sum(vl_parcela_base) over (partition by cod_unidade_gestora, nu_contrato)
                )
            else vl_parcela_base
        end as vl_parcela
    from calculado

)

select
    cod_unidade_gestora,
    nu_contrato,
    ano_assinatura,
    ano,
    qt_dias_ano::integer as qt_dias_ano,
    qt_dias_total::integer as qt_dias_total,
    vl_parcela::numeric(18, 2) as vl_parcela,
    fl_depois_do_corte
from com_sobra
