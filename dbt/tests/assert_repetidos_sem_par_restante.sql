-- Falha se sobrar um par possível com os dois contratos livres: seria sinal de
-- que int_contratos_repetidos precisa de mais uma rodada.

with contratos as materialized (

    select
        stg.cod_unidade_gestora,
        stg.nu_contrato,
        stg.id_contratado,
        stg.raiz_cnpj,
        stg.vl_original,
        stg.vl_atual,
        stg.dt_assinatura,
        stg.sistema_origem,
        {{ numero_do_documento('stg.nu_documento_legal') }} as numero_documento,
        right({{ ano_do_documento('stg.nu_documento_legal') }}, 2) as ano_documento,
        {{ numero_da_obra('stg.nu_contrato') }} as numero_obra,
        right({{ ano_da_obra('stg.nu_contrato') }}, 2) as ano_obra
    from {{ ref('stg_contratos') }} as stg
    where
        stg.vl_original > 10000
        and stg.tipo_instrumento <> 'ata'
        and not stg.fl_inativo
        and not (stg.sistema_origem = 'SICOP' and (stg.fl_em_edicao or stg.fl_sem_execucao or stg.fl_teste))
        and not exists (
            select 1
            from {{ ref('int_contratos_repetidos') }} as repetidos
            where
                (repetidos.cod_unidade_gestora = stg.cod_unidade_gestora and repetidos.nu_contrato = stg.nu_contrato)
                or (
                    repetidos.cod_unidade_gestora_sicop = stg.cod_unidade_gestora
                    and repetidos.nu_contrato_sicop = stg.nu_contrato
                )
        )

)

select
    sigef.cod_unidade_gestora,
    sigef.nu_contrato as nu_contrato_sigef,
    sicop.nu_contrato as nu_contrato_sicop
from contratos as sigef
inner join contratos as sicop on sigef.vl_original = sicop.vl_original
where
    sigef.sistema_origem = 'SIGEF'
    and sicop.sistema_origem = 'SICOP'
    and (
        (
            sigef.cod_unidade_gestora = sicop.cod_unidade_gestora
            and sigef.id_contratado = sicop.id_contratado
            and abs(sigef.dt_assinatura - sicop.dt_assinatura) <= 30
        )
        or (
            sigef.raiz_cnpj = sicop.raiz_cnpj
            and abs(sigef.dt_assinatura - sicop.dt_assinatura) <= 365
            and (
                (
                    sigef.numero_documento = sicop.numero_obra
                    and coalesce(sigef.ano_documento, sicop.ano_obra) = sicop.ano_obra
                )
                or (sigef.cod_unidade_gestora = sicop.cod_unidade_gestora and sigef.vl_atual = 0)
            )
        )
    )
