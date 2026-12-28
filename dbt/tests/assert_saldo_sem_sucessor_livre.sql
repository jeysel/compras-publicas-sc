-- Falha se um encerrado que ficou pelo valor original ainda tiver, no mesmo
-- exercício, um sucessor que ninguém usou: seria sinal de que int_contratos_valor
-- precisa de mais uma rodada.

with registros as (

    select
        grupo.cod_unidade_gestora,
        grupo.cod_gestao,
        grupo.nu_contrato,
        grupo.cod_grupo,
        grupo.exercicio,
        case
            when conferencia.tipo in ('assinatura', 'assinatura_sem_final', 'final') then conferencia.vl_conta
            else stg.vl_original
        end as vl_original,
        stg.vl_atual,
        stg.ds_situacao,
        coalesce(conferencia.tipo, '') as tipo,
        valor.sinal
    from {{ ref('int_contratos_grupo') }} as grupo
    inner join {{ ref('stg_contratos') }} as stg
        on grupo.cod_unidade_gestora = stg.cod_unidade_gestora
        and grupo.cod_gestao is not distinct from stg.cod_gestao
        and grupo.nu_contrato = stg.nu_contrato
    left join {{ ref('int_contratos_valor') }} as valor
        on grupo.cod_unidade_gestora = valor.cod_unidade_gestora
        and grupo.cod_gestao is not distinct from valor.cod_gestao
        and grupo.nu_contrato = valor.nu_contrato
    left join {{ ref('int_conferencia_registro') }} as conferencia
        on grupo.cod_unidade_gestora = conferencia.cod_unidade_gestora
        and grupo.cod_gestao is not distinct from conferencia.cod_gestao
        and grupo.nu_contrato = conferencia.nu_contrato

),

usados as (

    select
        cod_unidade_gestora,
        cod_gestao,
        nu_contrato_seguinte
    from {{ ref('int_contratos_valor') }}
    where sinal in ('refeito', 'saldo')

)

select
    encerrado.cod_unidade_gestora,
    encerrado.nu_contrato,
    sucessor.nu_contrato as nu_contrato_livre
from registros as encerrado
inner join registros as sucessor
    on encerrado.cod_grupo = sucessor.cod_grupo
    and encerrado.exercicio = sucessor.exercicio
    and encerrado.nu_contrato < sucessor.nu_contrato
left join usados
    on sucessor.cod_unidade_gestora = usados.cod_unidade_gestora
    and sucessor.cod_gestao is not distinct from usados.cod_gestao
    and sucessor.nu_contrato = usados.nu_contrato_seguinte
where
    encerrado.ds_situacao = 'Encerrado'
    and encerrado.vl_atual < encerrado.vl_original
    and coalesce(encerrado.sinal, 'conferido') = 'conferido'
    and encerrado.tipo not in ('original', 'original_sem_final', 'em_dobro')
    and sucessor.tipo <> 'em_dobro'
    and usados.nu_contrato_seguinte is null
    and case
        when abs(sucessor.vl_original - encerrado.vl_original) <= 0.01 * encerrado.vl_original
            then sucessor.ds_situacao <> 'Encerrado' or sucessor.vl_atual >= 0.9 * sucessor.vl_original
        else
            sucessor.vl_original between 0.8 * (encerrado.vl_original - encerrado.vl_atual)
            and 1.25 * (encerrado.vl_original - encerrado.vl_atual)
    end
