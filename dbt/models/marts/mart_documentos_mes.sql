-- Meses carregados de empenho e de pagamento, e se o mês já tinha
-- terminado quando o arquivo foi baixado (spec 055).

select
    etapa,
    mes,
    (baixado_em at time zone 'America/Sao_Paulo')::date as dt_download,
    fl_completo,
    fl_reparado,
    qt_linhas,
    qt_com_contrato,
    dt_ultimo_documento
from {{ ref('stg_documentos_mes') }}
