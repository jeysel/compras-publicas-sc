-- Nomes de fiscais e representantes não podem existir em nenhuma mart.
-- depends_on: {{ ref('fct_contratos') }}

select
    table_name,
    column_name
from information_schema.columns
where table_schema = 'marts{{ env_var("DBT_SCHEMA_SUFFIX", "") | trim }}'
    and column_name ~ '(fiscal|rep_?credor|rep_?ug|rep_?interveniente)$'
