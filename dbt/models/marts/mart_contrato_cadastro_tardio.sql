{{ config(
    materialized='table',
    indexes=[
        {'columns': ['cod_unidade_gestora', 'nu_contrato'], 'unique': true}
    ],
    post_hook="analyze {{ this }}"
) }}

-- ─────────────────────────────────────────────────────────────────────────────
-- mart_contrato_cadastro_tardio.sql
-- Contratos do SIGEF com aviso de cadastro tardio (spec 062 R10b, passado ao
-- dbt na spec 057 R55):
--   1. Os 101 contratos conferidos na lista versionada de 28/12/2026;
--   2. Para contratos incluídos depois de 28/12/2026, a regra automática exige
--      sinal concreto e data da primeira alteração conhecida (ou ausência de
--      alteração registrada); sem a data da alteração, o caso não exibe aviso
--      no site e aparece no resumo da atualização para conferência.
-- Exceções confirmadas por documento oficial ficam versionadas aqui e também
-- podem ser registradas em control.conferencia_aceita (tipo = 'excecao_cadastro_tardio').
-- ─────────────────────────────────────────────────────────────────────────────

{% set aceitas = adapter.get_relation(
    database=target.database, schema='control', identifier='conferencia_aceita'
) if execute else none %}

with lista_versionada as (

    select
        cod_unidade_gestora::varchar as cod_unidade_gestora,
        nu_contrato::varchar as nu_contrato
    from (
        values
            ('150001', '2018CT015406'),
            ('150001', '2022CT000329'),
            ('160085', '2020CT004370'),
            ('160085', '2020CT005215'),
            ('160091', '2020CT001630'),
            ('160091', '2020CT001748'),
            ('160091', '2026CT008332'),
            ('160097', '2022CT000769'),
            ('160097', '2022CT000771'),
            ('160097', '2022CT000804'),
            ('160097', '2023CT000389'),
            ('160097', '2023CT000417'),
            ('160097', '2023CT001287'),
            ('160097', '2023CT001355'),
            ('160097', '2024CT000767'),
            ('160097', '2026CT000697'),
            ('160097', '2026CT001022'),
            ('160097', '2026CT001030'),
            ('160097', '2026CT001095'),
            ('160097', '2026CT001243'),
            ('160097', '2026CT001316'),
            ('160097', '2026CT001347'),
            ('270001', '2023CT001867'),
            ('270001', '2023CT005242'),
            ('270021', '2023CT002117'),
            ('270033', '2022CT000423'),
            ('280001', '2023CT003408'),
            ('330021', '2024CT000990'),
            ('330021', '2024CT001013'),
            ('350091', '2024CT000191'),
            ('350091', '2024CT008805'),
            ('410009', '2021CT001989'),
            ('440022', '2022CT000711'),
            ('450001', '2020CT000967'),
            ('450001', '2021CT000426'),
            ('450001', '2023CT001523'),
            ('450001', '2023CT001831'),
            ('450001', '2025CT000568'),
            ('450001', '2025CT000570'),
            ('450001', '2025CT000575'),
            ('450001', '2026CT000177'),
            ('450001', '2026CT000178'),
            ('450001', '2026CT000182'),
            ('450001', '2026CT000183'),
            ('450001', '2026CT000184'),
            ('450001', '2026CT000189'),
            ('450001', '2026CT000325'),
            ('450001', '2026CT000328'),
            ('450001', '2026CT000329'),
            ('450001', '2026CT000330'),
            ('450001', '2026CT000368'),
            ('450001', '2026CT000371'),
            ('450001', '2026CT000600'),
            ('450001', '2026CT000756'),
            ('450001', '2026CT000769'),
            ('450001', '2026CT008296'),
            ('450001', '2026CT008297'),
            ('480091', '2017CT014374'),
            ('480091', '2017CT014375'),
            ('480091', '2017CT014376'),
            ('480091', '2017CT014377'),
            ('480091', '2018CT015446'),
            ('480091', '2018CT015447'),
            ('480091', '2018CT015449'),
            ('480091', '2018CT015450'),
            ('480091', '2018CT015453'),
            ('480091', '2018CT015455'),
            ('480091', '2018CT015456'),
            ('480091', '2018CT015458'),
            ('480091', '2018CT015460'),
            ('480091', '2018CT015468'),
            ('480091', '2018CT015473'),
            ('480091', '2018CT015474'),
            ('480091', '2018CT015481'),
            ('480091', '2018CT015483'),
            ('480091', '2019CT006053'),
            ('480091', '2019CT006054'),
            ('480091', '2019CT006064'),
            ('480091', '2019CT006072'),
            ('480091', '2019CT006082'),
            ('480091', '2020CT005367'),
            ('480091', '2020CT005372'),
            ('480091', '2020CT005389'),
            ('480091', '2020CT005395'),
            ('480091', '2020CT005399'),
            ('480091', '2021CT005715'),
            ('480091', '2026CT005491'),
            ('520001', '2018CT008296'),
            ('520001', '2022CT000356'),
            ('520001', '2024CT000746'),
            ('520002', '2018CT014668'),
            ('520002', '2019CT003637'),
            ('520002', '2020CT002599'),
            ('520002', '2020CT003439'),
            ('530001', '2019CT005130'),
            ('530001', '2020CT000905'),
            ('530001', '2020CT004866'),
            ('530001', '2022CT002872'),
            ('540096', '2019CT002499'),
            ('540096', '2023CT005802'),
            ('540096', '2023CT005803')
    ) as v (cod_unidade_gestora, nu_contrato)

),

exec_ano as (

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

),

automaticos_novos as (

    select
        c.cod_unidade_gestora,
        c.nu_contrato
    from {{ ref('mart_contrato') }} as c
    left join exec_ano as e
        on c.cod_unidade_gestora = e.cod_unidade_gestora
        and c.nu_contrato = e.nu_contrato
    left join ficha_alt as fa
        on c.cod_unidade_gestora = fa.cod_unidade_gestora
        and c.nu_contrato = fa.nu_contrato
    left join {{ ref('stg_ficha_assinatura') }} as f
        on c.cod_unidade_gestora = f.cod_unidade_gestora
        and c.nu_contrato = f.nu_contrato
    where
        c.sistema_origem = 'SIGEF'
        and c.fl_conta_no_total
        and c.vl_original >= 1000000
        and c.dt_inclusao > date '2026-12-28'
        and (c.dt_inclusao - c.dt_assinatura) >= 540
        and (
            (fa.prim_dt_alt is not null and (fa.prim_dt_alt - c.dt_assinatura) >= 540)
            or (f.nu_contrato is null and c.vl_atual = c.vl_original)
        )
        and not coalesce(c.fl_recadastrado, false)
        and coalesce(c.origem_valor_cadeia, '') in ('', 'renovacao_periodo_novo', 'primeiro_cadastro')
        and (
            (e.max_anual > 0 and c.vl_conta >= 1.8 * e.max_anual)
            or (
                c.qt_meses_assinatura > 13
                and not coalesce(fa.tem_alt_prazo, false)
                and not coalesce(c.fl_prorrogado, false)
            )
        )

),

selecionados as (

    select cod_unidade_gestora, nu_contrato from lista_versionada
    union
    select cod_unidade_gestora, nu_contrato from automaticos_novos

)

select
    c.cod_unidade_gestora,
    c.nu_contrato,
    c.dt_assinatura,
    c.dt_inicio,
    coalesce(c.dt_inicio > (c.dt_assinatura + interval '12 months')::date, false) as fl_vigencia_posterior_assinatura
from selecionados as s
inner join {{ ref('mart_contrato') }} as c
    on s.cod_unidade_gestora = c.cod_unidade_gestora
    and s.nu_contrato = c.nu_contrato
left join excecoes_doc as ex
    on s.cod_unidade_gestora = ex.cod_unidade_gestora
    and s.nu_contrato = ex.nu_contrato
where
    c.fl_conta_no_total
    and ex.nu_contrato is null
