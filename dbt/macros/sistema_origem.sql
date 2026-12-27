{#- SIGEF numera os contratos como 2024CT000123; os demais vêm do SICOP (obras). -#}
{% macro eh_sigef(coluna) -%}
{{ coluna }} ~ '^[0-9]{4}CT[0-9]'
{%- endmacro %}


{#- Primeira data de carga de cada sistema em control.pipeline_metadata. Só
    preenche o que falta: depois disso quem atualiza é o `ingest upsert`. A hora
    gravada é a da própria carga, para não mexer na "última atualização". -#}
{% macro inicializar_data_de_carga() -%}
{%- if execute and flags.WHICH in ('run', 'build') -%}
    {%- set metadados = adapter.get_relation(
        database=target.database, schema='control', identifier='pipeline_metadata'
    ) -%}
    {%- if metadados is not none -%}
insert into {{ metadados }} (chave, valor, atualizado_em)
values
    ('carga_sigef', '2026-12-27', '2026-12-27'),
    ('carga_sicop', '2026-12-06', '2026-12-06')
on conflict (chave) do nothing
    {%- endif -%}
{%- endif -%}
{%- endmacro %}
