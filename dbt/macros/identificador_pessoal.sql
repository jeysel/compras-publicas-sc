{#- Remove identificador pessoal de um campo de texto. Com nome=true, o campo é
    um nome: sai toda sequência isolada de 11 dígitos e o que sobrar nas pontas.
    Sem isso, o campo é texto corrido: só vira "[removido]" o que tem a
    pontuação do documento, vem logo depois da sigla (mesmo incompleto ou com X
    e * no lugar de dígitos), vem logo antes de um CNPJ, é o texto inteiro ou é o
    número do documento de identidade. A sigla RG sozinha também é modelo de
    equipamento, então só vale com "nº" ou com o órgão expedidor depois.
    Contrato, processo, telefone, número de série e CNPJ ficam como estão. -#}
{% macro limpar_identificador_pessoal(coluna, nome=false) -%}
{%- if nome -%}
coalesce(nullif(regexp_replace(regexp_replace(regexp_replace(
    {{ coluna }},
    '(?<![0-9])[0-9]{3}[.]?[0-9]{3}[.]?[0-9]{3}[-]?[0-9]{2}(?![0-9])', ' ', 'g'),
    '\s+', ' ', 'g'),
    '^[\s–-]+|[\s–-]+$', '', 'g'), ''), 'Não informado')
{%- else -%}
regexp_replace(regexp_replace(regexp_replace(regexp_replace(regexp_replace(regexp_replace(
    {{ coluna }},
    '(?<![0-9])[0-9]{3}[.][0-9]{3}[.][0-9]{3}\s?[-–]\s?[0-9]{2}(?![0-9])', '[removido]', 'g'),
    '(\mCPF[^0-9]{0,20})[0-9]{3}[. ]?[0-9]{3}[. ]?[0-9]{3}[-–./ ]{0,2}[0-9]{2}(?![0-9])', '\1[removido]', 'gi'),
    '^\s*[0-9]{11}\s*$|(?<![0-9])[0-9]{11}(?=[\s,;–-]+CNPJ)', '[removido]', 'gi'),
    '(\mCPF(/MF)?[\s:]{0,3}(n[º°o.]{0,2}|número|numero)?[\s:]{0,3})'
    || '(?=[0-9X*.]*[0-9X*]{3})[0-9X*]{1,3}([. ]?[0-9X*]{3}){1,2}([-–./ ]{1,2}[0-9X*]{1,2})?(?![0-9A-Z*])',
    '\1[removido]', 'gi'),
    '(\m(cédula|cedula|carteira) de identidade[^0-9]{0,25})[0-9][0-9.]{3,}([-–/ ]{0,3}[0-9X]\M)?',
    '\1[removido]', 'gi'),
    '(\mRG[\s:]{0,3}n[º°o.]{0,2}[\s:]{0,3})[0-9][0-9.]{3,}([-–/ ]{0,3}[0-9X]\M)?'
    || '|(\mRG[\s:]{0,3})[0-9][0-9.]{4,}([-–/ ]{0,3}[0-9X]\M)?(?=[\s,–-]{0,4}(SSP|SSI|SESP|IGP|PCI)\M)',
    '\1\3[removido]', 'gi')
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
