{#- Contratos que entram nas somas por ano (spec 051): no ano do corte, só o que
    foi assinado até ele. fl_mesmo_periodo marca, em qualquer ano, o que foi
    assinado de 1º de janeiro até o dia e o mês do corte. -#}
{% macro contratos_das_somas(filtro='contratos.fl_conta_no_total') -%}
select
    contratos.*,
    contratos.ano_assinatura = corte.ano_corte as fl_incompleto,
    to_char(contratos.dt_assinatura, 'MMDD') <= to_char(corte.dt_corte, 'MMDD') as fl_mesmo_periodo
from {{ ref('mart_contrato') }} as contratos
cross join {{ ref('mart_corte') }} as corte
where
    {{ filtro }}
    and contratos.dt_assinatura <= corte.dt_corte
{%- endmacro %}
