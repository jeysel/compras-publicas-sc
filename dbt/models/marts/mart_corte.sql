-- ─────────────────────────────────────────────────────────────────────────────
-- mart_corte.sql
-- Até que dia os dados vão, por sistema de origem (specs 051 e 057 R48-R51).
-- Uma linha. A data de cada sistema é a do download da última carga que trouxe
-- registros dele (control.pipeline_metadata); sem esse registro, a assinatura
-- mais recente. Cada sistema conta até a própria data (R49).
-- Virada de ano (R50/R51): a página inicial muda de ano quando os dois sistemas
-- têm dados do ano novo ou, a partir de 1º de abril, com o sistema que já tem.
-- ─────────────────────────────────────────────────────────────────────────────

{% set metadados = adapter.get_relation(
    database=target.database, schema='control', identifier='pipeline_metadata'
) if execute else none %}

with assinaturas as (

    select
        max(dt_assinatura) filter (where sistema_origem = 'SIGEF') as dt_sigef,
        max(dt_assinatura) filter (where sistema_origem = 'SICOP') as dt_sicop
    from {{ ref('stg_contratos') }}

),

cargas as (

    {% if metadados is not none %}
    select
        max(valor) filter (where chave = 'carga_sigef')::date as dt_sigef,
        max(valor) filter (where chave = 'carga_sicop')::date as dt_sicop
    from {{ metadados }}
    {% else %}
    select
        null::date as dt_sigef,
        null::date as dt_sicop
    {% endif %}

),

datas as (

    select
        coalesce(cargas.dt_sigef, assinaturas.dt_sigef) as dt_carga_sigef,
        coalesce(cargas.dt_sicop, assinaturas.dt_sicop) as dt_carga_sicop
    from cargas
    cross join assinaturas

),

calculado as (

    select
        dt_carga_sigef,
        dt_carga_sicop,
        least(dt_carga_sigef, dt_carga_sicop) as dt_corte,
        case
            when extract(year from dt_carga_sigef)::integer = extract(year from dt_carga_sicop)::integer
                then extract(year from dt_carga_sigef)::integer
            when greatest(dt_carga_sigef, dt_carga_sicop)
                >= make_date(extract(year from greatest(dt_carga_sigef, dt_carga_sicop))::integer, 4, 1)
                then extract(year from greatest(dt_carga_sigef, dt_carga_sicop))::integer
            else extract(year from least(dt_carga_sigef, dt_carga_sicop))::integer
        end as ano_corte
    from datas

)

select
    dt_carga_sigef,
    dt_carga_sicop,
    dt_corte,
    ano_corte,
    (dt_corte - interval '1 year')::date as dt_corte_ano_anterior,
    extract(year from dt_carga_sigef)::integer < ano_corte
    or extract(year from dt_carga_sicop)::integer < ano_corte as fl_sistema_sem_ano_corte
from calculado
