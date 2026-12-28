-- ─────────────────────────────────────────────────────────────────────────────
-- mart_documentos_cobertura.sql
-- Quanto dos empenhos e pagamentos com número de contrato foi ligado à base, por
-- etapa, ano, sistema e regra (spec 055). Serve de conferência: o valor
-- empenhado é o de cada ano e não deve ser somado entre anos.
-- ─────────────────────────────────────────────────────────────────────────────

select
    ligacao.etapa,
    ligacao.ano,
    ligacao.sistema_origem,
    ligacao.regra,
    ligacao.fl_ligado,
    contratos.nu_contrato is not null as fl_no_site,
    sum(ligacao.qt_linhas) as qt_linhas,
    sum(ligacao.vl_documentos) as vl_documentos
from {{ ref('int_documentos_ligacao') }} as ligacao
left join {{ ref('mart_contrato') }} as contratos
    on ligacao.cod_ug_contrato = contratos.cod_unidade_gestora
    and ligacao.nu_contrato = contratos.nu_contrato
group by
    ligacao.etapa, ligacao.ano, ligacao.sistema_origem, ligacao.regra, ligacao.fl_ligado,
    contratos.nu_contrato is not null
