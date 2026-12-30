-- ─────────────────────────────────────────────────────────────────────────────
-- int_contratos_vigencia_ano.sql
-- Uma linha por contrato e por ano em que a vigência publicada passa, entre os
-- contratos que entram nas somas (spec 059). A vigência vai de dt_inicio a
-- dt_fim_atual ou, sem ele, a dt_fim.
-- Fica fora quem não tem data, tem o fim antes do início ou mais de 50 anos de
-- vigência (erro de digitação, o mesmo limite de mart_contrato), e quem só começa
-- depois da data dos dados do seu sistema (spec 057, R49). Na virada, o ano novo
-- entra para o sistema que já tem dados dele. Contrato encerrado antes do prazo segue até o fim publicado:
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
        coalesce(dt_fim_atual, dt_fim) as dt_fim_vigencia,
        corte.ano_corte,
        case
            when sistema_origem = 'SICOP' then corte.dt_carga_sicop
            else corte.dt_carga_sigef
        end as dt_carga_sistema
    from contratos
    cross join {{ ref('mart_corte') }} as corte

)

select
    vigencias.cod_unidade_gestora,
    vigencias.nu_contrato,
    vigencias.cod_fornecedor,
    anos.ano
from vigencias
cross join lateral generate_series(
    extract(year from vigencias.dt_inicio)::integer,
    least(
        extract(year from vigencias.dt_fim_vigencia)::integer,
        greatest(vigencias.ano_corte, extract(year from vigencias.dt_carga_sistema)::integer)
    )
) as anos (ano)
where
    vigencias.dt_fim_vigencia >= vigencias.dt_inicio
    and vigencias.dt_fim_vigencia <= vigencias.dt_inicio + interval '50 years'
    and vigencias.dt_inicio <= vigencias.dt_carga_sistema
