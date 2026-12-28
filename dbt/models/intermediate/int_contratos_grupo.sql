{#- Os CTEs não têm estatística: o Postgres estima uma linha e escolhe laço aninhado,
    que leva minutos. Sem ele, são segundos. Vale só nesta transação. -#}
{{ config(materialized='table', pre_hook="set local enable_nestloop = off") }}

-- ─────────────────────────────────────────────────────────────────────────────
-- int_contratos_grupo.sql
-- Registros do SIGEF que são o mesmo contrato (spec 051): renovação, aditivo com
-- número próprio, lote ou unidade. Uma linha por registro que tem ao menos um par.
-- São par os registros da mesma unidade gestora, gestão e empresa (raiz do CNPJ), com o mesmo número
-- de documento legal, sem anos de documento diferentes entre si, e mais um sinal:
--   mesmo edital (só o número)
--   mesmo ano de documento, quando falta o edital de um dos dois
--   mesmo ano de documento e edital diferente, com a mesma assinatura, o mesmo
--   valor original ou o mesmo começo de objeto
--   sem ano em um deles e sem edital comparável, assinaturas a até 15 dias
-- Documento sem ano que serviria a contratos de anos diferentes fica sozinho.
-- O grupo junta também os pares dos pares. O teste de fl_completo avisa se faltar
-- rodada.
-- Registro com valor em conferência só entra se já foi conferido e conta, ou se foi
-- encerrado muito abaixo de um original de porte comum: aí a diferença pode ser o
-- saldo que seguiu para outro número (int_contratos_valor). Os demais ficam fora,
-- porque um valor errado mudaria a conta dos outros registros do grupo.
-- É uma aproximação: depende do documento e do edital que a fonte publica.
-- ─────────────────────────────────────────────────────────────────────────────

{% set rodadas = 5 %}

with textos as (

    select
        stg.cod_unidade_gestora,
        stg.cod_gestao,
        stg.nu_contrato,
        coalesce(stg.raiz_cnpj, stg.id_contratado) as empresa,
        stg.vl_original,
        stg.dt_assinatura,
        stg.ano_assinatura,
        {{ numeros_do_texto('stg.nu_documento_legal') }} as numeros_documento,
        {{ numeros_do_texto('stg.nu_edital') }} as numeros_edital,
        case
            when not coalesce(stg.fl_texto_omitido, false)
                then left(regexp_replace(lower(left(stg.ds_objeto, 200)), '\W+', '', 'g'), 80)
        end as comeco_objeto
    from {{ ref('stg_contratos') }} as stg
    left join {{ ref('int_contratos_repetidos') }} as repetidos
        on stg.cod_unidade_gestora = repetidos.cod_unidade_gestora
        and stg.nu_contrato = repetidos.nu_contrato
    left join {{ ref('int_conferencia_registro') }} as conferencia
        on stg.cod_unidade_gestora = conferencia.cod_unidade_gestora
        and stg.cod_gestao is not distinct from conferencia.cod_gestao
        and stg.nu_contrato = conferencia.nu_contrato
    where
        stg.sistema_origem = 'SIGEF'
        and stg.tipo_instrumento <> 'ata'
        and not stg.fl_inativo
        and not stg.fl_em_edicao
        and not stg.fl_sem_execucao
        and not stg.fl_teste
        and (
            not coalesce(stg.fl_valor_suspeito, false)
            or coalesce(conferencia.tipo in ('original', 'original_sem_final', 'final', 'assinatura_sem_final'), false)
            or (
                stg.ds_situacao = 'Encerrado'
                and stg.vl_atual > 0
                and stg.vl_original > {{ var('valor_suspeito_razao_max') }} * stg.vl_atual
                and stg.vl_original <= {{ var('valor_suspeito_teto_zero') }}
            )
        )
        and repetidos.nu_contrato is null

),

registros as materialized (

    select
        row_number() over (order by cod_unidade_gestora, cod_gestao, nu_contrato) as id_registro,
        cod_unidade_gestora,
        cod_gestao,
        nu_contrato,
        empresa,
        vl_original,
        dt_assinatura,
        case when length(comeco_objeto) >= 40 then comeco_objeto end as comeco_objeto,
        {{ numero_do_grupo('numeros_documento', 'ano_assinatura') }} as numero_documento,
        {{ ano_do_grupo('numeros_documento', 'ano_assinatura') }} as ano_documento,
        {{ numero_do_edital('numeros_edital') }} as numero_edital
    from textos

),

candidatos as materialized (

    select
        um.id_registro,
        outro.id_registro as id_outro,
        um.ano_documento,
        outro.ano_documento as ano_outro
    from registros as um
    inner join registros as outro
        on um.cod_unidade_gestora = outro.cod_unidade_gestora
        and um.cod_gestao is not distinct from outro.cod_gestao
        and um.empresa = outro.empresa
        and um.numero_documento = outro.numero_documento
        and um.id_registro <> outro.id_registro
    where
        (um.ano_documento = outro.ano_documento or um.ano_documento is null or outro.ano_documento is null)
        and case
            when um.numero_edital = outro.numero_edital then true
            when um.ano_documento = outro.ano_documento
                then
                    um.numero_edital is null
                    or outro.numero_edital is null
                    or um.dt_assinatura = outro.dt_assinatura
                    or um.vl_original = outro.vl_original
                    or coalesce(um.comeco_objeto = outro.comeco_objeto, false)
            else
                (um.numero_edital is null or outro.numero_edital is null)
                and abs(um.dt_assinatura - outro.dt_assinatura) <= 15
        end

),

sem_ano_definido as (

    select id_registro
    from candidatos
    where ano_documento is null
    group by id_registro
    having count(distinct ano_outro) > 1

),

pares as materialized (

    select
        id_registro,
        id_outro
    from candidatos
    where
        id_registro not in (select id_registro from sem_ano_definido)
        and id_outro not in (select id_registro from sem_ano_definido)

),

{#- Cada registro começa com o próprio código e, a cada rodada, fica com o menor
    entre o seu e os dos seus pares. -#}
rodada_0 as (

    select distinct
        id_registro,
        id_registro as grupo
    from pares

),
{% for rodada in range(1, rodadas + 1) %}
rodada_{{ rodada }} as materialized (

    select
        atual.id_registro,
        least(min(atual.grupo), min(vizinho.grupo)) as grupo
    from rodada_{{ rodada - 1 }} as atual
    inner join pares on atual.id_registro = pares.id_registro
    inner join rodada_{{ rodada - 1 }} as vizinho on pares.id_outro = vizinho.id_registro
    group by atual.id_registro

),
{% endfor %}
com_grupo as (

    select
        registros.cod_unidade_gestora,
        registros.cod_gestao,
        registros.nu_contrato,
        concat_ws('|', primeiro.cod_unidade_gestora, primeiro.cod_gestao, primeiro.nu_contrato) as cod_grupo,
        left(registros.nu_contrato, 4)::integer as exercicio,
        final.grupo = penultima.grupo as fl_completo
    from rodada_{{ rodadas }} as final
    inner join rodada_{{ rodadas - 1 }} as penultima on final.id_registro = penultima.id_registro
    inner join registros on final.id_registro = registros.id_registro
    inner join registros as primeiro on final.grupo = primeiro.id_registro

)

select
    com_grupo.*,
    count(*) over (partition by com_grupo.cod_grupo) as qt_registros
from com_grupo
