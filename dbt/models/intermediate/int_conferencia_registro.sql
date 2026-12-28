{#- Tabela, e sem laço aninhado: são poucas dezenas de linhas, mas procurá-las na
    base inteira levava minutos em cada modelo que as usa. -#}
{{ config(materialized='table', pre_hook="set local enable_nestloop = off", post_hook="analyze {{ this }}") }}

-- ─────────────────────────────────────────────────────────────────────────────
-- int_conferencia_registro.sql
-- A parte da lista conferida (stg_conferencia_registro) que ainda vale: a fonte
-- publica o mesmo original, o mesmo atual e a mesma situação do dia da
-- conferência. No registro em dobro, o que fica precisa contar na soma.
-- ─────────────────────────────────────────────────────────────────────────────

select conferidos.*
from {{ ref('stg_conferencia_registro') }} as conferidos
inner join {{ ref('stg_contratos') }} as stg
    on conferidos.cod_unidade_gestora = stg.cod_unidade_gestora
    and conferidos.cod_gestao = stg.cod_gestao
    and conferidos.nu_contrato = stg.nu_contrato
    and conferidos.vl_original_conferido = stg.vl_original
    and conferidos.vl_atual_conferido = stg.vl_atual
    and conferidos.ds_situacao_conferida = stg.ds_situacao
left join {{ ref('stg_contratos') }} as principal
    on conferidos.cod_unidade_gestora = principal.cod_unidade_gestora
    and conferidos.cod_gestao = principal.cod_gestao
    and conferidos.nu_contrato_relacionado = principal.nu_contrato
where
    conferidos.tipo <> 'em_dobro'
    or not (
        principal.nu_contrato is null
        or principal.fl_inativo
        or principal.fl_em_edicao
        or principal.fl_sem_execucao
        or principal.fl_teste
        or coalesce(principal.fl_valor_suspeito, false)
    )
