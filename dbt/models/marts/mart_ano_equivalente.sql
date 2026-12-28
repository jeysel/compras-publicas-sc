{{ config(indexes=[{'columns': ['ano'], 'unique': true}]) }}

-- ─────────────────────────────────────────────────────────────────────────────
-- mart_ano_equivalente.sql
-- Bens e serviços de cada ano: o total assinado, o equivalente a 12 meses e quanto vem
-- de contratos com prazo confirmado acima de 13 meses (spec 058). É conta do site, não
-- dado oficial. Obras e atas ficam fora. Os mesmos contratos das somas de mart_ano.
-- No ano incompleto, a comparação é com as colunas _mesmo_periodo do ano anterior.
-- ─────────────────────────────────────────────────────────────────────────────

with contratos as (

    {{ contratos_das_somas('contratos.fl_conta_no_total and contratos.fl_bens_servicos') }}

)

select
    ano_assinatura as ano,
    fl_incompleto,
    count(*) as qt_contratos,
    sum(vl_conta) as vl_assinado,
    sum(vl_equivalente) as vl_equivalente,
    count(*) filter (where qt_meses_assinatura > {{ var('prazo_longo_meses') }}) as qt_prazo_longo,
    coalesce(
        sum(vl_conta) filter (where qt_meses_assinatura > {{ var('prazo_longo_meses') }}), 0
    ) as vl_prazo_longo,
    count(*) filter (where not fl_prazo_confirmado) as qt_prazo_nao_confirmado,
    count(*) filter (where fl_mesmo_periodo) as qt_mesmo_periodo,
    coalesce(sum(vl_conta) filter (where fl_mesmo_periodo), 0) as vl_assinado_mesmo_periodo,
    coalesce(sum(vl_equivalente) filter (where fl_mesmo_periodo), 0) as vl_equivalente_mesmo_periodo
from contratos
group by ano_assinatura, fl_incompleto
