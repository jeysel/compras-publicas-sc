-- A soma dos ramos é igual ao total do site, e todo ramo é um dos conhecidos
-- (spec 056): os do texto, os da tabela de códigos e "Outros". Falha com o ramo
-- desconhecido ou com as duas somas.

with conhecidos as (

    select unnest(array[
        {%- for ramo, _ in termos_de_ramo() %}
        '{{ ramo }}',
        {%- endfor %}
        'Desenvolvimento de software', 'Licenças de software', 'Manutenção e suporte de software',
        'Serviços terceirizados', 'Serviços bancários e financeiros', 'Outros'
    ]) as ramo

),

usados as (

    select ramo from {{ ref('stg_classificacao_ramo') }}
    union
    select unnest(string_to_array(ramos_do_texto, '|')) as ramo from {{ ref('stg_classificacao_ramo') }}
    union
    select ramo from {{ ref('mart_contrato') }}

),

contados as (

    select
        contratos.ramo,
        count(*) as qt,
        sum(contratos.vl_conta) as vl
    from {{ ref('mart_contrato') }} as contratos
    cross join {{ ref('mart_corte') }} as corte
    where contratos.fl_conta_no_total and contratos.dt_assinatura <= corte.dt_corte
    group by contratos.ramo

),

por_ramo as (

    select
        coalesce(sum(contados.qt), 0) as qt,
        coalesce(sum(contados.vl), 0) as vl
    from conhecidos
    inner join contados on conhecidos.ramo = contados.ramo

),

total as (

    select
        coalesce(sum(qt_contratos), 0) as qt,
        coalesce(sum(vl_original), 0) as vl
    from {{ ref('mart_ano') }}
    where tipo_instrumento <> 'ata'

)

select
    'ramo desconhecido: ' || usados.ramo as problema,
    null::numeric as vl_ramos,
    null::numeric as vl_total
from usados
left join conhecidos on usados.ramo = conhecidos.ramo
where conhecidos.ramo is null and usados.ramo <> '*'

union all

select
    'soma dos ramos diferente do total' as problema,
    por_ramo.vl as vl_ramos,
    total.vl as vl_total
from por_ramo
cross join total
where (por_ramo.qt, por_ramo.vl) is distinct from (total.qt, total.vl)
