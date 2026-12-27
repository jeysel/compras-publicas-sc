{{ config(materialized='table') }}

-- ─────────────────────────────────────────────────────────────────────────────
-- int_orgaos.sql
-- Um nome por unidade gestora (spec 051): o mais recente, sem espaço sobrando e
-- com a sigla em coluna própria. O endereço (slug) vem do nome; se dois órgãos
-- ficarem com o mesmo, todos os que repetem levam o código no fim.
-- ─────────────────────────────────────────────────────────────────────────────

{% set padrao_sigla = '\s*(?:\(([A-Z][A-Za-z/-]+)\)|[-–]\s*([A-Z]{2,}))$' %}

with nomes as (

    select
        cod_unidade_gestora,
        trim(regexp_replace(nm_unidade_gestora, '\s+', ' ', 'g')) as nome_publicado,
        max(coalesce(dt_inclusao, dt_assinatura)) as dt_uso
    from {{ ref('stg_contratos') }}
    group by cod_unidade_gestora, trim(regexp_replace(nm_unidade_gestora, '\s+', ' ', 'g'))

),

separados as (

    select
        cod_unidade_gestora,
        dt_uso,
        nome_publicado,
        regexp_replace(nome_publicado, '{{ padrao_sigla }}', '') as nm_orgao,
        coalesce(
            substring(nome_publicado from '\(([A-Z][A-Za-z/-]+)\)$'),
            substring(nome_publicado from '^[^–-]*[a-z] ?[-–]\s*([A-Z]{2,})$')
        ) as sigla
    from nomes

),

escolhidos as (

    select distinct on (cod_unidade_gestora)
        cod_unidade_gestora,
        case when sigla is null then nome_publicado else nm_orgao end as nm_orgao,
        sigla
    from separados
    order by cod_unidade_gestora asc, dt_uso desc, nome_publicado asc

),

-- A sigla pode ter saído do nome em uso; vale a de outra grafia do mesmo nome
com_sigla as (

    select
        escolhidos.cod_unidade_gestora,
        escolhidos.nm_orgao,
        coalesce(escolhidos.sigla, max(separados.sigla)) as sigla_orgao
    from escolhidos
    left join separados
        on escolhidos.cod_unidade_gestora = separados.cod_unidade_gestora
        and escolhidos.nm_orgao = separados.nm_orgao
    group by escolhidos.cod_unidade_gestora, escolhidos.nm_orgao, escolhidos.sigla

)

select
    cod_unidade_gestora,
    nm_orgao,
    sigla_orgao,
    {{ slug('nm_orgao') }}
    || case
        when count(*) over (partition by {{ slug('nm_orgao') }}) > 1 then '-' || cod_unidade_gestora
        else ''
    end as slug_orgao
from com_sigla
