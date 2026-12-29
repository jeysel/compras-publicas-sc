{{ config(indexes=[
    {'columns': ['slug_ramo', 'ano'], 'unique': true},
    {'columns': ['ano', 'vl_original']}
]) }}

-- ─────────────────────────────────────────────────────────────────────────────
-- mart_ramo_ano.sql
-- Totais de cada ramo por ano, com mediana, mesmo período e maior contrato
-- (spec 063).
-- ─────────────────────────────────────────────────────────────────────────────

with contratos as (

    {{ contratos_das_somas() }}

),

totais as (

    select
        ramo,
        slug_ramo,
        ano_assinatura as ano,
        fl_incompleto,
        count(*) as qt_contratos,
        sum(vl_conta) as vl_original,
        round((percentile_cont(0.5) within group (order by vl_conta))::numeric, 2) as vl_mediana,
        count(*) filter (where fl_mesmo_periodo) as qt_mesmo_periodo,
        coalesce(sum(vl_conta) filter (where fl_mesmo_periodo), 0) as vl_original_mesmo_periodo
    from contratos
    group by ramo, slug_ramo, ano_assinatura, fl_incompleto

),

bens_servicos as (

    select
        slug_ramo,
        ano_assinatura as ano,
        count(*) filter (where fl_bens_servicos) as qt_bens_servicos,
        coalesce(sum(vl_conta) filter (where fl_bens_servicos), 0) as vl_bens_servicos,
        coalesce(sum(vl_equivalente), 0) as vl_equivalente,
        count(*) filter (where fl_bens_servicos and not fl_prazo_confirmado) as qt_prazo_nao_confirmado
    from contratos
    group by slug_ramo, ano_assinatura

),

maiores as (

    select distinct on (slug_ramo, ano_assinatura)
        slug_ramo,
        ano_assinatura as ano,
        nu_contrato as nu_maior_contrato,
        slug_orgao as slug_orgao_maior_contrato,
        slug_contrato as slug_maior_contrato,
        vl_conta as vl_maior_contrato
    from contratos
    order by slug_ramo asc, ano_assinatura asc, vl_conta desc nulls last, nu_contrato asc

)

select
    totais.ramo,
    totais.slug_ramo,
    totais.ano,
    totais.fl_incompleto,
    totais.qt_contratos,
    totais.vl_original,
    totais.vl_mediana,
    totais.qt_mesmo_periodo,
    totais.vl_original_mesmo_periodo,
    maiores.nu_maior_contrato,
    maiores.slug_orgao_maior_contrato,
    maiores.slug_maior_contrato,
    maiores.vl_maior_contrato,
    bens_servicos.qt_bens_servicos,
    bens_servicos.vl_bens_servicos,
    bens_servicos.vl_equivalente,
    bens_servicos.qt_prazo_nao_confirmado
from totais
inner join maiores
    on totais.slug_ramo = maiores.slug_ramo
    and totais.ano = maiores.ano
inner join bens_servicos
    on totais.slug_ramo = bens_servicos.slug_ramo
    and totais.ano = bens_servicos.ano
