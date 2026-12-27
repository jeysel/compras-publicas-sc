{#- Minúsculas e sem acento, sem depender da extensão unaccent. -#}
{% macro sem_acento(coluna) -%}
translate(
    lower({{ coluna }}),
    'áàâãäéèêëíìîïóòôõöúùûüçñºª',
    'aaaaaeeeeiiiiooooouuuucnoa'
)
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
