-- ─────────────────────────────────────────────────────────────────────────────
-- stg_renovacao_valor_total.sql
-- Lista versionada de renovações cadastradas com o valor somado de todo o
-- contrato (spec 064). Nunca é aplicada por regra automática: cada caso entra
-- somente após conferência da ficha/documento, contando apenas o valor e o
-- prazo do período novo.
-- ─────────────────────────────────────────────────────────────────────────────

{% set aceitas = adapter.get_relation(
    database=target.database, schema='control', identifier='conferencia_aceita'
) if execute else none %}

with todas as (

    select
        cod_unidade_gestora,
        cod_gestao,
        nu_contrato,
        nu_contrato_primeiro,
        vl_periodo_novo,
        dt_inicio_periodo,
        dt_fim_periodo,
        ds_prova,
        date '2026-12-29' as dt_conferencia
    from (
        values
            (
                '480091'::text,
                '48091'::text,
                '2026CT005491'::text,
                '2023CT003549'::text,
                12308824.89::numeric(18, 2),
                date '2026-07-10',
                date '2027-07-09',
                'Renovação de 29/06/2026 registrada na ficha de 2023CT003549 (R$ 12.308.824,89 para 10/07/2026 a 09/07/2027).'::text
            )
    ) as t (
        cod_unidade_gestora,
        cod_gestao,
        nu_contrato,
        nu_contrato_primeiro,
        vl_periodo_novo,
        dt_inicio_periodo,
        dt_fim_periodo,
        ds_prova
    )
    {% if aceitas is not none %}

    union all

    select
        cod_unidade_gestora::text,
        cod_gestao::text,
        nu_contrato::text,
        nu_contrato_relacionado::text as nu_contrato_primeiro,
        vl_conta::numeric(18, 2) as vl_periodo_novo,
        dt_inicio_periodo::date,
        dt_fim_periodo::date,
        texto::text as ds_prova,
        dt_conferencia::date
    from {{ aceitas }}
    where tipo = 'renovacao_valor_total'
    {% endif %}

)

select distinct on (cod_unidade_gestora, nu_contrato)
    cod_unidade_gestora,
    cod_gestao,
    nu_contrato,
    nu_contrato_primeiro,
    vl_periodo_novo,
    dt_inicio_periodo,
    dt_fim_periodo,
    ds_prova
from todas
order by cod_unidade_gestora asc, nu_contrato asc, dt_conferencia desc
