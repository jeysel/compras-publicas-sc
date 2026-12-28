-- ─────────────────────────────────────────────────────────────────────────────
-- stg_documentos_contrato.sql
-- Empenhos e pagamentos com número de contrato, já somados na carga por mês,
-- unidades gestoras, contrato e tipo de documento (spec 055). Valores com o sinal
-- da fonte: anulação e estorno vêm negativos.
-- Vazio enquanto não houver carga.
-- ─────────────────────────────────────────────────────────────────────────────

{{ documentos_carregados('documentos_contrato', {
    'etapa': 'varchar',
    'mes': 'date',
    'cod_ug_documento': 'varchar',
    'cod_ug_empenho': 'varchar',
    'nu_contrato': 'varchar',
    'sistema_origem': 'varchar',
    'fl_dois_numeros': 'boolean',
    'tipo_documento': 'varchar',
    'fl_credor_ug_documento': 'boolean',
    'fl_credor_ug_empenho': 'boolean',
    'cod_ug_obra': 'varchar',
    'vl_documentos': 'numeric(18, 2)',
    'qt_linhas': 'bigint',
}) }}
