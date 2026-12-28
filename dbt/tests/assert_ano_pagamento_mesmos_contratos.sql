-- O pago do ano é dos mesmos contratos do contratado: quantidade e valor têm de
-- ser os de mart_ano (spec 055).

select
    pagos.ano,
    pagos.tipo_instrumento,
    pagos.qt_contratos,
    pagos.vl_contratado
from {{ ref('mart_ano_pagamento') }} as pagos
left join {{ ref('mart_ano') }} as anos
    on pagos.ano = anos.ano
    and pagos.tipo_instrumento = anos.tipo_instrumento
where (pagos.qt_contratos, pagos.vl_contratado) is distinct from (anos.qt_contratos, anos.vl_original)
