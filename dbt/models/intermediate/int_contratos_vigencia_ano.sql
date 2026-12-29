-- ─────────────────────────────────────────────────────────────────────────────
-- int_contratos_vigencia_ano.sql
-- Uma linha por contrato e por ano em que a vigência publicada passa, entre os
-- contratos que entram nas somas (spec 059). A vigência vai de dt_inicio a
-- dt_fim_atual ou, sem ele, a dt_fim.
-- Fica fora quem não tem data, tem o fim antes do início ou mais de 50 anos de
-- vigência (erro de digitação, o mesmo limite de mart_contrato), e quem só começa
-- depois do corte. Contrato encerrado antes do prazo segue até o fim publicado:
-- a fonte não traz a data do encerramento.
-- ─────────────────────────────────────────────────────────────────────────────

with contratos as (

    {{ contratos_das_somas() }}

),

vigencias as (

    select
        cod_unidade_gestora,
        nu_contrato,
        cod_fornecedor,
        dt_inicio,
        coalesce(dt_fim_atual, dt_fim) as dt_fim_vigencia
    from contratos

)

select
    vigencias.cod_unidade_gestora,
    vigencias.nu_contrato,
    vigencias.cod_fornecedor,
    anos.ano
from vigencias
cross join {{ ref('mart_corte') }} as corte
cross join lateral generate_series(
    extract(year from vigencias.dt_inicio)::integer,
    least(extract(year from vigencias.dt_fim_vigencia)::integer, corte.ano_corte)
) as anos (ano)
where
    vigencias.dt_fim_vigencia >= vigencias.dt_inicio
    and vigencias.dt_fim_vigencia <= vigencias.dt_inicio + interval '50 years'
    and vigencias.dt_inicio <= corte.dt_corte
