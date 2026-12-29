-- ─────────────────────────────────────────────────────────────────────────────
-- stg_valor_original_mantido.sql
-- Contratos em que a fonte trocou o valor original publicado em uma carga nova
-- e o valor anterior foi mantido até conferência na ficha oficial (spec 057,
-- R29 e R33). Lê de control.valor_original_historico quando a tabela existe.
-- ─────────────────────────────────────────────────────────────────────────────

{% set historico = adapter.get_relation(
    database=target.database, schema='control', identifier='valor_original_historico'
) if execute else none %}

{% if historico is not none %}
with ultimo as (

    select distinct on (cod_unidade_gestora, cod_gestao, nu_contrato)
        cod_unidade_gestora,
        cod_gestao,
        nu_contrato,
        vl_original_mantido,
        vl_original_novo as vl_original_publicado,
        status,
        dt_evento
    from {{ historico }}
    where status in ('pendente', 'resolvido', 'voltou_original')
    order by cod_unidade_gestora asc, cod_gestao asc, nu_contrato asc, id desc

)

select
    cod_unidade_gestora::varchar as cod_unidade_gestora,
    nullif(cod_gestao, '')::varchar as cod_gestao,
    nu_contrato::varchar as nu_contrato,
    vl_original_mantido::numeric(18, 2) as vl_original_mantido,
    vl_original_publicado::numeric(18, 2) as vl_original_publicado,
    dt_evento::date as dt_evento
from ultimo
where
    status = 'pendente'
    and vl_original_mantido is not null
{% else %}
select
    null::varchar as cod_unidade_gestora,
    null::varchar as cod_gestao,
    null::varchar as nu_contrato,
    null::numeric(18, 2) as vl_original_mantido,
    null::numeric(18, 2) as vl_original_publicado,
    null::date as dt_evento
where false
{% endif %}
