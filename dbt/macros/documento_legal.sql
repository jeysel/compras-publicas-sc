{#- Número e ano escritos no documento legal do SIGEF ("CT.023/2024", "134/SAP/20")
    e no número da obra no SICOP ("CT-00023/2024/IMA"), sem zeros à esquerda. -#}
{% macro numero_do_documento(coluna) -%}
substring({{ coluna }} from '^\D*0*(\d+)')
{%- endmacro %}


{% macro ano_do_documento(coluna) -%}
substring({{ coluna }} from '\d\D+(\d{4}|\d{2})\D*$')
{%- endmacro %}


{% macro numero_da_obra(coluna) -%}
substring({{ coluna }} from '^[A-Z]+-0*([1-9]\d*)/')
{%- endmacro %}


{% macro ano_da_obra(coluna) -%}
substring({{ coluna }} from '^[A-Z]+-\d+/(\d{4})')
{%- endmacro %}


{#- Grupos de dígitos do texto, separados por um espaço e sem os que são só zero:
    "0CO235/2021" vira "235 2021". Vazio quando não há número. -#}
{% macro numeros_do_texto(coluna) -%}
btrim(regexp_replace(
    ' ' || regexp_replace(coalesce({{ coluna }}, ''), '\D+', ' ', 'g') || ' ', '( 0+)+(?= )', '', 'g'
))
{%- endmacro %}


{#- Número do documento, a partir de numeros_do_texto. Quando o ano vem grudado
    no fim ("00003712023"), ele é o da assinatura e sai do número. -#}
{% macro numero_do_grupo(numeros, ano_assinatura) -%}
nullif(ltrim(case
    when {{ so_ano(numeros) }} then ''
    when {{ ano_grudado(numeros, ano_assinatura) }} then left({{ numeros }}, -4)
    else split_part({{ numeros }}, ' ', 1)
end, '0'), '')
{%- endmacro %}


{#- Dois dígitos do ano do documento; nulo quando o texto não traz ano. -#}
{% macro ano_do_grupo(numeros, ano_assinatura) -%}
case
    when {{ ano_grudado(numeros, ano_assinatura) }} then right({{ numeros }}, 2)
    else coalesce(
        substring({{ numeros }} from '^.* (?:19|20)(\d\d)(?: .*)?$'),
        substring({{ numeros }} from ' (\d\d)$')
    )
end
{%- endmacro %}


{#- "PE 0000/2026" e "xx/2021" trazem só o ano: não há número que identifique. -#}
{% macro so_ano(numeros) -%}
{{ numeros }} ~ '^20[12]\d$'
{%- endmacro %}


{% macro ano_grudado(numeros, ano_assinatura) -%}
(
    strpos({{ numeros }}, ' ') = 0
    and length(ltrim({{ numeros }}, '0')) > 4
    and right({{ numeros }}, 4) = {{ ano_assinatura }}::integer::text
)
{%- endmacro %}


{#- Só o número do edital, sem ano nem modalidade: "PE0698/2022" e "00000698"
    dão "698". -#}
{% macro numero_do_edital(numeros) -%}
nullif(ltrim(case
    when {{ so_ano(numeros) }} then ''
    when strpos({{ numeros }}, ' ') = 0 and ltrim({{ numeros }}, '0') ~ '^\d+20[12]\d$' then left({{ numeros }}, -4)
    else split_part({{ numeros }}, ' ', 1)
end, '0'), '')
{%- endmacro %}
