{% macro classificar_ramo_atividade(column_name) -%}
case
    -- ── Tecnologia da Informação ─────────────────────────────────────────
    when lower({{ column_name }}) like '%desenvolvimento de software%'
      or lower({{ column_name }}) like '%desenvolvimento de sistema%'
        then 'TI - Desenvolvimento de Software'

    when lower({{ column_name }}) like '%manutenção de software%'
      or lower({{ column_name }}) like '%manutencao de software%'
      or (lower({{ column_name }}) like '%sustentação%'
          and lower({{ column_name }}) like '%software%')
      or ((lower({{ column_name }}) like '%suporte técnico%'
           or lower({{ column_name }}) like '%suporte tecnico%'
           or lower({{ column_name }}) like '%manutenção corretiva%'
           or lower({{ column_name }}) like '%manutencao corretiva%')
          and (lower({{ column_name }}) like '%software%'
               or lower({{ column_name }}) like '%sistema%'
               or lower({{ column_name }}) like '%informát%'
               or lower({{ column_name }}) like '%informat%'
               or lower({{ column_name }}) like '%tecnologia%'))
      or lower({{ column_name }}) like '%sigrh%'
      or lower({{ column_name }}) like '%sigef%'
      or lower({{ column_name }}) like '%sistema integrado%'
      or lower({{ column_name }}) like '%manutenção evolutiva%'
      or lower({{ column_name }}) like '%manutencao evolutiva%'
      or lower({{ column_name }}) like '%manutenção adaptativa%'
      or lower({{ column_name }}) like '%manutencao adaptativa%'
        then 'TI - Manutenção e Suporte'

    when (lower({{ column_name }}) like '%licenciamento%'
          or lower({{ column_name }}) like '%licença%'
          or lower({{ column_name }}) like '%licenca%')
      and not (lower({{ column_name }}) like '%ambient%'
               or lower({{ column_name }}) like '%veíc%'
               or lower({{ column_name }}) like '%veic%')
        then 'TI - Licenciamento de Software'

    when lower({{ column_name }}) like '%software%'
      or lower({{ column_name }}) like '%tecnologia%'
      or lower({{ column_name }}) like '%informática%'
      or lower({{ column_name }}) like '%informatica%'
      or lower({{ column_name }}) like '%computador%'
      or lower({{ column_name }}) like '%smartphone%'
      or lower({{ column_name }}) like '%plataforma%'
      or lower({{ column_name }}) like '%aplicativo%'
        then 'TI - Geral'

    -- ── Combustíveis e Energia ───────────────────────────────────────────
    when lower({{ column_name }}) like '%combustível%'
      or lower({{ column_name }}) like '%combustivel%'
      or lower({{ column_name }}) like '%combust%'
      or lower({{ column_name }}) like '%gasolina%'
      or lower({{ column_name }}) like '%lubrificante%'
      or lower({{ column_name }}) like '%diesel%'
      or lower({{ column_name }}) like '%gás glp%'
      or lower({{ column_name }}) like '%gas glp%'
      or lower({{ column_name }}) like '%glp%'
      or lower({{ column_name }}) like '%energia elétrica%'
      or lower({{ column_name }}) like '%energia eletrica%'
        then 'Combustíveis e Energia'

    -- ── Alimentação ──────────────────────────────────────────────────────
    when lower({{ column_name }}) like '%alimenta%'
      or lower({{ column_name }}) like '%refeição%'
      or lower({{ column_name }}) like '%refeicao%'
      or lower({{ column_name }}) like '%gênero alimentício%'
      or lower({{ column_name }}) like '%genero alimenticio%'
      or lower({{ column_name }}) like '%gêneros alimentícios%'
      or lower({{ column_name }}) like '%generos alimenticios%'
      or lower({{ column_name }}) like '%merenda%'
      or lower({{ column_name }}) like '%pnae%'
      or lower({{ column_name }}) like '%agua mineral%'
      or lower({{ column_name }}) like '%água mineral%'
      or lower({{ column_name }}) ~ '\mra[cç][aã]o\M'
        then 'Alimentação'

    -- ── Limpeza e Higiene ────────────────────────────────────────────────
    when lower({{ column_name }}) like '%limpeza%'
      or lower({{ column_name }}) like '%higiene%'
      or lower({{ column_name }}) like '%saneante%'
        then 'Limpeza e Higiene'

    -- ── Veículos e Manutenção ────────────────────────────────────────────
    when lower({{ column_name }}) like '%veículo%'
      or lower({{ column_name }}) like '%veiculo%'
      or lower({{ column_name }}) like '%viatura%'
      or lower({{ column_name }}) like '%pneu%'
      or ((lower({{ column_name }}) like '%peça%'
           or lower({{ column_name }}) like '%revisão%')
          and (lower({{ column_name }}) like '%veíc%'
               or lower({{ column_name }}) like '%veic%'
               or lower({{ column_name }}) like '%viatura%'
               or lower({{ column_name }}) like '%frota%'
               or lower({{ column_name }}) like '%automot%'
               or lower({{ column_name }}) like '%caminh%'
               or lower({{ column_name }}) like '%ônibus%'
               or lower({{ column_name }}) like '%onibus%'
               or lower({{ column_name }}) like '%motocicl%'))
      or lower({{ column_name }}) like '%aferição%'
      or lower({{ column_name }}) like '%afericao%'
      or lower({{ column_name }}) like '%etilômetro%'
      or lower({{ column_name }}) like '%etilometro%'
        then 'Veículos e Manutenção'

    -- ── Obras e Construção ───────────────────────────────────────────────
    when lower({{ column_name }}) ~ '\mobras?\M'
      or lower({{ column_name }}) like '%construção%'
      or lower({{ column_name }}) like '%construcao%'
      or lower({{ column_name }}) like '%pavimentação%'
      or lower({{ column_name }}) like '%pavimentacao%'
      or lower({{ column_name }}) like '%reforma%'
      or lower({{ column_name }}) like '%edificação%'
      or lower({{ column_name }}) like '%edificacao%'
      or lower({{ column_name }}) like '%hidráulico%'
      or lower({{ column_name }}) like '%hidraulico%'
        then 'Obras e Construção'

    -- ── Água e Saneamento ────────────────────────────────────────────────
    when lower({{ column_name }}) ~ '\m[aá]guas?\M'
      or lower({{ column_name }}) like '%esgoto%'
      or lower({{ column_name }}) like '%saneamento%'
        then 'Água e Saneamento'

    -- ── Educação e Capacitação ───────────────────────────────────────────
    when lower({{ column_name }}) like '%educação%'
      or lower({{ column_name }}) like '%educacao%'
      or lower({{ column_name }}) like '%ensino%'
      or lower({{ column_name }}) like '%escola%'
      or lower({{ column_name }}) like '%capacitação%'
      or lower({{ column_name }}) like '%capacitacao%'
      or lower({{ column_name }}) like '%treinamento%'
      or lower({{ column_name }}) like '%acervo bibliográfico%'
      or lower({{ column_name }}) like '%acervo bibliografico%'
        then 'Educação e Capacitação'

    -- ── Saúde e Medicamentos ─────────────────────────────────────────────
    when lower({{ column_name }}) like '%saúde%'
      or lower({{ column_name }}) like '%saude%'
      or lower({{ column_name }}) like '%medicamento%'
      or lower({{ column_name }}) like '%hospitalar%'
      or lower({{ column_name }}) like '%médico%'
      or lower({{ column_name }}) like '%medico%'
      or lower({{ column_name }}) like '%farmac%'
      or lower({{ column_name }}) like '%laboratorial%'
      or lower({{ column_name }}) like '%exame%'
      or lower({{ column_name }}) like '%psicologia%'
      or lower({{ column_name }}) like '%odontolog%'
      or lower({{ column_name }}) like '%enfermagem%'
        then 'Saúde e Medicamentos'

    -- ── Segurança Pública ────────────────────────────────────────────────
    when lower({{ column_name }}) like '%segurança%'
      or lower({{ column_name }}) like '%seguranca%'
      or lower({{ column_name }}) like '%armamento%'
      or lower({{ column_name }}) like '%vigilância%'
      or lower({{ column_name }}) like '%vigilancia%'
      or lower({{ column_name }}) like '%fardamento%'
      or lower({{ column_name }}) like '%espingarda%'
      or lower({{ column_name }}) ~ '\mepis?\M'
      or lower({{ column_name }}) like '%equipamento de proteção%'
      or lower({{ column_name }}) like '%equipamento de protecao%'
        then 'Segurança Pública'

    -- ── Locação de Imóveis ───────────────────────────────────────────────
    when lower({{ column_name }}) like '%locação%'
      or lower({{ column_name }}) like '%locacao%'
      or lower({{ column_name }}) like '%aluguel%'
      or lower({{ column_name }}) like '%imóvel%'
      or lower({{ column_name }}) like '%imovel%'
        then 'Locação de Imóveis'

    -- ── Transporte e Logística ───────────────────────────────────────────
    when lower({{ column_name }}) like '%transporte%'
      or lower({{ column_name }}) like '%frete%'
      or lower({{ column_name }}) like '%logística%'
      or lower({{ column_name }}) like '%logistica%'
        then 'Transporte e Logística'

    -- ── Material de Escritório e Equipamentos ────────────────────────────
    when lower({{ column_name }}) like '%escritório%'
      or lower({{ column_name }}) like '%escritorio%'
      or lower({{ column_name }}) like '%expediente%'
      or lower({{ column_name }}) like '%material gráfico%'
      or lower({{ column_name }}) like '%material grafico%'
      or lower({{ column_name }}) like '%lâmpada%'
      or lower({{ column_name }}) like '%lampada%'
      or lower({{ column_name }}) like '%papel a4%'
      or lower({{ column_name }}) like '%mobiliário%'
      or lower({{ column_name }}) like '%mobiliario%'
      or lower({{ column_name }}) like '%cadeira%'
      or lower({{ column_name }}) like '%ferramenta%'
      or lower({{ column_name }}) like '%material elétrico%'
      or lower({{ column_name }}) like '%material eletrico%'
        then 'Material de Escritório e Equipamentos'

    -- ── Agropecuária ─────────────────────────────────────────────────────
    when lower({{ column_name }}) like '%agrícola%'
      or lower({{ column_name }}) like '%agricola%'
      or lower({{ column_name }}) like '%agropec%'
      or lower({{ column_name }}) like '%insumo agrícola%'
      or lower({{ column_name }}) like '%insumo agricola%'
      or lower({{ column_name }}) like '%epagri%'
      or lower({{ column_name }}) like '%agricultura familiar%'
        then 'Agropecuária'

    -- ── Meio Ambiente e Recursos Hídricos ────────────────────────────────
    when lower({{ column_name }}) like '%meio ambiente%'
      or lower({{ column_name }}) like '%hidrológico%'
      or lower({{ column_name }}) like '%hidrologico%'
      or lower({{ column_name }}) like '%hidrometeorológico%'
      or lower({{ column_name }}) like '%hidrometeorologico%'
      or lower({{ column_name }}) like '%ambiental%'
        then 'Meio Ambiente e Recursos Hídricos'

    else 'Outros'
end
{%- endmacro %}
