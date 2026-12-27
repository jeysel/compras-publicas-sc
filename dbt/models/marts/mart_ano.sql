{{ config(indexes=[{'columns': ['ano', 'tipo_instrumento'], 'unique': true}]) }}

-- ─────────────────────────────────────────────────────────────────────────────
-- mart_ano.sql
-- Contratos por ano e tipo (spec 051). As atas vêm em linhas próprias, com o
-- valor em vl_limite_ata e vl_original nulo: não entram na soma do ano.
-- ─────────────────────────────────────────────────────────────────────────────

with contratos as (

    {{ contratos_das_somas(
        "(contratos.fl_conta_no_total or (contratos.tipo_instrumento = 'ata' and not contratos.fl_inativo"
        ~ " and not contratos.fl_valor_suspeito))"
    ) }}

)

select
    ano_assinatura as ano,
    tipo_instrumento,
    count(*) as qt_contratos,
    sum(vl_original) as vl_original,
    sum(vl_limite_ata) as vl_limite_ata,
    count(*) filter (where fl_mesmo_periodo) as qt_mesmo_periodo,
    sum(vl_original) filter (where fl_mesmo_periodo) as vl_original_mesmo_periodo,
    fl_incompleto
from contratos
group by ano_assinatura, tipo_instrumento, fl_incompleto
