{#- Tabela, e sem laço aninhado: são algumas centenas de linhas, mas procurá-las na
    base inteira levava minutos em cada modelo que as usa. -#}
{{ config(materialized='table', pre_hook="set local enable_nestloop = off", post_hook="analyze {{ this }}") }}

-- ─────────────────────────────────────────────────────────────────────────────
-- int_conferencia_registro.sql
-- O que foi conferido e vale hoje, uma linha por registro (specs 051 e 058): a lista
-- lida um a um (stg_conferencia_registro) e as fichas lidas em lote
-- (stg_ficha_assinatura). Se o registro está nas duas, vale a primeira, salvo quando
-- ela só avisa (original_alterado) e a ficha traz o valor na assinatura.
-- A conferência vale até outra ser feita. Se a fonte mudar o original, o atual, a
-- situação ou a assinatura, o valor conferido fica, e fl_reconferir avisa. Para quem
-- conta pelo original, fica o original que a fonte publicava na conferência.
-- No registro em dobro, o que fica precisa contar na soma.
-- ─────────────────────────────────────────────────────────────────────────────

{% set aceitas = adapter.get_relation(
    database=target.database, schema='control', identifier='conferencia_aceita'
) if execute else none %}

with listas as (

    select
        cod_unidade_gestora,
        cod_gestao,
        nu_contrato,
        tipo,
        vl_original_conferido,
        vl_atual_conferido,
        ds_situacao_conferida,
        dt_assinatura_conferida,
        vl_conta,
        nu_contrato_relacionado,
        texto,
        fonte,
        dt_conferencia,
        case when tipo = 'original_alterado' then 3 else 1 end as ordem,
        0 as origem_dinamica
    from {{ ref('stg_conferencia_registro') }}

    union all

    select
        cod_unidade_gestora,
        cod_gestao,
        nu_contrato,
        -- Total lido no contrato, de vários anos: o atualizado só soma os anos já lançados
        case when conta = 'documento' then 'assinatura_sem_final' else tipo end,
        vl_original_conferido,
        vl_atual_conferido,
        ds_situacao_conferida,
        dt_assinatura_conferida,
        vl_assinatura,
        null,
        case
            when conta = 'documento'
                then 'O contrato assinado traz o total de toda a vigência, diferente do valor original publicado'
            else 'O valor original publicado já inclui alterações posteriores à assinatura'
        end,
        case
            when documento is not null
                then 'Ficha e contrato assinado, no Portal da Transparência de SC'
            else 'Ficha do contrato no Portal da Transparência de SC'
        end,
        dt_leitura,
        case when tipo = 'original_alterado' then 4 else 2 end,
        0
    from {{ ref('stg_ficha_assinatura') }}
    where tipo in ('assinatura', 'original_alterado')
    {% if aceitas is not none %}

    union all

    select
        cod_unidade_gestora::varchar,
        cod_gestao::varchar,
        nu_contrato::varchar,
        tipo::text,
        vl_original_conferido::numeric(18, 2),
        vl_atual_conferido::numeric(18, 2),
        ds_situacao_conferida::text,
        dt_assinatura_conferida::date,
        vl_conta::numeric(18, 2),
        nu_contrato_relacionado::varchar,
        texto::text,
        fonte::text,
        dt_conferencia::date,
        0 as ordem,
        1 as origem_dinamica
    from {{ aceitas }}
    where tipo in (
        'original', 'original_sem_final', 'original_alterado',
        'assinatura', 'assinatura_sem_final',
        'final', 'empenhado', 'em_dobro', 'alteracao_unica'
    )
    {% endif %}

),

conferidos as (

    select distinct on (cod_unidade_gestora, cod_gestao, nu_contrato) *
    from listas
    order by
        cod_unidade_gestora asc,
        cod_gestao asc,
        nu_contrato asc,
        -- Entre lista versionada e tabela aceita (R33/R52), vale a conferência mais recente.
        -- Entre listas versionadas, mantém a prioridade original (ordem).
        case when max(origem_dinamica) over (partition by cod_unidade_gestora, cod_gestao, nu_contrato) = 1
            then dt_conferencia
        end desc nulls last,
        origem_dinamica desc,
        ordem asc

),

comparados as (

    select
        conferidos.*,
        stg.vl_original is distinct from conferidos.vl_original_conferido as fl_mudou_original,
        -- Valor atual e situação são opcionais na conferência aceita: sem anotação, não há o que comparar.
        stg.vl_atual is distinct from conferidos.vl_atual_conferido
        and not (conferidos.origem_dinamica = 1 and conferidos.vl_atual_conferido is null) as fl_mudou_atual,
        stg.ds_situacao is distinct from conferidos.ds_situacao_conferida
        and not (conferidos.origem_dinamica = 1 and conferidos.ds_situacao_conferida is null) as fl_mudou_situacao,
        coalesce(stg.dt_assinatura <> conferidos.dt_assinatura_conferida, false) as fl_mudou_assinatura
    from conferidos
    inner join {{ ref('stg_contratos') }} as stg
        on conferidos.cod_unidade_gestora = stg.cod_unidade_gestora
        and conferidos.cod_gestao = stg.cod_gestao
        and conferidos.nu_contrato = stg.nu_contrato

)

select
    comparados.cod_unidade_gestora,
    comparados.cod_gestao,
    comparados.nu_contrato,
    comparados.tipo,
    comparados.vl_original_conferido,
    comparados.vl_atual_conferido,
    comparados.ds_situacao_conferida,
    comparados.dt_assinatura_conferida,
    comparados.vl_conta,
    comparados.nu_contrato_relacionado,
    comparados.texto,
    comparados.fonte,
    comparados.dt_conferencia,
    -- O que entra no lugar do original publicado, na soma e no cálculo do saldo
    case
        when comparados.tipo in ('assinatura', 'assinatura_sem_final', 'final') then comparados.vl_conta
        else comparados.vl_original_conferido
    end as vl_original_mantido,
    comparados.fl_mudou_original,
    comparados.fl_mudou_atual,
    comparados.fl_mudou_situacao,
    comparados.fl_mudou_assinatura,
    comparados.fl_mudou_original
    or comparados.fl_mudou_atual
    or comparados.fl_mudou_situacao
    or comparados.fl_mudou_assinatura as fl_reconferir
from comparados
left join {{ ref('stg_contratos') }} as principal
    on comparados.cod_unidade_gestora = principal.cod_unidade_gestora
    and comparados.cod_gestao = principal.cod_gestao
    and comparados.nu_contrato_relacionado = principal.nu_contrato
where
    comparados.tipo <> 'em_dobro'
    or not (
        principal.nu_contrato is null
        or principal.fl_inativo
        or principal.fl_em_edicao
        or principal.fl_sem_execucao
        or principal.fl_teste
        or coalesce(principal.fl_valor_suspeito, false)
    )
