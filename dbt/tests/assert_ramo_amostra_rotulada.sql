-- Confere a classificação de ramo com a amostra rotulada por um agente de IA (spec 051):
-- acerto de pelo menos 90% em cada ramo de TI e de 80% no geral. A classificação
-- é a mesma do modelo, pela macro classificar_ramo. Falha com a medida que ficou
-- abaixo do mínimo.

with amostra as materialized (

    select
        chave,
        ramo as rotulo,
        ds_resumo,
        ds_objeto,
        'SIGEF' as sistema_origem
    from (
        values
        {%- for chave, ramo, resumo, objeto in amostra_rotulada_de_ramos() %}
        ('{{ chave }}', '{{ ramo }}', '{{ resumo }}', '{{ objeto }}'){{ ',' if not loop.last }}
        {%- endfor %}
    ) as rotulados (chave, ramo, ds_resumo, ds_objeto)

),

classificado as (

    {{ classificar_ramo('amostra') }}

),

medidas as (

    select
        case when grouping(amostra.rotulo) = 1 then 'Geral' else amostra.rotulo end as medida,
        count(*) as qt_textos,
        round(100.0 * avg((classificado.ramo = amostra.rotulo)::integer), 1) as pct_acerto
    from amostra
    inner join classificado on amostra.chave = classificado.chave
    group by rollup (amostra.rotulo)

)

select *
from medidas
where
    (medida = 'Geral' and pct_acerto < 80)
    or (medida ~ '(software|de TI)$' and pct_acerto < 90)
