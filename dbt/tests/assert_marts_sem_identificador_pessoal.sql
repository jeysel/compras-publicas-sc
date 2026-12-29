-- Falha se alguma coluna de texto das marts tiver um identificador pessoal com
-- dígitos verificadores corretos. O resultado traz só tabela, coluna e
-- contagem, nunca o número. Uma mart nova precisa entrar na lista abaixo: a
-- compilação falha se faltar alguma.

{% set tabelas = [
    'dim_datas', 'dim_fornecedores', 'dim_modalidades', 'dim_orgaos', 'dim_ramos',
    'fct_aditivos', 'fct_contratos', 'fct_contratos_ramo',
    'mart_concentracao_fornecedor', 'mart_contratos_temporal',
    'mart_diversidade_vencedores', 'mart_escalada_custo', 'mart_pipeline_metadata',
    'mart_ano', 'mart_conferencia', 'mart_contrato', 'mart_corte', 'mart_fornecedor',
    'mart_fornecedor_ano', 'mart_fornecedor_outro_nome', 'mart_home', 'mart_orgao', 'mart_orgao_ano',
    'mart_contrato_execucao_ano', 'mart_contrato_pagamento', 'mart_documentos_cobertura', 'mart_documentos_mes',
    'mart_documentos_corte', 'mart_ano_pagamento', 'mart_ano_equivalente', 'mart_contrato_assinatura',
    'mart_fornecedor_pagamento_ano', 'mart_orgao_pagamento_ano',
    'mart_fornecedor_assinado_pago_ano', 'mart_orgao_assinado_pago_ano', 'mart_contrato_alteracao_ano',
    'mart_ramo', 'mart_ramo_ano',
    'mart_ano_forma_contratacao', 'mart_orgao_forma_contratacao', 'mart_ramo_forma_contratacao',
    'mart_contrato_parcela_ano', 'mart_contrato_cadastro_tardio',
] %}

{% set schema_marts = 'marts' ~ (env_var('DBT_SCHEMA_SUFFIX', '') | trim) %}
{% if execute %}
    {% for no in graph.nodes.values() if no.resource_type == 'model' and no.schema == schema_marts and no.name not in tabelas %}
        {{ exceptions.raise_compiler_error("Inclua " ~ no.name ~ " em assert_marts_sem_identificador_pessoal.sql") }}
    {% endfor %}
{% endif %}

with candidatos as (

    {% for tabela in tabelas %}
    select
        '{{ tabela }}' as tabela,
        campo.key as coluna,
        regexp_replace(achado.partes[1], '[^0-9]', '', 'g') as digitos
    from {{ ref(tabela) }} as t
    cross join lateral jsonb_each(to_jsonb(t)) as campo
    cross join lateral regexp_matches(
        campo.value #>> '{}',
        '(?<![0-9])([0-9]{3}[.]?[0-9]{3}[.]?[0-9]{3}[-]?[0-9]{2})(?![0-9])', 'g'
    ) as achado (partes)
    where jsonb_typeof(campo.value) = 'string'
    {{ 'union all' if not loop.last }}
    {% endfor %}

)

select
    tabela,
    coluna,
    count(*) as qt_ocorrencias
from candidatos
where {{ digitos_verificadores_validos('digitos') }}
group by tabela, coluna
