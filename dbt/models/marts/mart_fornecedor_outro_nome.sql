{{ config(indexes=[{'columns': ['cod_fornecedor', 'nm_contratado'], 'unique': true}]) }}

-- ─────────────────────────────────────────────────────────────────────────────
-- mart_fornecedor_outro_nome.sql
-- Nomes que a fonte publica com o CNPJ de uma empresa e que não parecem variação
-- do nome dela (spec 053): nenhuma palavra própria em comum com o nome em uso, nem
-- parecida (mesmo começo, uma letra trocada no meio ou só o espaço diferente).
-- Pode ser troca de razão social ou CNPJ repetido na fonte; o site só avisa.
-- ─────────────────────────────────────────────────────────────────────────────

{% set comuns = [
    'ltda', 'ltdda', 'me', 'epp', 'eireli', 'eirelli', 'sa', 'cia', 'mei', 'spe', 'inc',
    'e', 'de', 'da', 'do', 'das', 'dos', 'em', 'para', 'com', 'filhos', 'filho',
    'recuperacao', 'judicial', 'falida', 'brasil', 'sul', 'santa', 'catarina', 'sao', 'sc', 'grupo',
    'comercio', 'comercial', 'comerciais', 'industria', 'industrial', 'distribuidora', 'importacao', 'exportacao',
    'servico', 'servicos', 'prestadora', 'construtora', 'construcao', 'construcoes', 'constructions',
    'incorporadora', 'empreiteira', 'empreendimentos', 'engenharia', 'arquitetura', 'urbanismo', 'projetos', 'obras',
    'mao', 'obra', 'instaladora', 'instalacao', 'instalacoes', 'eletrica', 'eletricas', 'eletrico', 'eletricos',
    'pavimentacao', 'pavimentacoes', 'terraplenagem', 'saneamento', 'infraestrutura', 'transportes', 'transporte',
    'materiais', 'material', 'produtos', 'equipamentos', 'solucoes', 'tecnologia', 'sistemas', 'informatica',
    'administracao', 'administradora', 'representacoes', 'consultoria', 'manutencao', 'reformas', 'moveis',
    'alimentos', 'alimentacao', 'medicamentos', 'hospitalar', 'hospitalares', 'seguranca', 'execucao',
    'servicos', 'especializados', 'tecnicos', 'gestao', 'sociedade', 'associacao', 'instituto', 'fundacao',
    'empresa', 'geral', 'gerais', 'nacional', 'consorcio', 'posto', 'auto', 'casa', 'nova', 'novo',
] %}

with nomes as (

    select
        cod_fornecedor,
        nm_contratado,
        count(*) as qt_registros,
        count(*) filter (where fl_conta_no_total and not fl_depois_do_corte) as qt_contratos,
        coalesce(sum(vl_original) filter (where fl_conta_no_total and not fl_depois_do_corte), 0) as vl_original
    from {{ ref('mart_contrato') }}
    where raiz_cnpj is not null
    group by cod_fornecedor, nm_contratado

),

palavras as (

    select
        nomes.cod_fornecedor,
        nomes.nm_contratado,
        nomes.nm_contratado = fornecedor.nm_fornecedor as fl_em_uso,
        palavra.texto,
        string_agg(palavra.texto, '') over (
            partition by nomes.cod_fornecedor, nomes.nm_contratado
            order by palavra.ordem asc
            rows between unbounded preceding and unbounded following
        ) as nome_junto
    from nomes
    inner join {{ ref('mart_fornecedor') }} as fornecedor
        on nomes.cod_fornecedor = fornecedor.cod_fornecedor
    cross join lateral
        regexp_split_to_table({{ sem_acento('nomes.nm_contratado') }}, '[^a-z0-9]+') with ordinality as palavra (texto, ordem)
    where
        palavra.texto <> ''
        and palavra.texto not in ('{{ comuns | join("', '") }}')

)

select nomes.*
from nomes
where
    exists (
        select 1
        from palavras
        where
            palavras.cod_fornecedor = nomes.cod_fornecedor
            and palavras.nm_contratado = nomes.nm_contratado
            and not palavras.fl_em_uso
            and length(palavras.texto) > 1
    )
    and exists (
        select 1
        from palavras
        where
            palavras.cod_fornecedor = nomes.cod_fornecedor
            and palavras.fl_em_uso
            and length(palavras.texto) > 1
    )
    and not exists (
        select 1
        from palavras as do_nome
        inner join palavras as em_uso
            on do_nome.cod_fornecedor = em_uso.cod_fornecedor
            and em_uso.fl_em_uso
            and (
                (do_nome.texto = em_uso.texto and length(do_nome.texto) > 1)
                or (left(do_nome.texto, 4) = left(em_uso.texto, 4) and length(left(em_uso.texto, 4)) = 4)
                or (
                    length(do_nome.texto) = length(em_uso.texto)
                    and length(do_nome.texto) > 5
                    and left(do_nome.texto, 3) = left(em_uso.texto, 3)
                    and right(do_nome.texto, 3) = right(em_uso.texto, 3)
                )
                or (length(em_uso.nome_junto) > 3 and strpos(do_nome.nome_junto, em_uso.nome_junto) > 0)
                or (length(do_nome.nome_junto) > 3 and strpos(em_uso.nome_junto, do_nome.nome_junto) > 0)
            )
        where
            do_nome.cod_fornecedor = nomes.cod_fornecedor
            and do_nome.nm_contratado = nomes.nm_contratado
    )
