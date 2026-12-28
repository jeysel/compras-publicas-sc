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
