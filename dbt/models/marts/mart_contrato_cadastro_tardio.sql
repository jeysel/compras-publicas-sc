{{ config(
    materialized='table',
    indexes=[
        {'columns': ['cod_unidade_gestora', 'nu_contrato'], 'unique': true}
    ],
    post_hook="analyze {{ this }}"
) }}

-- ─────────────────────────────────────────────────────────────────────────────
-- mart_contrato_cadastro_tardio.sql
-- Contratos do SIGEF que entraram na base muito tempo depois da assinatura
-- (>= 540 dias) e apresentam sinal concreto de que o valor publicado pode já
-- incluir renovações ou corresponde a um período bem posterior à assinatura
-- (spec 062 R10b, passado ao dbt na spec 057 R55).
-- Exceções confirmadas por documento oficial ficam versionadas aqui e também
-- podem ser registradas em control.conferencia_aceita (tipo = 'excecao_cadastro_tardio').
-- ─────────────────────────────────────────────────────────────────────────────

{% set aceitas = adapter.get_relation(
    database=target.database, schema='control', identifier='conferencia_aceita'
) if execute else none %}

with exec_ano as (

    select
        cod_unidade_gestora,
        nu_contrato,
        max(greatest(coalesce(vl_pago, 0), coalesce(vl_empenhado_ano, 0))) as max_anual
    from {{ ref('mart_contrato_execucao_ano') }}
    group by cod_unidade_gestora, nu_contrato

),

ficha_alt as (

    select
        cod_unidade_gestora,
        nu_contrato,
        min(substring(item from '^([0-9]{4}-[0-9]{2}-[0-9]{2})')::date) as prim_dt_alt,
        bool_or(item like '%;Prazo;%') as tem_alt_prazo
    from {{ ref('stg_ficha_assinatura') }},
        lateral unnest(string_to_array(alteracoes, '|')) as item
    where alteracoes is not null and alteracoes <> ''
    group by cod_unidade_gestora, nu_contrato

),

excecoes_doc as (

    select
        cod_unidade_gestora::varchar as cod_unidade_gestora,
        nu_contrato::varchar as nu_contrato
    from (
        values
            -- Corrigidos por documento (spec 062)
            ('480091', '2018CT015466'),
            ('480091', '2019CT006066'),
            ('480091', '2020CT005379'),
            ('480091', '2020CT005391'),
            ('160020', '2022CT000713'),
            -- Confirmados por documento (spec 062)
            ('470001', '2023CT000346'),
            ('160099', '2024CT000635'),
            ('520002', '2017CT014356'),
            -- Cadeias com mesma data e mesmo documento cuja frase própria já explica o valor
            ('160020', '2022CT000544'),
            ('160020', '2022CT000712'),
            ('160020', '2022CT000743'),
            ('270021', '2023CT001028'),
            ('270033', '2022CT000336'),
            ('350091', '2024CT000214'),
            ('410009', '2020CT000596'),
            ('410070', '2024CT000963'),
            ('530001', '2019CT004478')
    ) as t (cod_unidade_gestora, nu_contrato)
    {% if aceitas is not none %}

    union

    select
        cod_unidade_gestora::varchar,
        nu_contrato::varchar
    from {{ aceitas }}
    where tipo = 'excecao_cadastro_tardio'
    {% endif %}

)

select
    c.cod_unidade_gestora,
    c.nu_contrato,
    c.dt_assinatura,
    c.dt_inicio,
    coalesce(c.dt_inicio > (c.dt_assinatura + interval '12 months')::date, false) as fl_vigencia_posterior_assinatura
from {{ ref('mart_contrato') }} as c
left join exec_ano as e
    on c.cod_unidade_gestora = e.cod_unidade_gestora
    and c.nu_contrato = e.nu_contrato
left join ficha_alt as fa
    on c.cod_unidade_gestora = fa.cod_unidade_gestora
    and c.nu_contrato = fa.nu_contrato
left join excecoes_doc as ex
    on c.cod_unidade_gestora = ex.cod_unidade_gestora
    and c.nu_contrato = ex.nu_contrato
where
    c.sistema_origem = 'SIGEF'
    and c.fl_conta_no_total
    and c.vl_original >= 1000000
    and (c.dt_inclusao - c.dt_assinatura) >= 540
    and (fa.prim_dt_alt is null or (fa.prim_dt_alt - c.dt_assinatura) >= 540)
    and not coalesce(c.fl_recadastrado, false)
    and coalesce(c.origem_valor_cadeia, '') in ('', 'renovacao_periodo_novo', 'primeiro_cadastro')
    and ex.nu_contrato is null
    and (
        (e.max_anual > 0 and c.vl_conta >= 1.8 * e.max_anual)
        or (
            c.qt_meses_assinatura > 13
            and not coalesce(fa.tem_alt_prazo, false)
            and not coalesce(c.fl_prorrogado, false)
        )
    )
