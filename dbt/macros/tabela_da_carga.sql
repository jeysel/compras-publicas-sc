{#- Tabela que o `ingest` cria na primeira carga: empenhos e pagamentos (spec
    055) e classificação oficial (spec 056). Antes disso ela não existe, e o
    modelo sai vazio, com os mesmos tipos, para o `dbt run` não falhar. -#}
{% macro tabela_da_carga(tabela, colunas) -%}
{%- set relacao = none -%}
{%- if execute -%}
    {%- set fonte = source('raw', tabela) -%}
    {%- set relacao = adapter.get_relation(
        database=fonte.database, schema=fonte.schema, identifier=fonte.identifier
    ) -%}
{%- endif -%}
select
    {%- for nome, tipo in colunas.items() %}
    {{ nome if relacao is not none else 'null' }}::{{ tipo }} as {{ nome }}{{ ',' if not loop.last }}
    {%- endfor %}
{% if relacao is not none -%}
from {{ source('raw', tabela) }}
{%- else -%}
where false
{%- endif -%}
{%- endmacro %}
