{# Regra única de agrupamento das formas de contratação (spec 063).
   Junta modalidades equivalentes das Leis 8.666/1993, 10.520/2002, 13.303/2016
   e 14.133/2021 em seis grupos fixos. Nomes novos não mapeados caem em
   "Outras formas" e são sinalizados pelo teste de aviso correspondente.
   Não altera a macro normalizar_modalidade. #}

{% macro forma_contratacao(column_name) -%}
case
    when {{ column_name }} is null or btrim({{ column_name }}) = '' then 'Não informado'
    when {{ column_name }} in (
        'Pregão Eletrônico - Lei 10.520',
        'Pregão Eletrônico Lei 14.133',
        'Pregão Presencial - Lei 10.520',
        'Pregão Presencial - Lei 14.133',
        'Pregão Eletrônico (empresas) - Lei 13.303'
    ) then 'Pregão'
    when {{ column_name }} in (
        'Concorrência - Lei 8.666',
        'Concorrência - Lei 14.133'
    ) then 'Concorrência'
    when {{ column_name }} in (
        'Dispensa de Licitação - Lei 8.666',
        'Dispensa de Licitação - Lei 14.133',
        'Dispensa de Licitação por Valor - Lei 8.666',
        'Dispensa de Licitação por Valor - Lei 14.133',
        'Dispensa de Licitação (empresas) - Lei 13.303',
        'Dispensa de Licitação por Valor (empresas) - Lei 13.303'
    ) then 'Dispensa'
    when {{ column_name }} in (
        'Licitação Inexigível - Lei 8.666',
        'Licitação Inexigível - Lei 14.133',
        'Licitação Inexigível (empresas) Lei 13.303'
    ) then 'Inexigibilidade'
    else 'Outras formas'
end
{%- endmacro %}

{% macro forma_contratacao_conhecida(column_name) -%}
(
    {{ column_name }} is null
    or btrim({{ column_name }}) = ''
    or {{ column_name }} in (
        'Pregão Eletrônico - Lei 10.520',
        'Pregão Eletrônico Lei 14.133',
        'Pregão Presencial - Lei 10.520',
        'Pregão Presencial - Lei 14.133',
        'Pregão Eletrônico (empresas) - Lei 13.303',
        'Concorrência - Lei 8.666',
        'Concorrência - Lei 14.133',
        'Dispensa de Licitação - Lei 8.666',
        'Dispensa de Licitação - Lei 14.133',
        'Dispensa de Licitação por Valor - Lei 8.666',
        'Dispensa de Licitação por Valor - Lei 14.133',
        'Dispensa de Licitação (empresas) - Lei 13.303',
        'Dispensa de Licitação por Valor (empresas) - Lei 13.303',
        'Licitação Inexigível - Lei 8.666',
        'Licitação Inexigível - Lei 14.133',
        'Licitação Inexigível (empresas) Lei 13.303',
        'Não Aplicável',
        'Procedimento Licitatório (empresas) - Lei 13.303',
        'Concurso - Lei 14.133',
        'Convite - Lei 8.666',
        'Tomada de Preços - Lei 8.666',
        'Consulta',
        'Concurso - Lei 8.666',
        'Suprimento de Fundos',
        'Diálogo Competitivo - Lei 14.133'
    )
)
{%- endmacro %}
