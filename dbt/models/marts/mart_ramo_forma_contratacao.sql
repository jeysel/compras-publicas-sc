{{ config(indexes=[
    {'columns': ['slug_ramo', 'ano', 'slug_forma_contratacao'], 'unique': true}
]) }}

-- ─────────────────────────────────────────────────────────────────────────────
-- mart_ramo_forma_contratacao.sql
-- Contratos e valor por ramo, ano e grupo de forma de contratação (spec 063).
-- ─────────────────────────────────────────────────────────────────────────────

with contratos as (

    {{ contratos_das_somas() }}

)

select
    slug_ramo,
    ano_assinatura as ano,
    forma_contratacao,
    slug_forma_contratacao,
    count(*) as qt_contratos,
    sum(vl_conta) as vl_original
from contratos
group by slug_ramo, ano_assinatura, forma_contratacao, slug_forma_contratacao
