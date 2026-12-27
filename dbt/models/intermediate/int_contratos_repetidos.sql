{{ config(materialized='table') }}

-- ─────────────────────────────────────────────────────────────────────────────
-- int_contratos_repetidos.sql
-- Obras lançadas nos dois sistemas (spec 051): mesmo órgão, fornecedor e valor
-- original acima de R$ 10 mil, com assinaturas a até 30 dias uma da outra. Fica
-- o registro do SICOP; este modelo lista o do SIGEF, que sai dos totais.
-- Cada contrato entra em um par só, com o de data mais próxima: a cada rodada
-- formam par os que são a melhor opção um do outro entre os que restam.
-- tests/assert_repetidos_sem_par_restante.sql avisa se faltar rodada.
-- ─────────────────────────────────────────────────────────────────────────────

{% set rodadas = 4 %}

with contratos as materialized (

    select
        cod_unidade_gestora,
        nu_contrato,
        id_contratado,
        vl_original,
        dt_assinatura,
        sistema_origem
    from {{ ref('stg_contratos') }}
    where
        vl_original > 10000
        and tipo_instrumento <> 'ata'
        and not fl_inativo

),

candidatos as materialized (

    select
        sigef.cod_unidade_gestora,
        sigef.nu_contrato as nu_contrato_sigef,
        sicop.nu_contrato as nu_contrato_sicop,
        abs(sigef.dt_assinatura - sicop.dt_assinatura) as dias_entre_assinaturas
    from contratos as sigef
    inner join contratos as sicop
        on sigef.cod_unidade_gestora = sicop.cod_unidade_gestora
        and sigef.id_contratado = sicop.id_contratado
        and sigef.vl_original = sicop.vl_original
        and abs(sigef.dt_assinatura - sicop.dt_assinatura) <= 30
    where
        sigef.sistema_origem = 'SIGEF'
        and sicop.sistema_origem = 'SICOP'

),
{% for rodada in range(1, rodadas + 1) %}
ordem_{{ rodada }} as (

    select
        candidatos.*,
        row_number() over (
            partition by candidatos.cod_unidade_gestora, candidatos.nu_contrato_sigef
            order by candidatos.dias_entre_assinaturas, candidatos.nu_contrato_sicop
        ) as ordem_sigef,
        row_number() over (
            partition by candidatos.cod_unidade_gestora, candidatos.nu_contrato_sicop
            order by candidatos.dias_entre_assinaturas, candidatos.nu_contrato_sigef
        ) as ordem_sicop
    from candidatos
    where
        true
        {%- for anterior in range(1, rodada) %}
        and not exists (
            select 1
            from pares_{{ anterior }} as par
            where
                par.cod_unidade_gestora = candidatos.cod_unidade_gestora
                and (
                    par.nu_contrato_sigef = candidatos.nu_contrato_sigef
                    or par.nu_contrato_sicop = candidatos.nu_contrato_sicop
                )
        )
        {%- endfor %}

),

pares_{{ rodada }} as materialized (

    select
        cod_unidade_gestora,
        nu_contrato_sigef,
        nu_contrato_sicop,
        dias_entre_assinaturas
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
    nu_contrato_sicop,
    dias_entre_assinaturas,
    'regra' as origem
from pares

union all

select
    conferidos.cod_unidade_gestora,
    conferidos.nu_contrato,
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
