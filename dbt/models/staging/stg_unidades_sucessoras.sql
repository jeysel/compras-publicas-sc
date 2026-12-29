-- ─────────────────────────────────────────────────────────────────────────────
-- stg_unidades_sucessoras.sql
-- Lista versionada de pares de unidades gestoras que transferiram contratos em
-- reformas administrativas do Estado de Santa Catarina (spec 062).
-- Só entra par comprovado por lei/decreto estadual ou por ao menos 3 contratos
-- idênticos nas duas unidades.
-- ─────────────────────────────────────────────────────────────────────────────

{% set pares = [
    ('160091', '410012', '2019-2020', 'LC 741/2019; 4 pares iguais (FMSP -> DETRAN Casa Civil)'),
    ('410012', '160020', '2022', 'LC 800/2022; 31 pares iguais (DETRAN Casa Civil -> DETRAN SSP)'),
    ('410011', '270032', '2021-2022', 'LC 784/2021; 21 pares iguais (SANTUR Casa Civil -> SDE)'),
    ('270032', '320001', '2023-2024', 'LC 800/2022; 17 pares iguais incl. 11 obras SICOP (SANTUR -> SETUR)'),
    ('230022', '410009', '2019-2020', 'LC 741/2019 (FCC SOL -> Casa Civil)'),
    ('410009', '270033', '2022', 'LC 784/2021; 23 pares iguais (FCC Casa Civil -> SDE)'),
    ('270033', '410070', '2023-2024', 'LC 800/2022; 6 pares iguais (FCC SDE -> Casa Civil)'),
    ('230021', '410010', '2019-2020', 'LC 741/2019 (FESPORTE SOL -> Casa Civil)'),
    ('410010', '270034', '2022', 'LC 784/2021; 10 pares iguais (FESPORTE Casa Civil -> SDE)'),
    ('270034', '410073', '2023-2024', 'LC 800/2022 (FESPORTE SDE -> Casa Civil)'),
    ('550091', '410092', '2019-2020', 'LC 741/2019; 5 pares iguais (Fundo Defesa Civil SDC -> Casa Civil)'),
    ('410092', '350091', '2023-2024', 'LC 800/2022; 5 pares iguais (Fundo Defesa Civil Casa Civil -> SPDC)'),
    ('270024', '280024', '2023-2024', 'LC 800/2022; 6 pares iguais (FAPESC SDE -> SCTI)'),
    ('270021', '330021', '2023-2024', 'LC 800/2022; 7 pares iguais (IMA SDE -> SEMAE)'),
    ('270029', '410069', '2023-2024', 'LC 800/2022; 8 pares iguais (ARESC SDE -> Casa Civil)'),
    ('410013', '340001', '2023-2024', 'LC 800/2022; 4 pares iguais (SEC Casa Civil -> SEC)'),
    ('530025', '530001', '2019-2020', 'LC 741/2019 (extinção DEINFRA -> incorporação SIE)'),
    ('920021', '270030', '2016-2017', '12 pares iguais (Porto de São Francisco do Sul)'),
    ('810001', '410048', '2016-2017', 'LC 675/2016; 6 pares iguais (SDR -> ADR)')
] %}

select
    cod_unidade_origem::varchar as cod_unidade_origem,
    cod_unidade_destino::varchar as cod_unidade_destino,
    periodo::text as periodo,
    prova::text as prova
from (
    values
    {%- for orig, dest, periodo, prova in pares %}
    ('{{ orig }}', '{{ dest }}', '{{ periodo }}', '{{ prova }}'){{ ',' if not loop.last }}
    {%- endfor %}
) as t (cod_unidade_origem, cod_unidade_destino, periodo, prova)
