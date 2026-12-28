-- ─────────────────────────────────────────────────────────────────────────────
-- mart_documentos_corte.sql
-- Período coberto pelos pagamentos (spec 055): uma linha, ou nenhuma enquanto não
-- houver carga. Em mês incompleto, vale a data do último documento do arquivo.
-- ─────────────────────────────────────────────────────────────────────────────

select
    min(mes) as mes_pago_inicio,
    max(
        case
            when fl_completo then (mes + interval '1 month' - interval '1 day')::date
            else coalesce(dt_ultimo_documento, mes)
        end
    ) as dt_pago_ate
from {{ ref('mart_documentos_mes') }}
where etapa = 'pagamento'
having count(*) > 0
