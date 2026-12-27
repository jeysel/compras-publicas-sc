-- Falha se sobrar um par possível com os dois contratos livres: seria sinal de
-- que int_contratos_repetidos precisa de mais uma rodada.

with contratos as materialized (

    select
        stg.cod_unidade_gestora,
        stg.nu_contrato,
        stg.id_contratado,
        stg.vl_original,
        stg.dt_assinatura,
        stg.sistema_origem
    from {{ ref('stg_contratos') }} as stg
    where
        stg.vl_original > 10000
        and stg.tipo_instrumento <> 'ata'
        and not stg.fl_inativo
        and not exists (
            select 1
            from {{ ref('int_contratos_repetidos') }} as repetidos
            where
                repetidos.cod_unidade_gestora = stg.cod_unidade_gestora
                and stg.nu_contrato in (repetidos.nu_contrato, repetidos.nu_contrato_sicop)
        )

)

select
    sigef.cod_unidade_gestora,
    sigef.nu_contrato as nu_contrato_sigef,
    sicop.nu_contrato as nu_contrato_sicop
from contratos as sigef
inner join contratos as sicop
    on sigef.cod_unidade_gestora = sicop.cod_unidade_gestora
    and sigef.id_contratado = sicop.id_contratado
    and sigef.vl_original = sicop.vl_original
    and abs(sigef.dt_assinatura - sicop.dt_assinatura) <= 30
where
    sigef.sistema_origem = 'SIGEF'
    and sicop.sistema_origem = 'SICOP'
