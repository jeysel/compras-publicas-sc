{{ config(materialized='table', pre_hook="set local enable_nestloop = off") }}

-- ─────────────────────────────────────────────────────────────────────────────
-- int_contratos_mudanca_unidade.sql
-- Contratos cadastrados em duas unidades gestoras quando o órgão mudou de código
-- (spec 062). Modelo próprio para preservar a garantia de unidade única em
-- int_contratos_grupo.
--
-- Condições para formar par (todas obrigatórias):
--   1. Unidades de um par em stg_unidades_sucessoras (ou cadeia de 2–3 passos).
--   2. Mesma empresa pela raiz do CNPJ.
--   3. Mesmo número de documento legal (ou mesmo nu_contrato no SICOP), ou mesmo
--      edital e processo.
--   4. Assinaturas a até 30 dias uma da outra.
--   5. Nenhum sinal contrário de lote ou item diferente no objeto/resumo.
--   6. O registro da unidade nova entra na soma (não está fora por outro motivo).
--
-- Classificação (sempre pelo valor na assinatura já corrigido na spec 058):
--   anos_diferentes   assinaturas em anos diferentes -> não altera soma
--   repetido          valores na assinatura diferem até 1% -> antigo sai da soma
--                     (motivo_fora = 'mudou_unidade') e pago/empenhado juntam no novo
--   saldo_transferido antigo encerrado com saldo e novo entre 80% e 125% do saldo
--                     -> antigo conta pelo valor final, novo pelo próprio valor
--   renovacao         novo começa perto ou depois do fim do antigo -> ambos contam
--   duvida            qualquer outro -> não altera soma
-- ─────────────────────────────────────────────────────────────────────────────

{% set rodadas = 4 %}

with sucessoras_diretas as (

    select
        cod_unidade_origem,
        cod_unidade_destino,
        1 as distancia_cadeia
    from {{ ref('stg_unidades_sucessoras') }}

),

sucessoras as (

    select
        cod_unidade_origem,
        cod_unidade_destino,
        distancia_cadeia
    from sucessoras_diretas

    union all

    select
        a.cod_unidade_origem,
        b.cod_unidade_destino,
        2 as distancia_cadeia
    from sucessoras_diretas as a
    inner join sucessoras_diretas as b
        on a.cod_unidade_destino = b.cod_unidade_origem

    union all

    select
        a.cod_unidade_origem,
        c.cod_unidade_destino,
        3 as distancia_cadeia
    from sucessoras_diretas as a
    inner join sucessoras_diretas as b
        on a.cod_unidade_destino = b.cod_unidade_origem
    inner join sucessoras_diretas as c
        on b.cod_unidade_destino = c.cod_unidade_origem

),

base as materialized (

    select
        stg.cod_unidade_gestora,
        stg.cod_gestao,
        stg.nu_contrato,
        stg.sistema_origem,
        stg.raiz_cnpj,
        stg.dt_assinatura,
        stg.ano_assinatura,
        stg.dt_inicio,
        stg.dt_fim,
        stg.ds_situacao,
        coalesce(conferencia.vl_original_mantido, stg.vl_original) as vl_assinatura,
        stg.vl_atual,
        stg.tipo_instrumento <> 'ata'
        and not coalesce(stg.fl_inativo, false)
        and not coalesce(stg.fl_em_edicao, false)
        and not coalesce(stg.fl_sem_execucao, false)
        and not coalesce(stg.fl_teste, false)
        and repetidos.nu_contrato is null
        and coalesce(conferencia.tipo, '') <> 'em_dobro'
        and not (
            coalesce(stg.fl_valor_suspeito, false)
            and not coalesce(conferencia.tipo in ('original', 'original_sem_final', 'final', 'assinatura_sem_final'), false)
        ) as fl_entra_na_soma,
        {{ numero_do_grupo(numeros_do_texto('stg.nu_documento_legal'), 'stg.ano_assinatura') }} as numero_documento,
        {{ ano_do_grupo(numeros_do_texto('stg.nu_documento_legal'), 'stg.ano_assinatura') }} as ano_documento,
        nullif(regexp_replace(upper(coalesce(stg.nu_processo, '')), '[^A-Z0-9]', '', 'g'), '') as processo_norm,
        nullif(regexp_replace(upper(coalesce(stg.nu_edital, '')), '[^A-Z0-9]', '', 'g'), '') as edital_norm,
        substring(lower(coalesce(stg.ds_resumo, '') || ' ' || coalesce(stg.ds_objeto, '')) from '\mlote\s+([0-9]+|[ivx]+)\M') as lote,
        substring(lower(coalesce(stg.ds_resumo, '') || ' ' || coalesce(stg.ds_objeto, '')) from '\mitem\s+([0-9]+)\M') as item
    from {{ ref('stg_contratos') }} as stg
    left join {{ ref('int_contratos_repetidos') }} as repetidos
        on stg.cod_unidade_gestora = repetidos.cod_unidade_gestora
        and stg.nu_contrato = repetidos.nu_contrato
    left join {{ ref('int_conferencia_registro') }} as conferencia
        on stg.cod_unidade_gestora = conferencia.cod_unidade_gestora
        and stg.cod_gestao is not distinct from conferencia.cod_gestao
        and stg.nu_contrato = conferencia.nu_contrato
    where
        stg.tipo_instrumento <> 'ata'
        and stg.raiz_cnpj is not null
        and not coalesce(stg.fl_inativo, false)
        and not coalesce(stg.fl_em_edicao, false)
        and not coalesce(stg.fl_sem_execucao, false)
        and not coalesce(stg.fl_teste, false)
        and repetidos.nu_contrato is null
        and coalesce(conferencia.tipo, '') <> 'em_dobro'

),

candidatos as materialized (

    select
        orig.cod_unidade_gestora as cod_unidade_origem,
        orig.cod_gestao as cod_gestao_origem,
        orig.nu_contrato as nu_contrato_origem,
        dest.cod_unidade_gestora as cod_unidade_destino,
        dest.cod_gestao as cod_gestao_destino,
        dest.nu_contrato as nu_contrato_destino,
        suc.distancia_cadeia,
        abs(orig.dt_assinatura - dest.dt_assinatura) as dias_entre_assinaturas,
        orig.ano_assinatura as ano_origem,
        dest.ano_assinatura as ano_destino,
        orig.vl_assinatura as vl_assinatura_origem,
        orig.vl_atual as vl_atual_origem,
        orig.ds_situacao as situacao_origem,
        orig.dt_fim as dt_fim_origem,
        dest.vl_assinatura as vl_assinatura_destino,
        dest.dt_inicio as dt_inicio_destino,
        case
            when orig.vl_assinatura > 0 and dest.vl_assinatura > 0
                then abs(dest.vl_assinatura - orig.vl_assinatura) / greatest(dest.vl_assinatura, orig.vl_assinatura)
            else 1.0
        end as dif_relativa
    from base as orig
    inner join sucessoras as suc
        on orig.cod_unidade_gestora = suc.cod_unidade_origem
    inner join base as dest
        on suc.cod_unidade_destino = dest.cod_unidade_gestora
        and orig.raiz_cnpj = dest.raiz_cnpj
        and dest.fl_entra_na_soma
        and abs(orig.dt_assinatura - dest.dt_assinatura) <= 30
    where
        orig.fl_entra_na_soma
        and (
            (
                orig.sistema_origem = 'SICOP'
                and dest.sistema_origem = 'SICOP'
                and orig.nu_contrato = dest.nu_contrato
            )
            or (
                orig.numero_documento is not null
                and orig.numero_documento = dest.numero_documento
                and (
                    orig.ano_documento = dest.ano_documento
                    or orig.ano_documento is null
                    or dest.ano_documento is null
                )
            )
            or (
                length(orig.processo_norm) >= 6
                and orig.processo_norm = dest.processo_norm
                and length(orig.edital_norm) >= 4
                and orig.edital_norm = dest.edital_norm
            )
        )
        -- Nenhum sinal contrário de lote ou item diferente
        and not (orig.lote is not null and dest.lote is not null and orig.lote <> dest.lote)
        and not (orig.item is not null and dest.item is not null and orig.item <> dest.item)

),
{% for rodada in range(1, rodadas + 1) %}
ordem_{{ rodada }} as (

    select
        candidatos.*,
        row_number() over (
            partition by candidatos.cod_unidade_origem, candidatos.nu_contrato_origem
            order by
                candidatos.distancia_cadeia asc,
                candidatos.dif_relativa asc,
                candidatos.dias_entre_assinaturas asc,
                candidatos.cod_unidade_destino asc,
                candidatos.nu_contrato_destino asc
        ) as ordem_orig,
        row_number() over (
            partition by candidatos.cod_unidade_destino, candidatos.nu_contrato_destino
            order by
                candidatos.distancia_cadeia asc,
                candidatos.dif_relativa asc,
                candidatos.dias_entre_assinaturas asc,
                candidatos.cod_unidade_origem desc,
                candidatos.nu_contrato_origem asc
        ) as ordem_dest
    from candidatos
    where
        true
        {%- for anterior in range(1, rodada) %}
        and not exists (
            select 1
            from pares_{{ anterior }} as par
            where
                (
                    par.cod_unidade_origem = candidatos.cod_unidade_origem
                    and par.nu_contrato_origem = candidatos.nu_contrato_origem
                )
                or (
                    par.cod_unidade_destino = candidatos.cod_unidade_destino
                    and par.nu_contrato_destino = candidatos.nu_contrato_destino
                )
        )
        {%- endfor %}

),

pares_{{ rodada }} as materialized (

    select *
    from ordem_{{ rodada }}
    where ordem_orig = 1 and ordem_dest = 1

),
{% endfor %}
pares as (
    {% for rodada in range(1, rodadas + 1) %}
    select * from pares_{{ rodada }}
    {{ 'union all' if not loop.last }}
    {%- endfor %}
),

classificados as (

    select
        cod_unidade_origem,
        cod_gestao_origem,
        nu_contrato_origem,
        cod_unidade_destino,
        cod_gestao_destino,
        nu_contrato_destino,
        dias_entre_assinaturas,
        ano_origem,
        ano_destino,
        vl_assinatura_origem,
        vl_atual_origem,
        vl_assinatura_destino,
        case
            when ano_origem <> ano_destino then 'anos_diferentes'
            when dif_relativa <= 0.01 then 'repetido'
            when
                situacao_origem = 'Encerrado'
                and vl_atual_origem < vl_assinatura_origem
                and vl_assinatura_destino between 0.80 * (vl_assinatura_origem - vl_atual_origem)
                    and 1.25 * (vl_assinatura_origem - vl_atual_origem)
                then 'saldo_transferido'
            when
                dt_fim_origem is not null
                and dt_inicio_destino is not null
                and dt_inicio_destino >= dt_fim_origem - interval '30 days'
                then 'renovacao'
            else 'duvida'
        end as caso
    from pares

),

-- Resolve cadeias de 3+ unidades (A -> B -> C): se B também é repetido em C,
-- o destino final de A para soma de pagamentos e link é C.
cadeia_1 as (

    select
        c.*,
        coalesce(p2.cod_unidade_destino, c.cod_unidade_destino) as cod_unidade_destino_final,
        coalesce(p2.nu_contrato_destino, c.nu_contrato_destino) as nu_contrato_destino_final
    from classificados as c
    left join classificados as p2
        on c.caso = 'repetido'
        and p2.caso = 'repetido'
        and c.cod_unidade_destino = p2.cod_unidade_origem
        and c.nu_contrato_destino = p2.nu_contrato_origem

),

cadeia_2 as (

    select
        c.cod_unidade_origem,
        c.cod_gestao_origem,
        c.nu_contrato_origem,
        c.cod_unidade_destino,
        c.cod_gestao_destino,
        c.nu_contrato_destino,
        coalesce(p3.cod_unidade_destino, c.cod_unidade_destino_final) as cod_unidade_destino_final,
        coalesce(p3.nu_contrato_destino, c.nu_contrato_destino_final) as nu_contrato_destino_final,
        c.dias_entre_assinaturas,
        c.ano_origem,
        c.ano_destino,
        c.vl_assinatura_origem,
        c.vl_atual_origem,
        c.vl_assinatura_destino,
        c.caso
    from cadeia_1 as c
    left join classificados as p3
        on c.caso = 'repetido'
        and p3.caso = 'repetido'
        and c.cod_unidade_destino_final = p3.cod_unidade_origem
        and c.nu_contrato_destino_final = p3.nu_contrato_origem

),

-- Par conferido um a um (sem regra geral entre 520001 e 520087):
-- 520087/2026CT001965 é saldo do contrato 031/2024 que já conta inteiro em
-- 520001/2024CT000746; o registro novo sai da soma e junta execução no antigo.
pares_conferidos as (

    select
        novo.cod_unidade_gestora as cod_unidade_origem,
        novo.cod_gestao as cod_gestao_origem,
        novo.nu_contrato as nu_contrato_origem,
        antigo.cod_unidade_gestora as cod_unidade_destino,
        antigo.cod_gestao as cod_gestao_destino,
        antigo.nu_contrato as nu_contrato_destino,
        antigo.cod_unidade_gestora as cod_unidade_destino_final,
        antigo.nu_contrato as nu_contrato_destino_final,
        abs(novo.dt_assinatura - antigo.dt_assinatura)::integer as dias_entre_assinaturas,
        novo.ano_assinatura as ano_origem,
        antigo.ano_assinatura as ano_destino,
        novo.vl_assinatura as vl_assinatura_origem,
        novo.vl_atual as vl_atual_origem,
        antigo.vl_assinatura as vl_assinatura_destino,
        'repetido'::text as caso
    from base as novo
    inner join base as antigo
        on novo.cod_unidade_gestora = '520087'
        and novo.nu_contrato = '2026CT001965'
        and antigo.cod_unidade_gestora = '520001'
        and antigo.nu_contrato = '2024CT000746'
    where
        novo.fl_entra_na_soma
        and antigo.fl_entra_na_soma

)

select * from cadeia_2
union all
select * from pares_conferidos
