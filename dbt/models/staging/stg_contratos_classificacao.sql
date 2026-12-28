-- ─────────────────────────────────────────────────────────────────────────────
-- stg_contratos_classificacao.sql
-- Código da classificação oficial de cada contrato do SIGEF, lido da lista do
-- Portal da Transparência (spec 056). Vale a leitura mais recente. Vazio enquanto
-- não houver carga.
-- ─────────────────────────────────────────────────────────────────────────────

with lidos as (

    {{ tabela_da_carga('contratos_classificacao', {
        'cod_unidade_gestora': 'varchar',
        'cod_gestao': 'varchar',
        'nu_contrato': 'varchar',
        'cod_classificacao': 'varchar',
        'dt_leitura': 'date',
    }) }}

)

select distinct on (cod_unidade_gestora, nu_contrato)
    cod_unidade_gestora,
    nu_contrato,
    cod_classificacao,
    dt_leitura
from lidos
order by cod_unidade_gestora asc, nu_contrato asc, dt_leitura desc, cod_gestao asc
