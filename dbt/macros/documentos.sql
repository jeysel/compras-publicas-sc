{#- Tabelas de empenho e pagamento (spec 055). Quem as cria é o `ingest
    carregar-documentos`. Antes da primeira carga elas não existem, e o modelo
    sai vazio, com os mesmos tipos, para o `dbt run` não falhar. -#}
{% macro documentos_carregados(tabela, colunas) -%}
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
