{#- Remove identificador pessoal de um campo de texto. Com nome=true, o campo é
    um nome: sai toda sequência isolada de 11 dígitos e o que sobrar nas pontas.
    Sem isso, o campo é texto corrido: só vira "[removido]" o que tem a
    pontuação do documento, vem logo depois da sigla, vem logo antes de um CNPJ
    ou é o texto inteiro. Contrato, processo, telefone, número de série e CNPJ
    ficam como estão. -#}
{% macro limpar_identificador_pessoal(coluna, nome=false) -%}
{%- if nome -%}
coalesce(nullif(regexp_replace(regexp_replace(regexp_replace(
    {{ coluna }},
    '(?<![0-9])[0-9]{3}[.]?[0-9]{3}[.]?[0-9]{3}[-]?[0-9]{2}(?![0-9])', ' ', 'g'),
    '\s+', ' ', 'g'),
    '^[\s–-]+|[\s–-]+$', '', 'g'), ''), 'Não informado')
{%- else -%}
regexp_replace(regexp_replace(regexp_replace(
    {{ coluna }},
    '(?<![0-9])[0-9]{3}[.][0-9]{3}[.][0-9]{3}\s?[-–]\s?[0-9]{2}(?![0-9])', '[removido]', 'g'),
    '(\mCPF[^0-9]{0,20})[0-9]{3}[. ]?[0-9]{3}[. ]?[0-9]{3}[-–./ ]{0,2}[0-9]{2}(?![0-9])', '\1[removido]', 'gi'),
    '^\s*[0-9]{11}\s*$|(?<![0-9])[0-9]{11}(?=[\s,;–-]+CNPJ)', '[removido]', 'gi')
{%- endif -%}
{%- endmacro %}


{#- Pessoa física na fonte: documento mascarado ou 11 dígitos sem máscara. -#}
{% macro eh_pessoa_fisica(coluna) -%}
({{ coluna }} like '***%' or {{ coluna }} ~ '^[0-9]{11}$')
{%- endmacro %}


{#- Verdadeiro quando os 11 dígitos têm os dois verificadores corretos. -#}
{% macro digitos_verificadores_validos(coluna) -%}
(
    {{ coluna }} !~ '^([0-9])\1{10}$'
    {%- for tamanho in [9, 10] %}
    and ((
        {%- for i in range(1, tamanho + 1) %}
        substr({{ coluna }}, {{ i }}, 1)::integer * {{ tamanho + 2 - i }}{{ ' +' if not loop.last }}
        {%- endfor %}
    ) * 10 % 11) % 10 = substr({{ coluna }}, {{ tamanho + 1 }}, 1)::integer
    {%- endfor %}
)
{%- endmacro %}
