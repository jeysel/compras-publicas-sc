-- ─────────────────────────────────────────────────────────────────────────────
-- stg_documentos_mes.sql
-- Meses carregados de empenho e de pagamento (spec 055). Vazio
-- enquanto não houver carga.
-- ─────────────────────────────────────────────────────────────────────────────

{{ documentos_carregados('documentos_mes', {
    'etapa': 'varchar',
    'mes': 'date',
    'baixado_em': 'timestamptz',
    'fl_completo': 'boolean',
    'fl_reparado': 'boolean',
    'qt_linhas': 'bigint',
    'qt_com_contrato': 'bigint',
    'dt_ultimo_documento': 'date',
}) }}
