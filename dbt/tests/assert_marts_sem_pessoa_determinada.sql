-- Falha se o texto de algum contrato das marts trouxer sinal de uma pessoa
-- determinada: processo judicial, data de nascimento, cartão do SUS, código de
-- diagnóstico, paciente ou parte com nome ou iniciais, funeral de pessoa presa
-- (spec 051, fl_texto_omitido). As expressões são mais simples que as da macro
-- trata_de_pessoa_determinada, de propósito: conferem o resultado por outro
-- caminho. A amostra de ramo, que é pública, passa pelas mesmas expressões. O
-- resultado traz só tabela, coluna, sinal e contagem.

{% set campos = [
    ('mart_contrato', ['ds_resumo', 'ds_objeto', 'ds_titulo', 'nm_local_execucao', 'texto_busca', 'nu_processo', 'nu_edital']),
    ('fct_contratos', ['ds_objeto', 'nm_local_execucao']),
    ('fct_contratos_ramo', ['ds_objeto']),
] %}

with textos as (

    {% for tabela, colunas in campos %}
    {% set ultima_tabela = loop.last %}
    {% for coluna in colunas %}
    select distinct
        '{{ tabela }}' as tabela,
        '{{ coluna }}' as coluna,
        {{ coluna }} as original,
        {{ sem_acento(coluna) }} as normalizado
    from {{ ref(tabela) }}
    {{ 'union all' if not (loop.last and ultima_tabela) }}
    {% endfor %}
    {% endfor %}
    union all
    select
        'amostra_ramo' as tabela,
        'texto' as coluna,
        amostra.texto as original,
        {{ sem_acento('amostra.texto') }} as normalizado
    from (
        values
        {%- for chave, ramo, resumo, objeto in amostra_rotulada_de_ramos() %}
        ('{{ resumo }} | {{ objeto }}'){{ ',' if not loop.last }}
        {%- endfor %}
    ) as amostra (texto)

),

sinais as (

    select
        tabela,
        coluna,
        sinal.nome as sinal
    from textos
    cross join lateral (
        values
        (
            'processo judicial',
            normalizado ~ '(?<![0-9])[0-9]{7}-?[0-9]{2}[.]?(19|20)[0-9]{2}[.]?[0-9][.]?[0-9]{2}[.]?[0-9]{4}(?![0-9])'
        ),
        (
            'processo judicial, outro formato',
            normalizado ~ '[0-9]{4}[-./ ]{0,3}[0-9]{1,2}[-./ ]{0,3}(19|20)[0-9]{2}[.][0-9][.]?[0-9]{2}[-./ ][0-9]{4}(?![0-9])'
            or normalizado ~ '(judicia|\mautos\M|acao (civil|trabalh))[^|]{0,60}?(?<![0-9])[0-9]([-./ –—]{0,3}[0-9]){17,19}(?![0-9])'
        ),
        ('data de nascimento', normalizado ~ '(nascid|nascimento|\mdn\M|\md[./]n)[^0-9]{0,8}[0-9]{1,2}[/.][0-9]{1,2}[/.]'),
        ('cartão do SUS', normalizado ~ '\m(cns|sus)\M[^0-9]{0,12}[0-9]{3} ?[0-9]{4} ?[0-9]{4} ?[0-9]{4}(?![0-9])'),
        ('diagnóstico', normalizado ~ '\mcid[ :.(-]{0,3}(1[01][ :.(-]{0,3})?[a-z][0-9]{2}'),
        ('paciente identificado', normalizado ~ '\mpaciente[ :,-]{1,4}[a-z][.]'),
        ('paciente identificado', original ~ '\m(p|P)aciente[ :,-]{1,4}[A-Z][a-z]+ [A-Z]'),
        (
            'parte com iniciais',
            normalizado ~ '\m(autora?|requerente|acolhid[oa]|adolescente|menor|colhimento|acolhimento|internacao)( institucional)?( d[aeo])?[ :,-]{1,3}([a-z][.] ?){2}'
        ),
        ('pessoa acolhida', normalizado ~ '(acolhimento|internacao|tratamento)[^|]{0,60}\m(sra?|senhora?)[. ]'),
        ('funeral de pessoa presa', normalizado ~ 'funer[^|]{0,80}\m(intern|apenad|reeducand|sentenciad|detent)[oa]s?\M')
    ) as sinal (nome, achou)
    where sinal.achou

)

select
    tabela,
    coluna,
    sinal,
    count(*) as qt_textos
from sinais
group by tabela, coluna, sinal

union all

-- Quem tem a marca só pode mostrar o texto fixo.
select
    'mart_contrato' as tabela,
    'fl_texto_omitido' as coluna,
    'texto que devia estar omitido' as sinal,
    count(*) as qt_textos
from {{ ref('mart_contrato') }}
where
    fl_texto_omitido
    and (
        ds_resumo is distinct from {{ texto_omitido() }}
        or ds_objeto is distinct from {{ texto_omitido() }}
        or nm_local_execucao is not null
    )
having count(*) > 0
