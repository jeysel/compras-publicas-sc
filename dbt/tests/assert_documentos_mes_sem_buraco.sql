-- Mês faltante no meio do período carregado, ou mês incompleto que não é o último,
-- faria o ano parecer menor do que é (spec 055).

with meses as (

    select
        etapa,
        mes,
        fl_completo,
        lead(mes) over (partition by etapa order by mes) as mes_seguinte
    from {{ ref('mart_documentos_mes') }}

)

select *
from meses
where
    mes_seguinte is not null
    and (mes_seguinte <> (mes + interval '1 month')::date or not fl_completo)
