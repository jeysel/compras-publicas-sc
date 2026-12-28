-- Contratos que motivaram a spec 056, com o ramo esperado. Só vale para os que
-- estão na base e já têm o código lido. Falha com o contrato e o ramo que veio.

select
    esperado.nu_contrato,
    esperado.ramo as ramo_esperado,
    contratos.ramo,
    contratos.origem_ramo
from (
    values
    ('480091', '2018CT015481', 'Serviços terceirizados'),
    ('150001', '2020CT001460', 'Serviços terceirizados'),
    ('450021', '2023CT001225', 'Serviços terceirizados'),
    ('160020', '2022CT000693', 'Outros')
) as esperado (cod_unidade_gestora, nu_contrato, ramo)
inner join {{ ref('mart_contrato') }} as contratos
    on esperado.cod_unidade_gestora = contratos.cod_unidade_gestora
    and esperado.nu_contrato = contratos.nu_contrato
where contratos.cod_classificacao is not null and esperado.ramo <> contratos.ramo
