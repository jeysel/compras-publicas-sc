-- Registros de unidades gestoras ou gestões diferentes nunca são o mesmo contrato:
-- a numeração se repete entre elas. Falha com o grupo que reunir mais de uma.

select
    grupo.cod_grupo,
    count(distinct concat_ws('|', stg.cod_unidade_gestora, stg.cod_gestao)) as qt_unidades
from {{ ref('int_contratos_grupo') }} as grupo
inner join {{ ref('stg_contratos') }} as stg
    on grupo.cod_unidade_gestora = stg.cod_unidade_gestora
    and grupo.cod_gestao is not distinct from stg.cod_gestao
    and grupo.nu_contrato = stg.nu_contrato
group by grupo.cod_grupo
having count(distinct concat_ws('|', stg.cod_unidade_gestora, stg.cod_gestao)) > 1
