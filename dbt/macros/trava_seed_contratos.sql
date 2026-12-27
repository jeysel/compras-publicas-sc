{#- `dbt seed` e `dbt build` recarregam raw.contratos a partir do arquivo de
    seed e apagam o que veio do portal. Só rodam onde a base é fictícia (CI e
    compose local), com PERMITE_SEED_CONTRATOS=1. -#}
{% macro trava_seed_contratos() -%}
{%- if execute and flags.WHICH in ('seed', 'build') and env_var('PERMITE_SEED_CONTRATOS', '') != '1' -%}
{{ exceptions.raise_compiler_error(
    "dbt " ~ flags.WHICH ~ " bloqueado: recarregaria raw.contratos com os dados ficticios de teste. "
    ~ "Em base com dados reais use 'dbt run' e 'dbt test'. "
    ~ "No CI e no ambiente local, defina PERMITE_SEED_CONTRATOS=1."
) }}
{%- endif -%}
{%- endmacro %}
