{{ config(indexes=[
    {'columns': ['cod_unidade_gestora', 'ano'], 'unique': true},
    {'columns': ['ano', 'vl_original']}
]) }}

-- ─────────────────────────────────────────────────────────────────────────────
-- mart_orgao_ano.sql
-- Totais de cada órgão por ano, com a mediana e o maior contrato (spec 051).
-- ─────────────────────────────────────────────────────────────────────────────

with contratos as (

    {{ contratos_das_somas() }}

),

totais as (

    select
        cod_unidade_gestora,
        ano_assinatura as ano,
        fl_incompleto,
        count(*) as qt_contratos,
        sum(vl_conta) as vl_original,
        round((percentile_cont(0.5) within group (order by vl_conta))::numeric, 2) as vl_mediana,
        count(*) filter (where fl_mesmo_periodo) as qt_mesmo_periodo,
        coalesce(sum(vl_conta) filter (where fl_mesmo_periodo), 0) as vl_original_mesmo_periodo
    from contratos
    group by cod_unidade_gestora, ano_assinatura, fl_incompleto

),

bens_servicos as (

    select
        cod_unidade_gestora,
        ano_assinatura as ano,
        count(*) filter (where fl_bens_servicos) as qt_bens_servicos,
        coalesce(sum(vl_conta) filter (where fl_bens_servicos), 0) as vl_bens_servicos,
        coalesce(sum(vl_equivalente), 0) as vl_equivalente,
        count(*) filter (where fl_bens_servicos and not fl_prazo_confirmado) as qt_prazo_nao_confirmado
    from contratos
    group by cod_unidade_gestora, ano_assinatura

),

maiores as (

    select distinct on (cod_unidade_gestora, ano_assinatura)
        cod_unidade_gestora,
        ano_assinatura as ano,
        nu_contrato as nu_maior_contrato,
        slug_contrato as slug_maior_contrato,
        vl_conta as vl_maior_contrato
    from contratos
    order by cod_unidade_gestora asc, ano_assinatura asc, vl_conta desc nulls last, nu_contrato asc

)

select
    totais.*,
    maiores.nu_maior_contrato,
    maiores.slug_maior_contrato,
    maiores.vl_maior_contrato,
    -- Bens e serviços (spec 058)
    bens_servicos.qt_bens_servicos,
    bens_servicos.vl_bens_servicos,
    bens_servicos.vl_equivalente,
    bens_servicos.qt_prazo_nao_confirmado
from totais
inner join maiores
    on totais.cod_unidade_gestora = maiores.cod_unidade_gestora
    and totais.ano = maiores.ano
inner join bens_servicos
    on totais.cod_unidade_gestora = bens_servicos.cod_unidade_gestora
    and totais.ano = bens_servicos.ano
