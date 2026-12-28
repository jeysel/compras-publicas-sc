{{ config(materialized='table') }}

-- ─────────────────────────────────────────────────────────────────────────────
-- int_contratos_repetidos.sql
-- Obras lançadas nos dois sistemas (specs 051 e 053). Fica o registro do SICOP;
-- este modelo lista o do SIGEF, que sai dos totais. São par, com valor original
-- igual e acima de R$ 10 mil:
--   data        mesmo órgão e fornecedor, assinaturas a até 30 dias
--   documento   mesma empresa (raiz do CNPJ), até 365 dias, e o número do
--               documento legal do SIGEF é o do contrato no SICOP. Vale também
--               entre unidades gestoras diferentes
--   valor_zero  mesmo órgão e empresa, até 365 dias, e valor atual zero no SIGEF
-- Quem só tem empresa, valor e data distante em comum fica na soma.
-- A obra do SICOP em edição, de teste ou encerrada sem execução não forma par:
-- ela não conta, e o registro do SIGEF é o que fica.
-- Cada contrato entra em um par só: primeiro por data, depois pelos outros
-- sinais, sempre com a assinatura mais próxima. A cada rodada formam par os que
-- são a melhor opção um do outro entre os que restam.
-- tests/assert_repetidos_sem_par_restante.sql avisa se faltar rodada.
-- ─────────────────────────────────────────────────────────────────────────────

{% set rodadas = 4 %}

with contratos as materialized (

    select
        cod_unidade_gestora,
        nu_contrato,
        id_contratado,
        raiz_cnpj,
        vl_original,
        vl_atual,
        dt_assinatura,
        sistema_origem,
        {{ numero_do_documento('nu_documento_legal') }} as numero_documento,
        right({{ ano_do_documento('nu_documento_legal') }}, 2) as ano_documento,
        {{ numero_da_obra('nu_contrato') }} as numero_obra,
        right({{ ano_da_obra('nu_contrato') }}, 2) as ano_obra
    from {{ ref('stg_contratos') }}
    where
        vl_original > 10000
        and tipo_instrumento <> 'ata'
        and not fl_inativo
        and not (
            sistema_origem = 'SICOP'
            and (
                coalesce(fl_em_edicao, false) or coalesce(fl_sem_execucao, false) or coalesce(fl_teste, false)
            )
        )

),

proximos as (

    select
        sigef.cod_unidade_gestora,
        sigef.nu_contrato as nu_contrato_sigef,
        sicop.cod_unidade_gestora as cod_unidade_gestora_sicop,
        sicop.nu_contrato as nu_contrato_sicop,
        abs(sigef.dt_assinatura - sicop.dt_assinatura) as dias_entre_assinaturas,
        sigef.cod_unidade_gestora = sicop.cod_unidade_gestora as fl_mesmo_orgao,
        sigef.id_contratado = sicop.id_contratado as fl_mesmo_fornecedor,
        sigef.vl_atual = 0 as fl_valor_zero,
        -- Sem ano no documento, basta o número; com ano, ele tem de bater
        coalesce(
            sigef.numero_documento = sicop.numero_obra
            and coalesce(sigef.ano_documento, sicop.ano_obra) = sicop.ano_obra,
            false
        ) as fl_mesmo_documento
    from contratos as sigef
    inner join contratos as sicop
        on sigef.vl_original = sicop.vl_original
        and (
            sigef.raiz_cnpj = sicop.raiz_cnpj
            or (sigef.cod_unidade_gestora = sicop.cod_unidade_gestora and sigef.id_contratado = sicop.id_contratado)
        )
        and abs(sigef.dt_assinatura - sicop.dt_assinatura) <= 365
    where
        sigef.sistema_origem = 'SIGEF'
        and sicop.sistema_origem = 'SICOP'

),

sinais as (

    select
        proximos.*,
        case
            when proximos.fl_mesmo_orgao and proximos.fl_mesmo_fornecedor and proximos.dias_entre_assinaturas <= 30 then 1
            when proximos.fl_mesmo_documento then 2
            when proximos.fl_mesmo_orgao and proximos.fl_valor_zero then 3
        end as ordem_sinal
    from proximos

),

candidatos as materialized (

    select
        cod_unidade_gestora,
        nu_contrato_sigef,
        cod_unidade_gestora_sicop,
        nu_contrato_sicop,
        dias_entre_assinaturas,
        ordem_sinal
    from sinais
    where ordem_sinal is not null

),
{% for rodada in range(1, rodadas + 1) %}
ordem_{{ rodada }} as (

    select
        candidatos.*,
        row_number() over (
            partition by candidatos.cod_unidade_gestora, candidatos.nu_contrato_sigef
            order by
                candidatos.ordem_sinal, candidatos.dias_entre_assinaturas,
                candidatos.nu_contrato_sicop, candidatos.cod_unidade_gestora_sicop
        ) as ordem_sigef,
        row_number() over (
            partition by candidatos.cod_unidade_gestora_sicop, candidatos.nu_contrato_sicop
            order by
                candidatos.ordem_sinal, candidatos.dias_entre_assinaturas,
                candidatos.nu_contrato_sigef, candidatos.cod_unidade_gestora
        ) as ordem_sicop
    from candidatos
    where
        true
        {%- for anterior in range(1, rodada) %}
        and not exists (
            select 1
            from pares_{{ anterior }} as par
            where
                (
                    par.cod_unidade_gestora = candidatos.cod_unidade_gestora
                    and par.nu_contrato_sigef = candidatos.nu_contrato_sigef
                )
                or (
                    par.cod_unidade_gestora_sicop = candidatos.cod_unidade_gestora_sicop
                    and par.nu_contrato_sicop = candidatos.nu_contrato_sicop
                )
        )
        {%- endfor %}

),

pares_{{ rodada }} as materialized (

    select
        cod_unidade_gestora,
        nu_contrato_sigef,
        cod_unidade_gestora_sicop,
        nu_contrato_sicop,
        dias_entre_assinaturas,
        ordem_sinal
    from ordem_{{ rodada }}
    where ordem_sigef = 1 and ordem_sicop = 1

),
{% endfor %}
pares as (
    {% for rodada in range(1, rodadas + 1) %}
    select * from pares_{{ rodada }}
    {{ 'union all' if not loop.last }}
    {%- endfor %}
),

-- Repetições conferidas uma a uma, que a regra não alcança
conferidos as (

    select
        contratos.cod_unidade_gestora,
        contratos.nu_contrato
    from contratos
    inner join (
        values
        ('260001', '2026CT003380'),
        ('260001', '2026CT003387')
    ) as lista (cod_unidade_gestora, nu_contrato)
        on contratos.cod_unidade_gestora = lista.cod_unidade_gestora
        and contratos.nu_contrato = lista.nu_contrato

)

select
    cod_unidade_gestora,
    nu_contrato_sigef as nu_contrato,
    cod_unidade_gestora_sicop,
    nu_contrato_sicop,
    dias_entre_assinaturas,
    (array['data', 'documento', 'valor_zero'])[ordem_sinal] as origem
from pares

union all

select
    conferidos.cod_unidade_gestora,
    conferidos.nu_contrato,
    null as cod_unidade_gestora_sicop,
    null as nu_contrato_sicop,
    null as dias_entre_assinaturas,
    'conferido' as origem
from conferidos
where not exists (
    select 1
    from pares
    where
        pares.cod_unidade_gestora = conferidos.cod_unidade_gestora
        and pares.nu_contrato_sigef = conferidos.nu_contrato
)
