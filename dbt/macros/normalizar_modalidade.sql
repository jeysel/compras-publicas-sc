{% macro normalizar_modalidade(column_name) -%}
case
    when {{ column_name }} in (
        'Pregão Eletrônico - Lei 10.520',
        'Pregão Eletrônico Lei 14.133'
    ) then 'Pregão Eletrônico - Leis 10.520/2002 e 14.133/2021'
    when {{ column_name }} in (
        'Pregão Presencial - Lei 10.520',
        'Pregão Presencial - Lei 14.133'
    ) then 'Pregão Presencial - Leis 10.520/2002 e 14.133/2021'
    when {{ column_name }} in (
        'Dispensa de Licitação - Lei 8.666',
        'Dispensa de Licitação - Lei 14.133'
    ) then 'Dispensa de Licitação - Leis 8.666/1993 e 14.133/2021'
    when {{ column_name }} in (
        'Licitação Inexigível - Lei 8.666',
        'Licitação Inexigível - Lei 14.133'
    ) then 'Licitação Inexigível - Leis 8.666/1993 e 14.133/2021'
    when {{ column_name }} in (
        'Dispensa de Licitação por Valor - Lei 8.666'
    ) then 'Dispensa por Valor - Lei 8.666/1993'
    else coalesce({{ column_name }}, 'Não informado')
end
{%- endmacro %}
