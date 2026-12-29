{{ config(severity='warn') }}

-- Avisa quando surge um nome novo de modalidade na fonte que cai no fallback
-- "Outras formas" da macro forma_contratacao (spec 063).

select distinct nm_modalidade
from {{ ref('mart_contrato') }}
where not {{ forma_contratacao_conhecida('nm_modalidade') }}
