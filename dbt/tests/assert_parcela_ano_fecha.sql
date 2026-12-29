-- As parcelas de cada contrato somam vl_conta no centavo, e em cada ano de assinatura
-- as parcelas mais os contratos de bens e serviços sem divisão somam o total de bens
-- e serviços do ano (spec 065).

with por_contrato as (

    select
        cod_unidade_gestora,
        nu_contrato,
        sum(vl_parcela) as vl_soma_parcelas,
        sum(qt_dias_ano) as qt_dias_soma,
        max(qt_dias_total) as qt_dias_total
    from {{ ref('mart_contrato_parcela_ano') }}
    group by cod_unidade_gestora, nu_contrato

),

divergencia_contrato as (

    select
        'contrato' as tipo,
        p.cod_unidade_gestora || '/' || p.nu_contrato as chave,
        p.vl_soma_parcelas as vl_calculado,
        c.vl_conta as vl_esperado
    from por_contrato as p
    left join {{ ref('mart_contrato') }} as c
        on p.cod_unidade_gestora = c.cod_unidade_gestora
        and p.nu_contrato = c.nu_contrato
    where
        c.nu_contrato is null
        or p.vl_soma_parcelas is distinct from c.vl_conta
        or p.qt_dias_soma is distinct from p.qt_dias_total

),

parcelas_ano as (

    select
        ano_assinatura as ano,
        sum(vl_parcela) as vl_parcelas
    from {{ ref('mart_contrato_parcela_ano') }}
    where not fl_depois_do_corte
    group by ano_assinatura

),

sem_divisao_ano as (

    select
        c.ano_assinatura as ano,
        coalesce(sum(c.vl_conta), 0) as vl_sem_divisao
    from {{ ref('mart_contrato') }} as c
    left join por_contrato as p
        on c.cod_unidade_gestora = p.cod_unidade_gestora
        and c.nu_contrato = p.nu_contrato
    where
        c.fl_conta_no_total
        and c.fl_bens_servicos
        and not c.fl_depois_do_corte
        and p.nu_contrato is null
    group by c.ano_assinatura

),

divergencia_ano as (

    select
        'ano' as tipo,
        eq.ano::text as chave,
        coalesce(pa.vl_parcelas, 0) + coalesce(sd.vl_sem_divisao, 0) as vl_calculado,
        eq.vl_assinado as vl_esperado
    from {{ ref('mart_ano_equivalente') }} as eq
    left join parcelas_ano as pa on eq.ano = pa.ano
    left join sem_divisao_ano as sd on eq.ano = sd.ano
    where
        (coalesce(pa.vl_parcelas, 0) + coalesce(sd.vl_sem_divisao, 0))
        is distinct from eq.vl_assinado

)

select * from divergencia_contrato
union all
select * from divergencia_ano
