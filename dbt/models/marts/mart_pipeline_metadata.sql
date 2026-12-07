-- ─────────────────────────────────────────────────────────────────────────────
-- mart_pipeline_metadata.sql
-- Espelha a data/hora do último insert/carga registrada em
-- control.pipeline_metadata para dentro do schema marts, permitindo que a role
-- somente-leitura da API (compras_publicas_api, spec 022) leia a data real da
-- última atualização sem precisar de GRANT no schema control.
-- ─────────────────────────────────────────────────────────────────────────────

{% set meta_rel = adapter.get_relation(
    database=target.database,
    schema='control',
    identifier='pipeline_metadata'
) if execute else none %}

{% if meta_rel is not none %}

select
    max(atualizado_em)          as ultimo_insert_em,
    max(atualizado_em)::date    as dt_ultima_atualizacao
from {{ meta_rel }}

{% else %}

select
    cast(null as timestamp)     as ultimo_insert_em,
    cast(null as date)          as dt_ultima_atualizacao

{% endif %}
