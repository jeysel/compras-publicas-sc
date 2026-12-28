-- ─────────────────────────────────────────────────────────────────────────────
-- stg_contratos_chave.sql
-- Unidade gestora e número de todos os registros da base, também os anteriores a
-- 2016, que o site não mostra. Serve para ligar empenhos e pagamentos (spec 055):
-- sem os antigos, um pagamento deles pareceria sem contrato.
-- ─────────────────────────────────────────────────────────────────────────────

select
    cdunidadegestora::varchar as cod_unidade_gestora,
    nucontrato::varchar as nu_contrato,
    count(distinct coalesce(cdgestao::varchar, '')) as qt_gestoes
from {{ source('raw', 'contratos') }}
group by cdunidadegestora, nucontrato
