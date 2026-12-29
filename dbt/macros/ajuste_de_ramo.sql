{#- Casos em que o texto corrige o ramo do código (spec 056, segunda revisão).
    Recebe o código, o ramo do texto e o texto já sem acento nem pontuação, com
    um espaço em cada ponta. Devolve nulo quando nenhum caso serve.

    1. 161 com limpeza ou servente e dois ou mais outros postos é serviço
       terceirizado, e não limpeza.
    2. 161 só aceita "Agropecuária" em serviço veterinário, e não aceita "Meio
       ambiente" em ar-condicionado e limpeza urbana, nem "Manutenção e suporte
       de software" em conserto de equipamento.
    3. 180 funerário e 164 só de hospedagem ficam em "Outros".
    4. 255 de gás de cozinha é combustível.
    5. Sustentar, evoluir ou dar suporte a um sistema é manutenção de software. Não
       vale para compra de equipamento, licença ou desenvolvimento, nem para
       sistema que não é de software. -#}
{% macro ajuste_de_ramo(codigo, ramo_do_texto, texto) -%}
{%- set postos = [
    'copeir[a-z]*', 'garcom|garcons|garconetes?', 'recepcionistas?', 'telefonistas?', 'motoristas?',
    'digitador(?:es|as?)?|digitacao', 'apoio administrativo|(?:auxiliar|assistente)(?:es|s)? administrativos?',
] -%}
{%- set sistema = '(?:sistemas?|softwares?|sotwares?|aplicativos?)' -%}
{%- set bloqueio_184 = '(?:equipamentos?|hardwares?|site de contingencia|garantia (?:para|de|do|da)? ?(?:o )?servidores?|firewalls?|telefonia|voip|redes?|vpn|links?(?: de dados)?|backbones?|conectividade|fibras? (?:otica|optica)s?|govlink|certificados? digitai?s?|tornos?|cromatograf|notebooks?|computador(?:es)?|impressoras?|data ?center|storages?|switch(?:e?s)?|cabeamento|video ?conferencia|nobreaks?|climatizacao)' -%}
case
    when
        {{ codigo }} = '161' and {{ texto }} ~ '\m(?:limpeza|serventes?)\M'
        and (
            {%- for posto in postos %}
            {{ '+ ' if not loop.first }}({{ texto }} ~ '\m(?:{{ posto }})\M')::integer
            {%- endfor %}
        ) >= 2
        then 'Serviços terceirizados'
    when
        {{ codigo }} = '161'
        and (
            ({{ ramo_do_texto }} = 'Agropecuária' and {{ texto }} !~ '\mveterinari')
            or (
                {{ ramo_do_texto }} = 'Meio ambiente e recursos hídricos'
                and {{ texto }} ~ '\m(?:ar condicionado|condicionamento de ar|climatizad[oa]s?|limpeza urbana)\M'
            )
            or (
                {{ ramo_do_texto }} = 'Manutenção e suporte de software'
                and {{ texto }} ~ '\m(?:pecas|equipamentos)\M'
            )
        )
        then 'Serviços terceirizados'
    when
        {{ codigo }} = '180'
        and {{ texto }} ~ '\m(?:funera[a-z]+|tanatopraxia|sepultamentos?|urnas? mortuarias?|ataudes?)\M'
        then 'Outros'
    when
        {{ codigo }} = '164' and {{ texto }} ~ '\m(?:hospedage(?:m|ns)|hotelaria)\M'
        and {{ texto }} !~ '\m(?:refeic|aliment|almoco|jantar|lanche|coffee|cafe|buffet|coquetel|marmit)'
        then 'Outros'
    when
        {{ codigo }} = '255'
        and {{ texto }} ~ '\m(?:glp ?[0-9]*|gas(?:es)? liquefeitos?|gas de cozinha|gas p ?(?:13|45))\M'
        then 'Combustíveis e energia'
    when
        {{ codigo }} = '184'
        and {{ texto }} ~ '\mantivirus\M'
        and {{ texto }} !~ '\m(?:equipamentos?|hardwares?|firewalls?)\M'
        then 'Licenças de software'
    when
        {{ codigo }} = '184'
        and {{ texto }} !~ '\m{{ bloqueio_184 }}\M'
        and {{ ramo_do_texto }} not in ('Desenvolvimento de software', 'Manutenção e suporte de software', 'Licenças de software')
        and (
            {{ texto }} ~ '\m(?:saas|soft a service|software as a service)\M'
            or {{ texto }} ~ '\m(?:licencas?|licenciamentos?|subscric(?:ao|oes)|assinaturas?|cessao(?: do)? direito de uso)(?: [a-z0-9]+){0,6} (?:softwares?|sistemas?|aplicativos?|plataformas?|ferramentas? forenses?)\M'
            or {{ texto }} ~ '\mferramentas? forenses?\M'
        )
        then 'Licenças de software'
    when
        {{ codigo }} = '184'
        and {{ texto }} !~ '\m{{ bloqueio_184 }}\M'
        and {{ texto }} ~ '\m{{ sistema }}\M'
        and {{ texto }} ~ '\m(?:manutenc(?:ao|oes) (?:corretiva|adaptativa|evolutiva)|sustentacao|suporte(?: tecnico| aos? usuarios?| e manutencao| continuado)|operacao assistida|evolucao)\M'
        and (
            {{ ramo_do_texto }} not in ('Desenvolvimento de software', 'Manutenção e suporte de software', 'Licenças de software')
            or {{ texto }} ~ '\msistema de atendimento multicanal para suporte aos? usuarios?\M'
        )
        then 'Manutenção e suporte de software'
    when
        {{ codigo }} = '184'
        and {{ texto }} !~ '\m{{ bloqueio_184 }}\M'
        and {{ ramo_do_texto }} not in ('Desenvolvimento de software', 'Manutenção e suporte de software', 'Licenças de software')
        and {{ texto }} ~ '\m(?:fabrica de softwares?|(?:desenvolvimento|criacao) de (?:softwares?|sistemas?|aplicativos?))\M'
        then 'Desenvolvimento de software'
    when
        {{ codigo }} in ('1', '161', '167', '174', '186', '214')
        and {{ ramo_do_texto }} not in ('Licenças de software', 'Manutenção e suporte de software')
        and {{ texto }} ~ '\m(?:sustentacao|evoluc(?:ao|oes)|suporte)(?: [a-z0-9]+){0,12} {{ sistema }}\M'
        and {{ texto }} !~ '\m(?:hardwares?|equipamentos?|servidores de|storage|armazenamento|videomonitoramento|cftv|telefonia|voip|licencas?|licenciamentos?|virtualizacao|data ?center|climatizacao|radio[a-z]*|notebooks?|computador(?:es)?|nuvem|fibras)\M'
        and {{ texto }} !~ '\m(?:fabrica|desenvolvimento(?! de novas funcionalidades))\M'
        then 'Manutenção e suporte de software'
end
{%- endmacro %}
