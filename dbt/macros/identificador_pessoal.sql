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


{#- Texto que ocupa o resumo e o objeto dos contratos com fl_texto_omitido. -#}
{% macro texto_omitido() -%}
'Atendimento de saúde ou assistência a uma pessoa. O texto foi omitido para proteger a identidade dela.'
{%- endmacro %}


{#- Verdadeiro quando o contrato trata de uma pessoa determinada (spec 051): um
    paciente, alguém acolhido por ordem judicial, um funeral. `original` guarda
    as maiúsculas, que separam iniciais e nomes; `normalizado` é o mesmo texto
    com sem_acento e um espaço só entre as palavras. Basta um sinal, e na dúvida o texto sai: "pacientes" e
    "ordens judiciais" no plural são atendimento em geral e ficam. -#}
{% macro trata_de_pessoa_determinada(original, normalizado) -%}
{%- set data = '[^a-z0-9]{0,6}[0-9]{1,2}[/.-][0-9]{1,2}[/.-]' -%}
{%- set acolhimento = 'colhi[em]+nto|acolhi|internac(ao|oes)|residencia(l|is)? (inclusiva|terapeutic)|home ?care' -%}
(
    -- Paciente no singular, fora de equipamento e de contratação de médico.
    (
        {{ normalizado }} ~ '\mpaciente\M'
        and {{ normalizado }} !~ '(aeromedic|monitor de sinais|consultas por)'
    )
    or {{ original }} ~ '[Pp][Aa][Cc][Ii][Ee][Nn][Tt][Ee]\M[^A-Za-z0-9]{0,6}([A-Z][.]|[A-Z][A-Za-zÀ-ú]+ [A-Z])'
    -- Data de nascimento, cartão do SUS e código de diagnóstico.
    or {{ normalizado }} ~ '(nascid[oa] em|nascimento|\md[./]?n[.]?){{ data }}'
    or {{ normalizado }} ~ '(\mcns\M|cartao (nacional de saude|do sus|sus))[^0-9]{0,12}[0-9]{3}'
    or {{ normalizado }} ~ '\mcid[^a-z0-9]{0,4}(1[01][^a-z0-9]{0,4})?(oms[^a-z0-9]{0,4})?[a-z][0-9]{2}'
    -- Processo ou ordem judicial junto de tratamento ou acolhimento.
    or (
        (
            {{ normalizado }} ~ '{{ numero_judicial() }}'
            or {{ normalizado }} ~ '\mautos[^a-z0-9]{0,6}(n[^a-z0-9]{0,6})?[0-9]{4}'
            or {{ normalizado }}
            ~ '\m(ordem|decisao|determinacao|demanda|acao|medida|sentenca|processo|mandado|liminar)( de [a-z]+)? judicial\M(?![(])'
        )
        and {{ normalizado }} ~ (
            '({{ acolhimento }}|longa permanencia|terapi|terapeutic|tratamento|psiquiatr|medicament|cirurg|domiciliar'
            || '|reabilita|fisio|fono|hidroter|hdroter|equoter|psicolog|enfermagem|oxigen|oximetr|cough|pilates'
            || '|parenteral|formula infantil|protese|opme|fralda|\mexames?\M|tomografia|saude)'
        )
    )
    -- Iniciais de quem é acolhido, autor da ação ou menor.
    or (
        {{ normalizado }} ~ '({{ acolhimento }}|autora?\M|requerente|em favor d|d[ao] menor\M|adolescente|falecid)'
        and {{ original }} ~ '(^|[^A-Za-z.])[A-Z][.] ?(d[aeo]s?[.]? ?)?[A-Z]([.]|\M)'
    )
    -- Tratamento de respeito logo depois do atendimento.
    or {{ normalizado }} ~ (
        '(atendimento|colhi[em]+nto|acolhi|tratamentos? (terapeutic|medic|de saude)|internac(ao|oes)|cirurg|terapi)'
        || '[^|]{0,120}[^/a-z](sra?|senhora?)\M'
    )
    -- Funeral de pessoa presa.
    or (
        {{ normalizado }} ~ '(funera|tanatopraxia|\mtranslado|\mobito)'
        and {{ normalizado }} ~ '\m((intern|apenad|reeducand|sentenciad|detent)[oa]s?|pres[oa])\M'
    )
    or {{ original }} ~ '[Ii]nteressad[oa] [A-ZÀ-Ú][a-zà-ú]+ [A-ZÀ-Ú]'
)
{%- endmacro %}


{#- Número de processo judicial, com a pontuação completa ou com as falhas mais
    comuns da fonte. Sem pontuação nenhuma, 20 dígitos também são apólice de
    seguro: o ano no lugar certo é o que separa. O começo pode vir partido por
    ponto (000.0000) e o fim, separado por barra. -#}
{% macro numero_judicial() -%}
{%- set sep = '[-–—. ]{0,3}' -%}
([0-9]{5,7}|[0-9]{1,3}[. ][0-9]{3,4}|[0-9][. ][0-9]{3}[. ][0-9]{3}){{ sep }}[0-9]{1,2}{{ sep }}(19|20)[0-9]{2}{{ sep }}[0-9]{{ sep }}[0-9]{2}[-–—./ ]{0,3}[0-9]{4}(?![0-9])
{%- endmacro %}


{#- Troca o número de processo judicial por "[removido]". Na lista de
    processos trabalhistas sai tudo dali em diante, porque ela traz o nome das partes. -#}
{% macro limpar_processo_judicial(coluna) -%}
regexp_replace(regexp_replace(
    {{ coluna }},
    '(\mRT ?Ord[. ]*)[0-9].*', '\1[removido]', 'gi'),
    '{{ numero_judicial() }}', '[removido]', 'g')
{%- endmacro %}


{#- Expressão que encontra o nome de uma pessoa em texto corrido: o primeiro nome
    seguido de um ou mais dos outros, com ou sem acento, espaço e partícula, com
    letra simples ou dobrada, com S ou Z e sem o S final. Pega o nome completo e o abreviado. O
    primeiro nome sozinho só vale logo depois de "docente", "contratação de" e
    parecidos, porque também é nome de cidade e de rua. Nulo quando o nome tem uma
    palavra só. -#}
{% macro padrao_do_nome(coluna) -%}
{#- Cada passo é uma troca sobre o anterior. Ficam lado a lado, e não uma função
    dentro da outra, porque o sqlfluff recusa SQL aninhado demais. -#}
{%- set passos = [
    ("[^a-z]+", " "), ("\\m([a-z]|(da|de|do)s?)\\M", " "), ("\\s+", " "),
    ("([a-z])\\1", "\\1"), ("([a-z])", "\\1+"),
    ("a\\+", "[aàáâãä]+"), ("e\\+", "[eèéêë]+"), ("i\\+", "[iìíîï]+"), ("o\\+", "[oòóôõö]+"),
    ("u\\+", "[uùúûü]+"), ("c\\+", "[cç]+"), ("n\\+", "[nñ]+"), ("[sz]\\+", "[sz]+"),
    ("\\[sz\\]\\+( |$)", "[sz]*\\1"),
] -%}
(
    select
        case
            when nome.partes like '% %'
                then split_part(nome.partes, ' ', 1) || '([\s´`’'']*((da|de|do)s?\s|e\s|\w[.]?\s)?\s*('
                    || replace(substr(nome.partes, strpos(nome.partes, ' ') + 1), ' ', '|') || '))+'
                    || '|(?<=(docente|professora?|palestrante|contrata..o d[aeo])\s|/)'
                    || split_part(nome.partes, ' ', 1)
                    || '\M(\s+(?!(para|com|n[ao]s?|em|[aeo]|d[aeo]s?|que|t.tulo|ministrar)\M)\w+)?'
        end
    from (select {{ sem_acento(coluna) }} as t) as p0
    {%- for de, para in passos %}
    cross join lateral (select regexp_replace(p{{ loop.index0 }}.t, '{{ de }}', '{{ para }}', 'g') as t) as p{{ loop.index }}
    {%- endfor %}
    cross join lateral (select trim(p{{ passos | length }}.t) as partes) as nome
)
{%- endmacro %}


{#- Texto corrido que vai para as marts: sem identificador pessoal, sem número de
    processo judicial e sem o nome do contratado pessoa física. -#}
{% macro limpar_texto_livre(coluna, padrao_nome) -%}
{%- set limpo = limpar_processo_judicial(limpar_identificador_pessoal(coluna)) -%}
case
    when {{ padrao_nome }} is null then {{ limpo }}
    else regexp_replace({{ limpo }}, {{ padrao_nome }}, '[removido]', 'gi')
end
{%- endmacro %}
