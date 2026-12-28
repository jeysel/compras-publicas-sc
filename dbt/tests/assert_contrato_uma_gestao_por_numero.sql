-- O contrato é identificado por unidade gestora, gestão e número. O site usa só a
-- unidade gestora e o número, porque hoje cada unidade tem uma gestão. Falha se o
-- mesmo número aparecer na mesma unidade com duas gestões.

select
    cod_unidade_gestora,
    nu_contrato,
    count(distinct coalesce(cod_gestao, '')) as qt_gestoes
from {{ ref('stg_contratos') }}
group by cod_unidade_gestora, nu_contrato
having count(distinct coalesce(cod_gestao, '')) > 1
