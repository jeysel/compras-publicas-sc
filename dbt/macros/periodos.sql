{#- Contratos que entram nas somas por ano (specs 051 e 057 R49-R51): cada
    sistema (SIGEF para bens e serviços, SICOP para obras) conta até a sua
    própria data de download. fl_mesmo_periodo compara sempre o mesmo período
    do ano anterior para cada sistema, sem misturar datas. -#}
{% macro contratos_das_somas(filtro='contratos.fl_conta_no_total') -%}
select
    contratos.*,
    contratos.ano_assinatura >= corte.ano_corte as fl_incompleto,
    case
        when contratos.sistema_origem = 'SICOP' then
            case
                when extract(year from corte.dt_carga_sicop)::integer > corte.ano_corte then true
                when extract(year from corte.dt_carga_sicop)::integer < corte.ano_corte then false
                else to_char(contratos.dt_assinatura, 'MMDD') <= to_char(corte.dt_carga_sicop, 'MMDD')
            end
        else
            case
                when extract(year from corte.dt_carga_sigef)::integer > corte.ano_corte then true
                when extract(year from corte.dt_carga_sigef)::integer < corte.ano_corte then false
                else to_char(contratos.dt_assinatura, 'MMDD') <= to_char(corte.dt_carga_sigef, 'MMDD')
            end
    end as fl_mesmo_periodo
from {{ ref('mart_contrato') }} as contratos
cross join {{ ref('mart_corte') }} as corte
where
    {{ filtro }}
    and contratos.dt_assinatura <= case
        when contratos.sistema_origem = 'SICOP' then corte.dt_carga_sicop
        else corte.dt_carga_sigef
    end
{%- endmacro %}


{#- Assinado, em vigência e pago de cada ano, por empresa ou por órgão (spec 059): uma
    linha por ano, sem pular nenhum, do primeiro contrato assinado ao ano do corte.
    Obras são as do tipo "obra", como no gráfico da página inicial. Sem pagamento
    encontrado no ano, vl_pago é nulo, e não zero. -#}
{% macro assinado_e_pago_por_ano(chave, pagamentos) -%}
with contratos as (

    {{ contratos_das_somas('contratos.fl_conta_no_total and contratos.' ~ chave ~ ' is not null') }}

),

assinados as (

    select
        {{ chave }},
        ano_assinatura as ano,
        count(*) as qt_contratos,
        coalesce(sum(vl_conta) filter (where tipo_instrumento <> 'obra'), 0) as vl_bens_e_servicos,
        coalesce(sum(vl_conta) filter (where tipo_instrumento = 'obra'), 0) as vl_obras
    from contratos
    group by {{ chave }}, ano_assinatura

),

vigentes as (

    select
        {{ chave }},
        ano,
        count(*) as qt_em_vigencia
    from {{ ref('int_contratos_vigencia_ano') }}
    where {{ chave }} is not null
    group by {{ chave }}, ano

),

limites as (

    select
        {{ chave }},
        min(ano) as ano_inicial,
        max(ano) as ano_final
    from (
        select {{ chave }}, ano from assinados
        union all
        select {{ chave }}, ano from {{ ref(pagamentos) }}
    ) as anos_com_dado
    group by {{ chave }}

),

anos as (

    select
        limites.{{ chave }},
        serie.ano,
        serie.ano = corte.ano_corte as fl_incompleto
    from limites
    cross join {{ ref('mart_corte') }} as corte
    cross join lateral generate_series(
        limites.ano_inicial, greatest(limites.ano_final, corte.ano_corte)
    ) as serie (ano)

)

select
    anos.{{ chave }},
    anos.ano::integer as ano,
    coalesce(assinados.qt_contratos, 0) as qt_contratos,
    coalesce(assinados.vl_bens_e_servicos, 0) as vl_bens_e_servicos,
    coalesce(assinados.vl_obras, 0) as vl_obras,
    coalesce(vigentes.qt_em_vigencia, 0) as qt_em_vigencia,
    pagamentos.vl_pago,
    anos.fl_incompleto
from anos
left join assinados
    on anos.{{ chave }} = assinados.{{ chave }}
    and anos.ano = assinados.ano
left join vigentes
    on anos.{{ chave }} = vigentes.{{ chave }}
    and anos.ano = vigentes.ano
left join {{ ref(pagamentos) }} as pagamentos
    on anos.{{ chave }} = pagamentos.{{ chave }}
    and anos.ano = pagamentos.ano
{%- endmacro %}
