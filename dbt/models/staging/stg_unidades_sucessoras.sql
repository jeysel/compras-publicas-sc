-- ─────────────────────────────────────────────────────────────────────────────
-- stg_unidades_sucessoras.sql
-- Lista versionada de pares de unidades gestoras que transferiram contratos em
-- reorganizações administrativas do Estado de Santa Catarina (spec 062).
-- Só entra par com lei oficial conferida na fonte ou ao menos 3 contratos em
-- comum entre as duas unidades.
-- ─────────────────────────────────────────────────────────────────────────────

{% set pares = [
    ('160091', '410012', '2019-2020', '9 contratos em comum (FMSP -> DETRAN Casa Civil)'),
    ('410012', '160020', '2022', '30 contratos em comum (DETRAN Casa Civil -> DETRAN SSP)'),
    ('410011', '270032', '2021-2022', '20 contratos em comum (SANTUR Casa Civil -> SDE)'),
    ('270032', '320001', '2023-2024', '26 contratos em comum incl. 11 obras SICOP (SANTUR -> SETUR)'),
    ('230022', '410009', '2019-2020', '6 contratos em comum (FCC SOL -> Casa Civil)'),
    ('410009', '270033', '2022', '19 contratos em comum (FCC Casa Civil -> SDE)'),
    ('270033', '410070', '2023-2024', '19 contratos em comum (FCC SDE -> Casa Civil)'),
    ('230021', '410010', '2019-2020', '6 contratos em comum (FESPORTE SOL -> Casa Civil)'),
    ('410010', '270034', '2022', '9 contratos em comum (FESPORTE Casa Civil -> SDE)'),
    ('270034', '410073', '2023-2024', '6 contratos em comum (FESPORTE SDE -> Casa Civil)'),
    ('550091', '410092', '2019-2020', '17 contratos em comum (Fundo Defesa Civil SDC -> Casa Civil)'),
    ('410092', '350091', '2023-2024', '22 contratos em comum (Fundo Defesa Civil Casa Civil -> SPDC)'),
    ('270024', '280024', '2023-2024', '10 contratos em comum (FAPESC SDE -> SCTI)'),
    ('270021', '330021', '2023-2024', '28 contratos em comum (IMA SDE -> SEMAE)'),
    ('270029', '410069', '2023-2024', '12 contratos em comum (ARESC SDE -> Casa Civil)'),
    ('410013', '340001', '2023-2024', '6 contratos em comum (SEC Casa Civil -> SEC)'),
    ('530025', '530001', '2019-2020', '3 contratos em comum (DEINFRA -> SIE)'),
    ('920021', '270030', '2016-2017', '10 contratos em comum (Porto de São Francisco do Sul)')
] %}

{% set decisoes = adapter.get_relation(
    database=target.database, schema='control', identifier='unidades_sucessoras_decisao'
) if execute else none %}

with todos as (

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
    {% if decisoes is not none %}

    union all

    select
        cod_unidade_origem::varchar,
        cod_unidade_destino::varchar,
        coalesce(periodo, '')::text,
        coalesce(prova, '')::text
    from {{ decisoes }}
    where decisao = 'sim'
    {% endif %}

)

select distinct on (cod_unidade_origem, cod_unidade_destino)
    cod_unidade_origem,
    cod_unidade_destino,
    periodo,
    prova
from todos
order by cod_unidade_origem asc, cod_unidade_destino asc
