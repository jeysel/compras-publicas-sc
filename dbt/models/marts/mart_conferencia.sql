-- ─────────────────────────────────────────────────────────────────────────────
-- mart_conferencia.sql
-- O que foi conferido fora da base, com fonte e data (spec 051): os destaques da
-- página inicial, os contratos retirados das somas por valor errado na fonte e os
-- registros que contam por outro valor ou saem por estarem em dobro.
-- A chave é "unidade gestora|número" para contrato e a raiz do CNPJ para
-- fornecedor. Um destaque só exibe a conferência quando a chave é a mesma: se o
-- contrato em destaque mudar, a conferência antiga não aparece no lugar.
-- A exceção de valor some daqui quando o registro já foi conferido e conta na soma.
-- Uma mudança na fonte não tira a conferência: ela vale até outra (spec 058).
-- ─────────────────────────────────────────────────────────────────────────────

{% set aceitas = adapter.get_relation(
    database=target.database, schema='control', identifier='conferencia_aceita'
) if execute else none %}

with destaques_unidos as (

    select
        tipo::text as tipo,
        chave::text as chave,
        texto::text as texto,
        fonte::text as fonte,
        url_fonte::text as url_fonte,
        dt_conferencia::date as dt_conferencia
    from (
        values
        (
            'maior_contrato', '480091|CT-00267/2026/SES-FESAUDE',
            null,
            'NSC Total',
            'https://www.nsctotal.com.br/colunista/anderson-silva/'
            || 'definida-empresa-que-fara-obra-do-novo-hospital-publico-em-santa-catarina',
            '2026-12-27'
        ),
        (
            'maior_fornecedor', '03928516',
            'A fonte confirma a existência e o objeto do contrato 056/2026; o valor vem só do SICOP.',
            'Diário Oficial de SC de 16/10/2026',
            null,
            '2026-12-27'
        ),
        (
            'maior_aumento', '540096|2021CT001332',
            'Foi de R$ 108,5 mi, por dois anos, para R$ 406,2 mi, que somam seis anos de contrato, de 2020 a 2026.',
            'Portal da Transparência de SC, contrato 2021CT001332',
            null,
            '2026-12-28'
        )
    ) as conferidos (tipo, chave, texto, fonte, url_fonte, dt_conferencia)
    {% if aceitas is not none %}

    union all

    select
        tipo::text,
        chave::text,
        texto::text,
        fonte::text,
        url_fonte::text,
        dt_conferencia::date
    from {{ aceitas }}
    where tipo in ('maior_contrato', 'maior_fornecedor', 'maior_aumento')
    {% endif %}

),

destaques as (

    select distinct on (tipo, chave)
        tipo,
        chave,
        texto,
        fonte,
        url_fonte,
        dt_conferencia
    from destaques_unidos
    order by tipo asc, chave asc, dt_conferencia desc

)

select
    tipo,
    chave,
    texto,
    fonte,
    url_fonte,
    dt_conferencia
from destaques

union all

select
    'valor_excluido' as tipo,
    excecao.cod_unidade_gestora || '|' || excecao.nu_contrato as chave,
    excecao.motivo as texto,
    excecao.fonte,
    null as url_fonte,
    excecao.dt_conferencia
from {{ ref('stg_excecao_valor') }} as excecao
left join {{ ref('mart_contrato') }} as contratos
    on excecao.cod_unidade_gestora = contratos.cod_unidade_gestora
    and excecao.nu_contrato = contratos.nu_contrato
where coalesce(contratos.fl_valor_suspeito, true)

union all

select
    tipo,
    cod_unidade_gestora || '|' || nu_contrato,
    texto,
    fonte,
    null,
    dt_conferencia
from {{ ref('int_conferencia_registro') }}
