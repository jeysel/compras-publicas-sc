{#- Meses entre o início e o fim da vigência: dias ÷ 30,4375 (spec 058). -#}
{% macro meses_do_prazo(inicio, fim) -%}
({{ fim }} - {{ inicio }}) / 30.4375
{%- endmacro %}


{#- Equivalente a 12 meses (spec 058): só divide o valor na assinatura, e só quando o
    prazo confirmado passa de 13 meses. Prazo sem confirmação (meses nulos), prazo de até
    13 meses e contrato que conta pelo valor final ou empenhado ficam com o próprio valor. -#}
{% macro equivalente_12_meses(valor, meses, origem) -%}
case
        when {{ meses }} > {{ var('prazo_longo_meses') }} and {{ origem }} in ('original', 'assinatura')
            then round({{ valor }} / {{ meses }} * 12, 2)
        else {{ valor }}
    end
{%- endmacro %}
