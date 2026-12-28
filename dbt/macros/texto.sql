{#- Minúsculas e sem acento, sem depender da extensão unaccent. -#}
{% macro sem_acento(coluna) -%}
translate(
    lower({{ coluna }}),
    'áàâãäéèêëíìîïóòôõöúùûüçñºª',
    'aaaaaeeeeiiiiooooouuuucnoa'
)
{%- endmacro %}


{#- A fonte troca travessão, aspas e apóstrofo por "¿" e o sinal original se
    perde. Decide pela posição: entre palavras com espaço é travessão; em volta
    de um trecho são aspas; depois de um D solto (D¿Ávila) é apóstrofo. O que
    sobra vira travessão antes da palavra e aspas depois dela. `origem` é a
    coluna sem tratamento, para não calcular `coluna` só para testar.
    Barra dobrada porque o Jinja lê '\1' como caractere de controle. -#}
{% macro trocar_interrogacao(coluna, origem=none) -%}
{%- set trocas = [
    ('(^|[^[:alpha:]])([Dd])¿ ?([[:alpha:]])', '\\1\\2’\\3'),
    ('(\\s)¿(\\s)', '\\1–\\2'),
    ('(\\s)¿$', ''),
    ('(^|[\\s(])¿([^¿\\s](?:[^¿]*[^¿\\s(])?)¿(?=[^[:alnum:]]|$)', '\\1“\\2”'),
    ('(^|[\\s(])¿', '\\1– '),
    ('([[:alnum:])])¿(?=[[:alnum:]])', '\\1 – '),
    ('¿', '”'),
] -%}
case
    when {{ origem or coluna }} like '%¿%'
        then {{ 'regexp_replace(' * (trocas | length) }}{{ coluna }}
            {%- for de, para in trocas %}, '{{ de }}', '{{ para }}', 'g'){% endfor %}
    else {{ coluna }}
end
{%- endmacro %}


{#- Título de lista e de ficha: o resumo, salvo quando ele não diz o que foi
    contratado (uma palavra só, ou só palavras como "aquisição de materiais").
    Nesse caso, e em obra, que não tem resumo, vale o começo do objeto. -#}
{% macro titulo_do_contrato(resumo, objeto) -%}
{%- set vagas = [
    'aquisicao', 'contratacao', 'prestacao', 'servicos?', 'fornecimento', 'compras?', 'locacao', 'manutencao',
    'execucao', 'obras?', 'material', 'materiais', 'equipamentos?', 'bens', 'produtos?', 'itens', 'contrato',
    'empresa', 'objeto', 'termo', 'especializad[oa]s?', 'divers[oa]s', 'gera(?:l|is)', 'outr[oa]s',
    'de', 'do', 'da', 'dos', 'das', 'e', 'a', 'o', 'ao', 'para', 'com', 'em',
] -%}
case
    when coalesce(btrim({{ resumo }}), '') = '' then {{ objeto }}
    when
        length(btrim({{ objeto }})) > length(btrim({{ resumo }})) + 5
        and (
            btrim({{ resumo }}) !~ '\s'
            or {{ sem_acento(resumo) }} ~ '^[^a-z]*(?:(?:{{ vagas | join('|') }})(?:[^a-z]+|$))+$'
        )
        then {{ objeto }}
    else {{ resumo }}
end
{%- endmacro %}


{#- Trecho de URL: só letras, números e hífen. -#}
{% macro slug(coluna) -%}
trim(both '-' from regexp_replace({{ sem_acento(coluna) }}, '[^a-z0-9]+', '-', 'g'))
{%- endmacro %}


{#- Corrige os dois defeitos de acento da base (spec 051):
    1. Aspas e travessões do Windows-1252 lidos como ISO-8859-1 viram os
       caracteres invisíveis U+0091 a U+0099.
    2. A fonte publica alguns nomes com UTF-8 lido como ISO-8859-1
       ("ConsÃ³rcio"). Quando o segundo byte não tem letra, ela o troca por "¿"
       e a letra se perde: só as palavras da lista abaixo voltam.
    O "Ã" correto, como em CONSTRUÇÃO, nunca vem seguido desses símbolos. -#}
{% macro corrigir_acentos(coluna) -%}
{%- set pares = [
    ('Ã¿Ã¿ES', 'ÇÕES'), ('Ã¿Ã¿O', 'ÇÃO'), ('ROGÃ¿RIO', 'ROGÉRIO'), ('Ã¿Â', 'Ã'),
    ('Ã¡', 'á'), ('Ã¢', 'â'), ('Ã£', 'ã'), ('Ã§', 'ç'), ('Ã©', 'é'), ('Ãª', 'ê'),
    ('Ã³', 'ó'), ('Ã´', 'ô'), ('Ãµ', 'õ'), ('Ãº', 'ú'), ('Ã¼', 'ü'),
] -%}
{%- set texto -%}
translate(
    {{ coluna }},
    chr(145) || chr(146) || chr(147) || chr(148) || chr(149) || chr(150) || chr(151) || chr(153),
    '‘’“”•–—™'
)
{%- endset -%}
case
    when {{ coluna }} ~ 'Ã[¡-¿]'
        then {{ 'replace(' * (pares | length + 1) }}{{ texto }}
            {%- for errado, certo in pares %}, '{{ errado }}', '{{ certo }}'){% endfor %}, 'Ã' || chr(173), 'í')
    else {{ texto }}
end
{%- endmacro %}
