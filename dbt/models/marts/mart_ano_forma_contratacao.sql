{{ config(indexes=[
    {'columns': ['ano', 'slug_forma_contratacao'], 'unique': true}
]) }}

-- ─────────────────────────────────────────────────────────────────────────────
-- mart_ano_forma_contratacao.sql
-- Contratos e valor por ano e grupo de forma de contratação (spec 063).
-- ─────────────────────────────────────────────────────────────────────────────

with contratos as (

    {{ contratos_das_somas() }}

)

select
    ano_assinatura as ano,
    forma_contratacao,
    slug_forma_contratacao,
    count(*) as qt_contratos,
    sum(vl_conta) as vl_original
from contratos
group by ano_assinatura, forma_contratacao, slug_forma_contratacao
