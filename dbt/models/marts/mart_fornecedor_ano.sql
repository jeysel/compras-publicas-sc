{{ config(indexes=[
    {'columns': ['cod_fornecedor', 'ano'], 'unique': true},
    {'columns': ['ano', 'vl_original']}
]) }}

-- ─────────────────────────────────────────────────────────────────────────────
-- mart_fornecedor_ano.sql
-- Totais de cada fornecedor por ano, juntando matriz e filiais pela raiz do CNPJ
-- (spec 051). Pessoa física fica fora.
-- ─────────────────────────────────────────────────────────────────────────────

with contratos as (

    {{ contratos_das_somas('contratos.fl_conta_no_total and contratos.cod_fornecedor is not null') }}

)

select
    cod_fornecedor,
    ano_assinatura as ano,
    fl_incompleto,
    count(*) as qt_contratos,
    sum(vl_conta) as vl_original,
    count(distinct cod_unidade_gestora) as qt_orgaos,
    min(dt_assinatura) as dt_primeira_assinatura,
    -- Bens e serviços (spec 058)
    count(*) filter (where fl_bens_servicos) as qt_bens_servicos,
    coalesce(sum(vl_conta) filter (where fl_bens_servicos), 0) as vl_bens_servicos,
    coalesce(sum(vl_equivalente), 0) as vl_equivalente,
    count(*) filter (where fl_bens_servicos and not fl_prazo_confirmado) as qt_prazo_nao_confirmado
from contratos
group by cod_fornecedor, ano_assinatura, fl_incompleto
