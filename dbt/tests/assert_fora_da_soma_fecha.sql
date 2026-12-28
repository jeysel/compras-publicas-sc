-- Todo registro está em um lugar só (spec 053): fora da soma, ata, assinado
-- depois do corte ou contado. A soma das quatro partes é o total de registros.

with partes as (

    select
        count(*) as qt_registros,
        count(*) filter (where tipo_instrumento <> 'ata' and motivo_fora is not null) as qt_fora,
        count(*) filter (where tipo_instrumento = 'ata') as qt_atas,
        count(*) filter (where fl_conta_no_total and fl_depois_do_corte) as qt_depois_do_corte
    from {{ ref('mart_contrato') }}

),

contados as (

    select sum(qt_contratos) as qt_contados
    from {{ ref('mart_ano') }}
    where tipo_instrumento <> 'ata'

),

origem as (

    select count(*) as qt_origem
    from {{ ref('stg_contratos') }}

)

select *
from partes
cross join contados
cross join origem
where
    qt_registros <> qt_origem
    or qt_fora + qt_atas + qt_depois_do_corte + qt_contados <> qt_registros
