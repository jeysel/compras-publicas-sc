{#- Índice de trigramas para a busca por trecho em texto_busca. Só é criado onde
    a extensão pg_trgm já existe: nenhum modelo cria extensão. O índice fica sem
    nome porque a tabela anterior ainda existe quando o post-hook roda. -#}
{% macro indice_de_busca(coluna) -%}
{%- if execute -%}
    {%- set extensao = run_query("select 1 from pg_extension where extname = 'pg_trgm'") -%}
    {%- if extensao.rows | length > 0 -%}
create index on {{ this }} using gin ({{ coluna }} gin_trgm_ops)
    {%- endif -%}
{%- endif -%}
{%- endmacro %}
