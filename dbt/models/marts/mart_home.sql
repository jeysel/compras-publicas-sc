{{ config(indexes=[{'columns': ['bloco', 'ordem'], 'unique': true}]) }}

-- ─────────────────────────────────────────────────────────────────────────────
-- mart_home.sql
-- Tudo o que a página inicial mostra, em poucas linhas prontas (spec 051):
--   total     ano do corte e o mesmo período do ano anterior
--   faixa     contratos do ano por faixa de valor
--   orgao     os dez órgãos com maior soma no ano
--   destaque  maior contrato e maior fornecedor do ano; maior aumento da base.
--             O aumento que vem quase todo de uma alteração só, com pagamento
--             muito abaixo do valor atual, fica na lista e não vira destaque
-- vl_original é a soma do valor que conta (vl_conta de mart_contrato).
-- ─────────────────────────────────────────────────────────────────────────────

with contratos as materialized (

    {{ contratos_das_somas() }}

),

anos as (

    select
        contratos.*,
        contratos.ano_assinatura = corte.ano_corte as fl_ano,
        contratos.ano_assinatura = corte.ano_corte - 1 and contratos.fl_mesmo_periodo as fl_ano_anterior,
        -- 100 mil exatos ficam na primeira faixa; 10 milhões exatos, na última
        case
            when contratos.vl_conta <= 100000 then 1
            when contratos.vl_conta < 1000000 then 2
            when contratos.vl_conta < 10000000 then 3
            when contratos.vl_conta >= 10000000 then 4
        end as ordem_faixa
    from contratos
    cross join {{ ref('mart_corte') }} as corte

),

total as (

    select
        'total' as bloco,
        1 as ordem,
        'todos' as chave,
        'Todos os contratos' as rotulo,
        count(*) filter (where fl_ano) as qt_contratos,
        sum(vl_conta) filter (where fl_ano) as vl_original,
        count(*) filter (where fl_ano_anterior) as qt_ano_anterior,
        sum(vl_conta) filter (where fl_ano_anterior) as vl_ano_anterior,
        round((percentile_cont(0.5) within group (order by vl_conta) filter (where fl_ano))::numeric, 2)
            as vl_mediana
    from anos

),

faixas as (

    select
        'faixa' as bloco,
        limites.ordem,
        limites.chave,
        limites.rotulo,
        count(*) filter (where anos.fl_ano) as qt_contratos,
        coalesce(sum(anos.vl_conta) filter (where anos.fl_ano), 0) as vl_original,
        count(*) filter (where anos.fl_ano_anterior) as qt_ano_anterior,
        coalesce(sum(anos.vl_conta) filter (where anos.fl_ano_anterior), 0) as vl_ano_anterior
    from (
        values
        (1, 'ate-100-mil', 'Até R$ 100 mil'),
        (2, 'de-100-mil-a-1-milhao', 'De R$ 100 mil a R$ 1 milhão'),
        (3, 'de-1-a-10-milhoes', 'De R$ 1 milhão a R$ 10 milhões'),
        (4, 'a-partir-de-10-milhoes', 'R$ 10 milhões ou mais')
    ) as limites (ordem, chave, rotulo)
    left join anos on limites.ordem = anos.ordem_faixa
    group by limites.ordem, limites.chave, limites.rotulo

),

orgaos as (

    select
        'orgao' as bloco,
        row_number() over (
            order by sum(vl_conta) filter (where fl_ano) desc nulls last, cod_unidade_gestora
        ) as ordem,
        cod_unidade_gestora as chave,
        max(nm_orgao) as rotulo,
        count(*) filter (where fl_ano) as qt_contratos,
        sum(vl_conta) filter (where fl_ano) as vl_original,
        count(*) filter (where fl_ano_anterior) as qt_ano_anterior,
        coalesce(sum(vl_conta) filter (where fl_ano_anterior), 0) as vl_ano_anterior,
        max(slug_orgao) as slug_orgao
    from anos
    group by cod_unidade_gestora

),

maior_contrato as (

    select
        cod_unidade_gestora || '|' || nu_contrato as chave,
        nm_contratado as rotulo,
        1 as qt_contratos,
        vl_conta as vl_original,
        slug_orgao,
        slug_contrato
    from anos
    where fl_ano and vl_conta is not null
    order by vl_conta desc, nu_contrato asc
    limit 1

),

maior_fornecedor as (

    select
        fornecedor_ano.cod_fornecedor as chave,
        fornecedor.nm_fornecedor as rotulo,
        fornecedor_ano.qt_contratos,
        fornecedor_ano.vl_original
    from {{ ref('mart_fornecedor_ano') }} as fornecedor_ano
    inner join {{ ref('mart_fornecedor') }} as fornecedor
        on fornecedor_ano.cod_fornecedor = fornecedor.cod_fornecedor
    where fornecedor_ano.fl_incompleto
    order by fornecedor_ano.vl_original desc nulls last, fornecedor_ano.cod_fornecedor asc
    limit 1

),

maior_aumento as (

    select
        cod_unidade_gestora || '|' || nu_contrato as chave,
        nm_contratado as rotulo,
        vl_original,
        vl_diferenca,
        slug_orgao,
        slug_contrato
    from anos
    where vl_diferenca > 0 and not fl_alteracao_unica
    order by vl_diferenca desc, nu_contrato asc
    limit 1

),

linhas as (

    select
        bloco, ordem, chave, rotulo, qt_contratos, vl_original, qt_ano_anterior, vl_ano_anterior, vl_mediana,
        null::numeric as vl_diferenca, null as slug_orgao, null as slug_contrato
    from total

    union all

    select
        bloco, ordem, chave, rotulo, qt_contratos, vl_original, qt_ano_anterior, vl_ano_anterior,
        null, null, null, null
    from faixas

    union all

    select
        bloco, ordem, chave, rotulo, qt_contratos, vl_original, qt_ano_anterior, vl_ano_anterior,
        null, null, slug_orgao, null
    from orgaos
    where ordem <= 10 and qt_contratos > 0

    union all

    select
        'destaque', 1, chave, rotulo, qt_contratos, vl_original, null, null, null, null, slug_orgao, slug_contrato
    from maior_contrato

    union all

    select
        'destaque', 2, chave, rotulo, qt_contratos, vl_original, null, null, null, null, null, null
    from maior_fornecedor

    union all

    select
        'destaque', 3, chave, rotulo, 1, vl_original, null, null, null, vl_diferenca, slug_orgao, slug_contrato
    from maior_aumento

)

select
    linhas.*,
    case
        when linhas.bloco = 'destaque'
            then (array['maior_contrato', 'maior_fornecedor', 'maior_aumento'])[linhas.ordem]
    end as tipo_destaque,
    conferencia.texto as ds_conferencia,
    conferencia.fonte as fonte_conferencia,
    conferencia.url_fonte as url_conferencia,
    conferencia.dt_conferencia
from linhas
left join {{ ref('mart_conferencia') }} as conferencia
    on linhas.bloco = 'destaque'
    and linhas.chave = conferencia.chave
    and conferencia.tipo = (array['maior_contrato', 'maior_fornecedor', 'maior_aumento'])[linhas.ordem]
