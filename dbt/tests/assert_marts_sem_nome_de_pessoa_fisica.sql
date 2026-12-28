-- Falha se o nome do contratado pessoa física aparecer no texto do próprio
-- contrato (spec 051). Compara sem acento, maiúscula, espaço nem pontuação, por
-- outro caminho que o da macro padrao_do_nome. O resultado traz só tabela,
-- coluna e contagem, nunca o nome.

{% set campos = [
    ('mart_contrato', ['ds_resumo', 'ds_objeto', 'ds_titulo', 'nm_local_execucao', 'texto_busca']),
    ('fct_contratos', ['ds_objeto', 'nm_local_execucao']),
    ('fct_contratos_ramo', ['ds_objeto']),
] %}

with pessoas as (

    select
        cdunidadegestora as cod_unidade_gestora,
        nucontrato as nu_contrato,
        {{ corrigir_acentos('contratado') }} as nome
    from {{ source('raw', 'contratos') }}
    where {{ eh_pessoa_fisica('idcontratado') }}

),

nomes as (

    select
        cod_unidade_gestora,
        nu_contrato,
        regexp_replace({{ sem_acento('nome') }}, '[^a-z]', '', 'g') as nome_colado
    from pessoas

),

textos as (

    {% for tabela, colunas in campos %}
    {% set ultima_tabela = loop.last %}
    {% for coluna in colunas %}
    select
        '{{ tabela }}' as tabela,
        '{{ coluna }}' as coluna,
        t.cod_unidade_gestora,
        t.nu_contrato,
        regexp_replace({{ sem_acento('t.' ~ coluna) }}, '[^a-z]', '', 'g') as texto_colado
    from {{ ref(tabela) }} as t
    {{ 'union all' if not (loop.last and ultima_tabela) }}
    {% endfor %}
    {% endfor %}

)

select
    textos.tabela,
    textos.coluna,
    count(*) as qt_contratos
from textos
inner join nomes as pessoas
    on textos.cod_unidade_gestora = pessoas.cod_unidade_gestora
    and textos.nu_contrato = pessoas.nu_contrato
where
    pessoas.nome_colado <> ''
    and strpos(textos.texto_colado, pessoas.nome_colado) > 0
group by textos.tabela, textos.coluna
