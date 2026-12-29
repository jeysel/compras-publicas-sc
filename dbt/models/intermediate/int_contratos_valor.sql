{#- Sem laço aninhado pelo mesmo motivo de int_contratos_grupo. -#}
{{ config(materialized='table', pre_hook="set local enable_nestloop = off") }}

-- ─────────────────────────────────────────────────────────────────────────────
-- int_contratos_valor.sql
-- Registro que não conta pelo valor original (spec 051). Renovação e aditivo com
-- número próprio são dinheiro novo e contam pelo original; o que se repete é o
-- saldo do registro encerrado, quando ele seguiu para outro número.
--   final      encerrado com valor final menor que o original, quando a diferença
--              (o saldo) aparece em outro registro do grupo:
--                posterior  os originais dos exercícios seguintes somam ao menos
--                           metade dos saldos dos encerrados daquele exercício
--                refeito    outro número maior do mesmo exercício tem o mesmo
--                           original e não foi encerrado abaixo de 90% dele
--                saldo      outro número maior do mesmo exercício tem original
--                           entre 80% e 125% do saldo
--              No mesmo exercício, cada sucessor serve a um encerrado só.
--              Também o conferido um a um em que o original publicado não serve: o
--              atual entra no lugar do original também no cálculo do saldo
--   assinatura o original publicado já inclui alterações: conta o valor na
--              assinatura, conferido um a um. Ele também entra no lugar do original
--              no cálculo do saldo. Se o saldo seguiu adiante, vale o final
--   empenhado  registro aberto que passou o contrato adiante, conferido um a um
--   original   conferido que conta pelo original, quando a fonte trocou o original
--              depois: fica o que ela publicava na conferência (spec 058)
-- Quem tem o mesmo original só pode ser "refeito": em lotes paralelos, o valor de
-- um fica perto do saldo do outro sem que o dinheiro seja o mesmo.
-- tests/assert_saldo_sem_sucessor_livre.sql avisa se faltar rodada.
-- ─────────────────────────────────────────────────────────────────────────────

{% set rodadas = 6 %}

with conferidos as (

    select
        grupo.cod_unidade_gestora,
        grupo.cod_gestao,
        grupo.nu_contrato,
        grupo.cod_grupo,
        grupo.exercicio,
        coalesce(conferencia.vl_original_mantido, mantido.vl_original_mantido, stg.vl_original) as vl_original,
        stg.vl_atual,
        stg.ds_situacao,
        coalesce(conferencia.tipo, '') as tipo
    from {{ ref('int_contratos_grupo') }} as grupo
    inner join {{ ref('stg_contratos') }} as stg
        on grupo.cod_unidade_gestora = stg.cod_unidade_gestora
        and grupo.cod_gestao is not distinct from stg.cod_gestao
        and grupo.nu_contrato = stg.nu_contrato
    left join {{ ref('int_conferencia_registro') }} as conferencia
        on grupo.cod_unidade_gestora = conferencia.cod_unidade_gestora
        and grupo.cod_gestao is not distinct from conferencia.cod_gestao
        and grupo.nu_contrato = conferencia.nu_contrato
    left join {{ ref('stg_valor_original_mantido') }} as mantido
        on grupo.cod_unidade_gestora = mantido.cod_unidade_gestora
        and grupo.cod_gestao is not distinct from mantido.cod_gestao
        and grupo.nu_contrato = mantido.nu_contrato

),

registros as materialized (

    select
        conferidos.*,
        conferidos.vl_original - conferidos.vl_atual as vl_saldo,
        right(conferidos.nu_contrato, 6)::integer as sequencia,
        conferidos.ds_situacao = 'Encerrado'
        and conferidos.vl_atual < conferidos.vl_original
        and conferidos.tipo not in ('original', 'original_sem_final') as fl_encerrado_com_saldo
    from conferidos
    where conferidos.tipo <> 'em_dobro'

),

por_exercicio as (

    select
        cod_grupo,
        exercicio,
        sum(vl_original) as vl_original,
        sum(vl_saldo) filter (where fl_encerrado_com_saldo) as vl_saldo
    from registros
    group by cod_grupo, exercicio

),

com_posteriores as (

    select
        cod_grupo,
        exercicio,
        vl_saldo,
        sum(vl_original) over (
            partition by cod_grupo
            order by exercicio desc
            rows between unbounded preceding and 1 preceding
        ) as vl_posteriores
    from por_exercicio

),

posteriores as (

    select
        registros.cod_unidade_gestora,
        registros.cod_gestao,
        registros.nu_contrato,
        registros.cod_grupo,
        registros.vl_atual,
        (
            select min(seguinte.nu_contrato)
            from registros as seguinte
            where
                seguinte.cod_grupo = registros.cod_grupo
                and seguinte.exercicio > registros.exercicio
        ) as nu_contrato_seguinte
    from registros
    inner join com_posteriores
        on registros.cod_grupo = com_posteriores.cod_grupo
        and registros.exercicio = com_posteriores.exercicio
    where
        registros.fl_encerrado_com_saldo
        and com_posteriores.vl_posteriores > 0
        and com_posteriores.vl_posteriores >= 0.5 * com_posteriores.vl_saldo

),

candidatos as materialized (

    select
        encerrado.cod_unidade_gestora,
        encerrado.cod_gestao,
        encerrado.cod_grupo,
        encerrado.nu_contrato,
        sucessor.nu_contrato as nu_contrato_seguinte,
        encerrado.vl_atual,
        abs(sucessor.vl_original - encerrado.vl_original) <= 0.01 * encerrado.vl_original as fl_mesmo_original,
        case
            when abs(sucessor.vl_original - encerrado.vl_original) <= 0.01 * encerrado.vl_original
                then abs(sucessor.vl_original - encerrado.vl_original)
            else abs(sucessor.vl_original - encerrado.vl_saldo)
        end as distancia,
        sucessor.sequencia - encerrado.sequencia as numeros_entre
    from registros as encerrado
    inner join registros as sucessor
        on encerrado.cod_grupo = sucessor.cod_grupo
        and encerrado.exercicio = sucessor.exercicio
        and encerrado.nu_contrato < sucessor.nu_contrato
    where
        encerrado.fl_encerrado_com_saldo
        and not exists (
            select 1
            from posteriores
            where
                posteriores.cod_grupo = encerrado.cod_grupo
                and posteriores.nu_contrato = encerrado.nu_contrato
        )
        and case
            when abs(sucessor.vl_original - encerrado.vl_original) <= 0.01 * encerrado.vl_original
                then sucessor.ds_situacao <> 'Encerrado' or sucessor.vl_atual >= 0.9 * sucessor.vl_original
            else sucessor.vl_original between 0.8 * encerrado.vl_saldo and 1.25 * encerrado.vl_saldo
        end

),
{% for rodada in range(1, rodadas + 1) %}
ordem_{{ rodada }} as (

    select
        candidatos.*,
        row_number() over (
            partition by candidatos.cod_grupo, candidatos.nu_contrato
            order by
                candidatos.fl_mesmo_original desc, candidatos.distancia asc, candidatos.numeros_entre asc,
                candidatos.nu_contrato_seguinte asc
        ) as ordem_encerrado,
        row_number() over (
            partition by candidatos.cod_grupo, candidatos.nu_contrato_seguinte
            order by
                candidatos.fl_mesmo_original desc, candidatos.distancia asc, candidatos.numeros_entre asc,
                candidatos.nu_contrato asc
        ) as ordem_sucessor
    from candidatos
    where
        true
        {%- for anterior in range(1, rodada) %}
        and not exists (
            select 1
            from pares_{{ anterior }} as par
            where
                par.cod_grupo = candidatos.cod_grupo
                and (
                    par.nu_contrato = candidatos.nu_contrato
                    or par.nu_contrato_seguinte = candidatos.nu_contrato_seguinte
                )
        )
        {%- endfor %}

),

pares_{{ rodada }} as materialized (

    select *
    from ordem_{{ rodada }}
    where ordem_encerrado = 1 and ordem_sucessor = 1

),
{% endfor %}
finais as (

    select
        cod_unidade_gestora,
        cod_gestao,
        nu_contrato,
        vl_atual as vl_conta,
        'final' as origem_valor,
        'posterior' as sinal,
        nu_contrato_seguinte
    from posteriores
    {%- for rodada in range(1, rodadas + 1) %}

    union all

    select
        cod_unidade_gestora,
        cod_gestao,
        nu_contrato,
        vl_atual,
        'final',
        case when fl_mesmo_original then 'refeito' else 'saldo' end,
        nu_contrato_seguinte
    from pares_{{ rodada }}
    {%- endfor %}

),

cadeias_valor as (

    select distinct on (mudanca.cod_unidade_destino_final, mudanca.nu_contrato_destino_final)
        mudanca.cod_unidade_destino_final as cod_unidade_gestora,
        mudanca.cod_gestao_destino as cod_gestao,
        mudanca.nu_contrato_destino_final as nu_contrato,
        mudanca.vl_cadeia as vl_conta,
        'assinatura'::text as origem_valor,
        mudanca.origem_valor_cadeia as sinal,
        mudanca.nu_contrato_primeiro as nu_contrato_seguinte
    from {{ ref('int_contratos_mudanca_unidade') }} as mudanca
    where
        mudanca.caso = 'cadeia_mesma_data'
        and mudanca.cod_unidade_destino = mudanca.cod_unidade_destino_final
        and mudanca.nu_contrato_destino = mudanca.nu_contrato_destino_final
    order by
        mudanca.cod_unidade_destino_final asc,
        mudanca.nu_contrato_destino_final asc

),

recadastros_valor as (

    select distinct on (rec.cod_unidade_gestora, rec.nu_contrato_destino_final)
        rec.cod_unidade_gestora,
        rec.cod_gestao,
        rec.nu_contrato_destino_final as nu_contrato,
        rec.vl_recadastro::numeric(18, 2) as vl_conta,
        'assinatura'::text as origem_valor,
        rec.origem_valor_recadastro as sinal,
        rec.nu_contrato_primeiro as nu_contrato_seguinte
    from {{ ref('int_contratos_recadastro') }} as rec
    order by
        rec.cod_unidade_gestora asc,
        rec.nu_contrato_destino_final asc

),

renovacoes_periodo_novo as (

    select
        r.cod_unidade_gestora,
        r.cod_gestao,
        r.nu_contrato,
        r.vl_periodo_novo::numeric(18, 2) as vl_conta,
        'assinatura'::text as origem_valor,
        'renovacao_periodo_novo'::text as sinal,
        r.nu_contrato_primeiro as nu_contrato_seguinte
    from {{ ref('stg_renovacao_valor_total') }} as r
    where exists (
        select 1
        from {{ ref('stg_contratos') }} as stg
        where
            stg.cod_unidade_gestora = r.cod_unidade_gestora
            and stg.nu_contrato = r.nu_contrato
    )

)

select finais.*
from finais
left join cadeias_valor as cv
    on finais.cod_unidade_gestora = cv.cod_unidade_gestora
    and finais.nu_contrato = cv.nu_contrato
left join recadastros_valor as rv
    on finais.cod_unidade_gestora = rv.cod_unidade_gestora
    and finais.nu_contrato = rv.nu_contrato
left join renovacoes_periodo_novo as rpn
    on finais.cod_unidade_gestora = rpn.cod_unidade_gestora
    and finais.nu_contrato = rpn.nu_contrato
where
    cv.nu_contrato is null
    and rv.nu_contrato is null
    and rpn.nu_contrato is null

union all

select
    mudanca.cod_unidade_origem as cod_unidade_gestora,
    mudanca.cod_gestao_origem as cod_gestao,
    mudanca.nu_contrato_origem as nu_contrato,
    mudanca.vl_atual_origem as vl_conta,
    'final' as origem_valor,
    'saldo_outra_unidade' as sinal,
    mudanca.nu_contrato_destino as nu_contrato_seguinte
from {{ ref('int_contratos_mudanca_unidade') }} as mudanca
left join finais
    on mudanca.cod_unidade_origem = finais.cod_unidade_gestora
    and mudanca.cod_gestao_origem is not distinct from finais.cod_gestao
    and mudanca.nu_contrato_origem = finais.nu_contrato
left join recadastros_valor as rv
    on mudanca.cod_unidade_origem = rv.cod_unidade_gestora
    and mudanca.nu_contrato_origem = rv.nu_contrato
left join {{ ref('int_conferencia_registro') }} as conf
    on mudanca.cod_unidade_origem = conf.cod_unidade_gestora
    and mudanca.cod_gestao_origem is not distinct from conf.cod_gestao
    and mudanca.nu_contrato_origem = conf.nu_contrato
where
    mudanca.caso = 'saldo_transferido'
    and finais.nu_contrato is null
    and rv.nu_contrato is null
    and conf.nu_contrato is null

union all

select cv.*
from cadeias_valor as cv
left join recadastros_valor as rv
    on cv.cod_unidade_gestora = rv.cod_unidade_gestora
    and cv.nu_contrato = rv.nu_contrato
where rv.nu_contrato is null

union all

select * from recadastros_valor

union all

select * from renovacoes_periodo_novo

union all

select
    conferencia.cod_unidade_gestora,
    conferencia.cod_gestao,
    conferencia.nu_contrato,
    conferencia.vl_conta,
    'empenhado',
    'conferido',
    conferencia.nu_contrato_relacionado
from {{ ref('int_conferencia_registro') }} as conferencia
left join recadastros_valor as rv
    on conferencia.cod_unidade_gestora = rv.cod_unidade_gestora
    and conferencia.nu_contrato = rv.nu_contrato
where
    conferencia.tipo = 'empenhado'
    and rv.nu_contrato is null

union all

select
    conferencia.cod_unidade_gestora,
    conferencia.cod_gestao,
    conferencia.nu_contrato,
    conferencia.vl_conta,
    'final',
    'conferido',
    null
from {{ ref('int_conferencia_registro') }} as conferencia
left join recadastros_valor as rv
    on conferencia.cod_unidade_gestora = rv.cod_unidade_gestora
    and conferencia.nu_contrato = rv.nu_contrato
where
    conferencia.tipo = 'final'
    and rv.nu_contrato is null

union all

select
    conferencia.cod_unidade_gestora,
    conferencia.cod_gestao,
    conferencia.nu_contrato,
    conferencia.vl_conta,
    'assinatura',
    'conferido',
    null
from {{ ref('int_conferencia_registro') }} as conferencia
left join finais
    on conferencia.cod_unidade_gestora = finais.cod_unidade_gestora
    and conferencia.cod_gestao is not distinct from finais.cod_gestao
    and conferencia.nu_contrato = finais.nu_contrato
left join {{ ref('int_contratos_mudanca_unidade') }} as cadeia
    on conferencia.cod_unidade_gestora = cadeia.cod_unidade_destino_final
    and conferencia.nu_contrato = cadeia.nu_contrato_destino_final
    and cadeia.caso = 'cadeia_mesma_data'
left join recadastros_valor as rv
    on conferencia.cod_unidade_gestora = rv.cod_unidade_gestora
    and conferencia.nu_contrato = rv.nu_contrato
left join renovacoes_periodo_novo as rpn
    on conferencia.cod_unidade_gestora = rpn.cod_unidade_gestora
    and conferencia.nu_contrato = rpn.nu_contrato
where
    conferencia.tipo in ('assinatura', 'assinatura_sem_final')
    and finais.nu_contrato is null
    and cadeia.nu_contrato_destino_final is null
    and rv.nu_contrato is null
    and rpn.nu_contrato is null

union all

select
    conferencia.cod_unidade_gestora,
    conferencia.cod_gestao,
    conferencia.nu_contrato,
    conferencia.vl_original_mantido,
    'original',
    'conferido',
    null
from {{ ref('int_conferencia_registro') }} as conferencia
left join finais
    on conferencia.cod_unidade_gestora = finais.cod_unidade_gestora
    and conferencia.cod_gestao is not distinct from finais.cod_gestao
    and conferencia.nu_contrato = finais.nu_contrato
left join {{ ref('int_contratos_mudanca_unidade') }} as cadeia
    on conferencia.cod_unidade_gestora = cadeia.cod_unidade_destino_final
    and conferencia.nu_contrato = cadeia.nu_contrato_destino_final
    and cadeia.caso = 'cadeia_mesma_data'
left join recadastros_valor as rv
    on conferencia.cod_unidade_gestora = rv.cod_unidade_gestora
    and conferencia.nu_contrato = rv.nu_contrato
left join renovacoes_periodo_novo as rpn
    on conferencia.cod_unidade_gestora = rpn.cod_unidade_gestora
    and conferencia.nu_contrato = rpn.nu_contrato
where
    conferencia.tipo in ('original', 'original_sem_final', 'original_alterado', 'alteracao_unica')
    and conferencia.fl_mudou_original
    and finais.nu_contrato is null
    and cadeia.nu_contrato_destino_final is null
    and rv.nu_contrato is null
    and rpn.nu_contrato is null

union all

-- Valor original mantido quando a fonte trocou o original em carga nova (spec 057, R29).
select
    mantido.cod_unidade_gestora,
    mantido.cod_gestao,
    mantido.nu_contrato,
    mantido.vl_original_mantido,
    'original',
    'original_mantido',
    null
from {{ ref('stg_valor_original_mantido') }} as mantido
inner join {{ ref('stg_contratos') }} as stg
    on mantido.cod_unidade_gestora = stg.cod_unidade_gestora
    and mantido.cod_gestao is not distinct from stg.cod_gestao
    and mantido.nu_contrato = stg.nu_contrato
left join finais
    on mantido.cod_unidade_gestora = finais.cod_unidade_gestora
    and mantido.cod_gestao is not distinct from finais.cod_gestao
    and mantido.nu_contrato = finais.nu_contrato
left join {{ ref('int_contratos_mudanca_unidade') }} as cadeia
    on mantido.cod_unidade_gestora = cadeia.cod_unidade_destino_final
    and mantido.nu_contrato = cadeia.nu_contrato_destino_final
    and cadeia.caso = 'cadeia_mesma_data'
left join recadastros_valor as rv
    on mantido.cod_unidade_gestora = rv.cod_unidade_gestora
    and mantido.nu_contrato = rv.nu_contrato
left join renovacoes_periodo_novo as rpn
    on mantido.cod_unidade_gestora = rpn.cod_unidade_gestora
    and mantido.nu_contrato = rpn.nu_contrato
left join {{ ref('int_conferencia_registro') }} as conf
    on mantido.cod_unidade_gestora = conf.cod_unidade_gestora
    and mantido.cod_gestao is not distinct from conf.cod_gestao
    and mantido.nu_contrato = conf.nu_contrato
where
    stg.vl_original is distinct from mantido.vl_original_mantido
    and finais.nu_contrato is null
    and cadeia.nu_contrato_destino_final is null
    and rv.nu_contrato is null
    and rpn.nu_contrato is null
    and conf.nu_contrato is null
