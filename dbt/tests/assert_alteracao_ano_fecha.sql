-- As alterações por ano somam, no centavo, a linha de alterações da conta do contrato
-- (spec 059). Falha com o contrato que diverge.

with por_ano as (

    select
        cod_unidade_gestora,
        nu_contrato,
        sum(vl_alteracoes) as vl_alteracoes
    from {{ ref('mart_contrato_alteracao_ano') }}
    group by cod_unidade_gestora, nu_contrato

)

select
    contas.cod_unidade_gestora,
    contas.nu_contrato,
    contas.vl_alteracoes as vl_da_conta,
    por_ano.vl_alteracoes as vl_por_ano
from {{ ref('mart_contrato_assinatura') }} as contas
full join por_ano
    on contas.cod_unidade_gestora = por_ano.cod_unidade_gestora
    and contas.nu_contrato = por_ano.nu_contrato
where contas.vl_alteracoes is distinct from coalesce(por_ano.vl_alteracoes, 0)
