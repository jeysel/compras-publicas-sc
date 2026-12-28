{#- Ramo de atividade do contrato (spec 051), a partir de texto já passado por
    texto_para_ramo(): minúsculas, sem acento e sem pontuação. Devolve nulo
    quando nenhuma regra serve.

    1. Os ramos de software vêm primeiro e exigem o serviço junto do objeto
       ("manutenção de software"). "Sistema", "plataforma" e o nome de um
       sistema do Estado, sozinhos, não bastam.
    2. Nos demais, vale o termo que aparece primeiro no texto, que costuma ser
       o objeto da compra; o que vem depois é destino ou detalhe. -#}


{#- Termos de cada ramo, fora os de software. Em expressão regular. -#}
{% macro termos_de_ramo() -%}
{{ return([
    ('Equipamentos e outros serviços de TI', [
        'informatica', 'notebooks?', '(?:micro)?computador(?:es)?', 'desktops?', 'tablets?', 'hardware', 'softwares?',
        'impressoras?(?: multifuncion(?:al|ais))?', 'maquinas multifuncionais', 'outsourcing', 'toners?',
        'servico de impressao corporativa', 'impressao corporativa', 'switch(?:e?s)?', 'storage', 'data ?center',
        'no ?breaks?', 'tecnologias?(?: da| de| e)? informa[a-z]+', 'processamento de dados', 'big data', 'firewall',
        'servidor(?:es)? (?:de dados|de rede|blade|rack)', 'estac(?:ao|oes) de trabalho basicas?', 'certificados? digita(?:l|is)',
        'certificacao digital', 'backup', 'redes? de computadores', 'equipamentos? de rede', 'rede logica',
        'cabeamento estruturado', 'fibras? (?:otica|optica)s?', 'internet', 'links? (?:de dados|de rede|rede|dedicados?)',
        'transporte de dados', '(?:computacao em )?nuvem', 'sistemas (?:corporativos|de governo|informatizados)', '(?<!codigo )ciasc',
        '(?:insumos|materia(?:l|is)(?: de reposicao)?|equip[a-z]*|servicos?|suprimentos|itens|area|utilizacao)'
        ~ '(?: e insumos| e suprimentos| permanente| tecnicos?| especializados?| diversos)?(?: d[eao]| em| para| na area de)?'
        ~ ' (?:ti|t i|tic)',
        'pen ?drives?', 'teclados?', 'webcams?', 'e mails?', 'digitalizacao de documentos',
        '(?:servicos? de |rede de )?telefonia(?: ip| fixa| movel)?', 'telefon(?:e|es|ico|icos) ip',
        '(?:relogios? )?ponto eletronico', 'site (?:de )?contingencia', 'armazenamento de dados', 'area de tecnologia', 'hardwares', 'sustentacao da infraestrutura',
        's[a-z]+ de ti', 'virtualizacao', 'infraestrutura computacional', 'govlink', 'video ?conferencia', 'google cloud', 'apis',
    ]),
    ('Combustíveis e energia', [
        'combustive(?:l|is)', 'gasolina', 'diesel', 'etanol', 'lubrificantes?', 'glp', 'gas (?:liquefeito|de cozinha|natural|glp)',
        'fornecimento de gas', 'aquisicao de gas', 'recarga de gas', 'botij(?:ao|oes)', 'arla(?: 32)?',
        '(?:fornecimento de |servicos? de )?energia(?: eletrica)?', 'usina fotovoltaica', 'fotovoltaic[oa]s?',
    ]),
    ('Alimentação', [
        'alimentac[a-z]+', 'aliment(?:o|os|icios?|icias?)', 'refeic[a-z]+', 'generos? alimentic[a-z]+', 'merenda', 'pnae',
        'cafe', 'leite', 'carnes?', 'pao', 'paes', 'panificacao', 'lanches?', 'coffee ?break', 'coquetel', 'buffet',
        'agua (?:mineral|bombona|potavel em)', 'bombonas?(?: de agua)?', 'agricultura familiar', 'horti ?fruti[a-z]*',
        'marmitas?', 'acucar', 'cestas? basicas?', 'racao operacional', 'racoes operacionais',
        'sanduiches?', 'cha', 'biscoitos?', 'frutas',
    ]),
    ('Limpeza e higiene', [
        'limpeza', 'higien[a-z]+', 'saneantes?', 'domissanitarios?', 'papel (?:higienico|toalha)', 'lixeiras?',
        'sacos? (?:de|para) lixo', 'coleta de lixo', '(?:coleta|transporte|tratamento|destinacao)(?: [a-z]+){0,7} residuos',
        'residuos', 'lavanderia', 'desinsetizacao', 'dedetizacao', 'controle de (?:pragas|vetores)', 'roupas hospitalares',
        'agua sanitaria', 'detergentes?', 'desinfetantes?', 'sabao', 'sabonetes?', 'alcool(?: etilico| em gel| gel| 70)*', 'serventes?',
        'lixo', '(?:limpeza|manutencao) de caixas? d?e? ?agua',
    ]),
    ('Veículos e manutenção', [
        'veiculos?', 'viaturas?', 'vtrs?', 'pneus?', 'automotiv[oa]s?', 'automove(?:l|is)', 'frota', 'caminh(?:ao|oes)',
        'caminhonetes?', 'pick ?ups?', 'onibus', 'motocicletas?', 'aeronaves?', 'helicop?te?ros?', 'embarcac(?:ao|oes)',
        'lanchas?', 'guinchos?', 'vans?', 'micro ?onibus', 'etilometros?',
        'frotas', 'moto ?aquaticas?',
        'placas? [a-z]{3} ?[0-9][a-z0-9]{3}',
    ]),
    ('Água e saneamento', [
        'fornecimento de agua', 'servicos? de (?:fornecimento de )?agua', 'abastecimento de agua', 'agua e (?:esgoto|saneamento)',
        'agua', 'esgot(?:o|os|amento)', 'saneamento', 'tratamento de agua', 'fossas?', 'pocos? artesianos?', 'desentupimento',
    ]),
    ('Educação e capacitação', [
        'cursos?', 'capacitac[a-z]+', 'treinamentos?', 'docentes?', 'docencia', 'professor(?:es)?', 'pareceristas?',
        'materia(?:l|is) didaticos?', 'pedagogic[oa]s?', 'livros?', '(?:acervo )?bibliografic[oa]s?', 'instrutor(?:es)?',
        'palestras?', 'formac(?:ao|oes)', 'tutoria', 'oficineiros?', 'oficioneiros?', 'aulas?', 'ensino', 'educacionais',
        'educacional', 'aprendizagem', 'cfcs?', 'orientadores',
        'materia(?:l|is) escolar(?:es)?', 'palestrantes?', 'workshops?', 'uniformes? escolar(?:es)?',
    ]),
    ('Obras e construção', [
        '(?<!mao de )obras?', 'construcao', 'materia(?:l|is) de construcao', 'pavimentacao', 'reformas?', 'edificac(?:ao|oes)',
        '(?:servicos? de )?engenharia', 'projetos? (?:executivos?|basicos?|arquitetonicos?|estrutura(?:l|is)|complementares)',
        'topografic[oa]s?', 'levantamento topografico', 'sondagens?', 'terraplen?agem', 'hidraulic[oa]s?', 'telhados?',
        'telhas(?: metalicas)?', 'pintura', 'manutenc(?:ao|oes) (?:predia(?:l|is)|de bens imoveis|em edificacoes)',
        'manutencao(?: [a-z]+){0,3} predial', 'ferragens', 'serralheria', 'casas? modula(?:r|res)', 'cimento', 'tintas?',
        '(?:recuperacao|conservacao|manutencao) de (?:estradas|rodovias)',
        'georreferenciamento', 'grades', 'portoes',
    ]),
    ('Saúde e medicamentos', [
        'medicamentos?', 'hospitala?r?(?:es)?', 'medic[oa]s?', 'farmac[a-z]+', 'laboratoria(?:l|is)', 'laboratorio', 'reagentes?',
        'exames?', 'psicolog[a-z]+', 'odontolog[a-z]+', 'enfermagem', 'fisioterap[a-z]+', 'fonoaudiolog[a-z]+',
        'terapias?', 'terapeutic[oa]s?', 'reabilitacao', 'orteses?', 'proteses?', 'opme', 'home care', 'atencao domiciliar',
        '(?:plano de |servicos? de |unidades? basicas? de )?saude', 'vacinas?', 'seringas?', 'respirador(?:es)?', 'covid ?(?:19)?',
        'mascaras? (?:facia(?:l|is)|cirurgicas?|descartave(?:l|is))', 'gases medicinais', 'oxigenio', 'hemodialise', 'dialise',
        'toxicologic[oa]s?', 'padroes analiticos', 'pediasuit', 'bobath', 'curativos?', 'cirurgi[a-z]+', 'ambulancias?',
        'analises clinicas', 'cadeiras? de rodas', 'desfibrilador(?:es)?', 'uti', 'aph',
        '(?:preparo e )?transporte de misturas', 'misturas nutritivas',
        'laboratorios',
    ]),
    ('Segurança pública', [
        'vigilancia(?: [a-z]+)?', 'seguranca (?:patrimonial|armada|desarmada|privada|eletronica|do trabalho)', 'armamentos?',
        'armas?', 'munic(?:ao|oes)', 'coletes?', 'fardamentos?', 'espingardas?', 'carabinas?', 'pistolas?', 'fuzi(?:l|s)',
        'epis?', 'equipamentos? de protecao(?: individual)?', 'cftv', 'circuito fechado', 'video ?monitoramento',
        'sistema de (?:monitoramento|seguranca|radio)', 'monitoramento (?:eletronico|de alarmes?|por cameras?)', 'alarmes?',
        'cameras?', 'extintor(?:es)?', 'incendios?', 'salvamento', 'resgate', 'controle de acesso', 'algemas?', 'spark',
        'letal', 'estandes? de tiro', 'balistic[oa]s?', 'radio ?comunica[a-z]+', 'rediocomunica[a-z]+', 'radios?',
        'transposicao de obstaculos?', 'bem te vi', 'tornozeleiras?', 'uniformes?', 'drones?',
        '(?:equipamentos? de )?seguranca predial', 'video ?monto?ramento', 'calcados', 'coturnos?', 'botas', 'cinto (?:bdu|tatico)',
    ]),
    ('Locação de imóveis', [
        '(?:locacao|aluguel|uso)(?: [a-z]+){0,3} (?:imove(?:l|is)|salas?|espacos?|galpao|galpoes|predios?|terrenos?|garagens)',
        'imove(?:l|is)', 'condomini(?:o|os|al|ais)', 'alugueis',
    ]),
    ('Transporte e logística', [
        'transportes?', 'fretes?', 'fretamentos?', 'logistica', 'passagens', 'viagens', 'correios', 'posta(?:l|is)',
        'mudancas?', 'motoboys?', 'pedagios?', 'armazenagem', 'encomendas',
        'viagem',
    ]),
    ('Material de escritório e equipamentos', [
        '(?:materia(?:l|is) de )?escritorio', 'expediente', 'grafic[oa]s?', 'papel', 'papeis', 'lampadas?', 'mobiliarios?', 'moveis',
        'cadeiras?', 'mesas?', 'ferramentas?', 'eletric[oa]s?', 'condicionador(?:es)?', 'ar condicionado', 'climatizac[a-z]+',
        'divisorias?', 'persianas?', 'eletrodomesticos?', 'eletroportateis', 'refrigerador(?:es)?', 'impressos', 'carimbos?',
        'pilhas', 'baterias?', 'utensilios', 'copa', 'cozinha', 'audio', 'televisor(?:es)?', 'ventilador(?:es)?', 'bebedouros?',
        'cartuchos?', 'envelopes?', 'fotografia', 'cinematografia',
        '(?:aparelhos? )?purificador(?:es)?(?: de agua)?', '(?:aparelhos? (?:de )?)?filtros? (?:de|para) agua', 'fitas adesivas', 'resmas',
        'armarios?', 'estantes?', 'canetas?', 'audiovisual',
    ]),
    ('Agropecuária', [
        'agricolas?', 'agropec[a-z]+', 'sementes?', 'fertilizantes?', 'mudas', 'defensivos', 'rura(?:l|is)', 'trator(?:es)?',
        'racao(?: (?:para|animal))?', 'racoes', 'equinos?', 'bovinos?', 'veterinari[oa]s?', 'animais', 'ferrageamento', 'cavalaricos?',
        'pesca', 'clinica veterinaria', 'moluscos(?: bivalves)?',
        'calcario', 'adubos?', 'fungicidas?', 'herbicidas?', 'medicamentos veterinarios',
        'medicamentos(?: [a-z]+){0,5} veterinari[oa]s?',
    ]),
    ('Meio ambiente e recursos hídricos', [
        'ambienta(?:l|is)', 'meio ambiente', 'hidrologic[oa]s?', 'hidrometeorologic[oa]s?', 'meteorologic[oa]s?', 'florest[a-z]+',
        'reflorestamento', 'recursos hidricos', 'barragens?', 'unidades? de conservacao', 'radar(?: meteorologico)?',
        'qualidade do ar',
    ]),
]) }}
{%- endmacro %}


{#- Texto pronto para as regras: lê uniforme para alunos como uniforme escolar
    (spec 056), tira a fórmula de abertura ("registro de preços
    para futura e eventual aquisição de"), o nome do órgão e, com
    so_objeto=true, tudo o que vem depois da finalidade ("para atender..."). -#}
{% macro texto_para_ramo(coluna, so_objeto=false) -%}
{%- set limpo -%}
regexp_replace(regexp_replace(regexp_replace(regexp_replace(
    ' ' || {{ sem_acento(coluna) }} || ' ',
    '[^a-z0-9]+', ' ', 'g'),
    'uniformes? para (?:os |as )?(?:alunos|estudantes|escolas)', 'uniformes escolares', 'g'),
    '(?:objetivando|visando|para|a) (?:a |as |o )?(?:(?:futuras?|eventua(?:l|is)|furuta|possive(?:l|is))(?: e| ou)? )+', ' ', 'g'),
    '(?:secretaria|fundacao|fundo|instituto|sistema|centro|escola|hospital|policia|corpo)(?: (?:estadual|catarinense|nacional))?'
    || '(?: de estado)?(?: d[aeo]s?)? (?:educacao(?: especial)?|saude|seguranca publica|administracao(?: prisional)?|infraestrutura'
    || '|assistencia social|meio ambiente|agricultura|defesa civil|bombeiros?(?: militar)?|militar|civil|prisional'
    || '|socioeducativ[oa]|unico de saude|penitenciari[oa])|policia(?: militar)? ambiental|protetor ambiental', ' orgao ', 'g')
{%- endset -%}
{%- if so_objeto -%}
regexp_replace(
    {{ limpo }},
    '(?<=[a-z]{4}.*) (?:para (?:atend|uso|utiliz|suprir|as? |os? |[a-z]+ (?:da|do|de) orgao)|destinad|conforme|de acordo'
    || '|a fim de|em atendimento|objetivando|visando|com vistas|nas? (?:unidades|dependencias)|no ambito|referente).*$', ' ')
{%- else -%}
{{ limpo }}
{%- endif -%}
{%- endmacro %}


{#- Ramos de software, que dependem de mais de um termo. -#}
{% macro ramo_de_software(texto) -%}
{%- set software = '(?:softwares?|sotwares?|sistemas? (?:de )?(?:informatizad[oa]s?|informac(?:ao|oes)|informatica|computacionais'
    ~ '|corporativos?|web|sigrh|sigef|sgpe|regin|sade|sisgesc|afis)|sisgesc|sisp|aplicativos?|web ?sites?|sites?|porta(?:l|is)'
    ~ '|bancos? de dados|sigrh|sigef|sgpe|s t|sat)' -%}
{%- set sistema = '(?:softwares?|sotwares?|sistemas?|aplicativos?|programas? (?:de|para) computador(?:es)?|sites?|portal)' -%}
{%- set produto = '(?:microsoft|office|windows|adobe|autocad|autodesk|google|g suite|oracle|power ?bi|zoom|antivirus|arcgis'
    ~ '|vmware|clickup|creative cloud|banco de precos|target gedweb|cellebrite)' -%}
case
    when {{ texto }} ~ '\m(?:ambienta(?:l|is)|instrutor(?:es)?|digitador(?:es)?|copeir[oa]s?|cftv|cameras?|telefonia|telefonicos?|bilhetagem|hardwares?|contingencia|virtualizacao|google cloud|equipamentos(?: e| de) (?:softwares?|audiovisual))\M'
        then null
    when {{ texto }} ~ '\mlicencas? (?:de )?ferramentas?\M' then 'Licenças de software'
    when {{ texto }} ~ '\mmanutencao(?: [a-z]+){0,5} desenvolvimento de (?:novas )?funcionalidades\M'
        or {{ texto }} ~ '^(?! desenvolvimento)(?: [a-z]+){0,4} suporte tecnico(?: [a-z]+){0,5} (?:{{ software }}|{{ produto }})\M' then 'Manutenção e suporte de software'
    when {{ texto }} ~ '\mfabrica de softwares?\M'
        or {{ texto }} ~ '\mdesenvolvimento(?: [a-z]+){0,3} pontos? de funcao\M'
        or {{ texto }} ~ '\m(?:desenvolvimentos?|criacao|modernizacao)(?: [a-z]+){0,5} {{ sistema }}\M'
        or {{ texto }} ~ '\mdesenvolvimentos?(?: [a-z]+){0,7} {{ software }}\M'
        then 'Desenvolvimento de software'
    when {{ texto }} !~ '\msustentacao\M'
        and (
            {{ texto }} ~ '\m(?:licencas?|licenciamentos?|subscric(?:ao|oes)|assinaturas?)(?: [a-z0-9]+){0,6} (?:{{ sistema }}|{{ produto }}|ferramenta|plataforma)\M'
            or {{ texto }} ~ '\m(?:aquisic(?:ao|oes)|compra|fornecimento|locacao|cessao)(?: [a-z0-9]+){0,3} (?:softwares?|{{ produto }})\M'
            or {{ texto }} ~ '\m(?:direito|concessao|cessao)(?: [a-z]+){0,4} uso(?: [a-z]+){0,3} {{ sistema }}\M'
            or {{ texto }} ~ '\m{{ produto }}\M' or {{ texto }} ~ '^ softwares?\M'
        )
        then 'Licenças de software'
    when {{ texto }} ~ '\m(?:manutenc(?:ao|oes)|suporte|sustentacao|atualizacao|operacao|evolucao|upgrade)(?: [a-z0-9]+){0,7} {{ software }}\M'
        then 'Manutenção e suporte de software'
end
{%- endmacro %}


{#- Consulta (chave, ramo) para uma relação com chave, sistema_origem, ds_resumo
    e ds_objeto. Ordem de leitura: o resumo até a finalidade, o resumo inteiro
    e, se ele não disser o ramo, o objeto. A mesma consulta serve ao modelo e à
    amostra rotulada do teste.

    Cada leitura só recebe o que a anterior não resolveu, e agrupa textos e
    termos iguais antes de aplicar as regras. Além de evitar trabalho repetido,
    isso mantém poucas expressões por etapa: o Postgres guarda 32 compiladas, e
    acima disso recompila todas a cada linha. -#}
{% macro classificar_ramo(relacao) -%}
{%- set ramos = termos_de_ramo() -%}
{%- set todos = [] -%}
{%- for ramo, termos in ramos %}{% do todos.extend(termos) %}{% endfor -%}
{%- set leituras = [
    ('ds_resumo', true), ('ds_resumo', false), ('left(ds_objeto, 400)', true), ('left(ds_objeto, 400)', false),
] -%}
with
{%- for coluna, so_objeto in leituras %}
{%- set n = loop.index %}
pendentes_{{ n }} as materialized (

    select
        chave,
        {{ coluna }} as original
    from {{ relacao }}
    where
        sistema_origem = 'SIGEF'
        {%- for anterior in range(1, n) %}
        and chave not in (select chave from achados_{{ anterior }})
        {%- endfor %}

),

textos_{{ n }} as materialized (

    select
        original,
        {{ texto_para_ramo('original', so_objeto=so_objeto) }} as texto
    from (select distinct original from pendentes_{{ n }}) as distintos

),

lidos_{{ n }} as materialized (

    select
        texto,
        {{ ramo_de_software('texto') }} as ramo_software,
        substring(texto from '\m(?:{{ todos | join('|') }})\M') as termo
    from (select distinct texto from textos_{{ n }}) as distintos

),

termos_{{ n }} as materialized (

    select
        termo,
        case
            {%- for ramo, termos in ramos %}
            when termo ~ '^(?:{{ termos | join('|') }})$' then '{{ ramo }}'
            {%- endfor %}
        end as ramo
    from (select distinct termo from lidos_{{ n }} where termo is not null) as distintos

),

achados_{{ n }} as materialized (

    select
        pendentes_{{ n }}.chave,
        coalesce(lidos_{{ n }}.ramo_software, termos_{{ n }}.ramo) as ramo
    from pendentes_{{ n }}
    inner join textos_{{ n }} on pendentes_{{ n }}.original = textos_{{ n }}.original
    inner join lidos_{{ n }} on textos_{{ n }}.texto = lidos_{{ n }}.texto
    left join termos_{{ n }} on lidos_{{ n }}.termo = termos_{{ n }}.termo
    where coalesce(lidos_{{ n }}.ramo_software, termos_{{ n }}.ramo) is not null

),
{% endfor %}
achados as (
    {% for _ in leituras %}
    select * from achados_{{ loop.index }}
    {{ 'union all' if not loop.last }}
    {%- endfor %}
)

select
    base.chave,
    case
        when base.sistema_origem = 'SICOP' then 'Obras e construção'
        else coalesce(achados.ramo, 'Outros')
    end as ramo
from {{ relacao }} as base
left join achados on base.chave = achados.chave
{%- endmacro %}
