-- ─────────────────────────────────────────────────────────────────────────────
-- int_reconferir.sql
-- Registros conferidos em que a fonte mudou alguma coisa depois (spec 058). A
-- correção continua valendo; a lista é para uma pessoa conferir de novo.
-- fl_mudou_ano vem à parte porque muda a soma dos anos.
-- O publicado vem de stg_contratos, e não de mart_contrato: lá a ata tem valor nulo
-- (só o limite), e toda ata conferida parecia ter mudado (spec 057).
-- ─────────────────────────────────────────────────────────────────────────────

select
    conferencia.cod_unidade_gestora,
    conferencia.cod_gestao,
    conferencia.nu_contrato,
    conferencia.tipo,
    conferencia.vl_original_conferido,
    contratos.vl_original as vl_original_publicado,
    conferencia.vl_atual_conferido,
    contratos.vl_atual as vl_atual_publicado,
    conferencia.ds_situacao_conferida,
    contratos.ds_situacao as ds_situacao_publicada,
    conferencia.dt_assinatura_conferida,
    contratos.dt_assinatura as dt_assinatura_publicada,
    coalesce(
        extract(year from conferencia.dt_assinatura_conferida) <> contratos.ano_assinatura, false
    ) as fl_mudou_ano,
    conferencia.dt_conferencia
from {{ ref('int_conferencia_registro') }} as conferencia
inner join {{ ref('stg_contratos') }} as contratos
    on conferencia.cod_unidade_gestora = contratos.cod_unidade_gestora
    and conferencia.nu_contrato = contratos.nu_contrato
where conferencia.fl_reconferir

union all

select
    contratos.cod_unidade_gestora,
    contratos.cod_gestao,
    contratos.nu_contrato,
    'valor_excluido',
    excecao.vl_original_conferido,
    contratos.vl_original,
    excecao.vl_atual_conferido,
    contratos.vl_atual,
    excecao.ds_situacao_conferida,
    contratos.ds_situacao,
    null,
    contratos.dt_assinatura,
    false,
    excecao.dt_conferencia
from {{ ref('stg_excecao_valor') }} as excecao
inner join {{ ref('stg_contratos') }} as contratos
    on excecao.cod_unidade_gestora = contratos.cod_unidade_gestora
    and excecao.nu_contrato = contratos.nu_contrato
where
    (contratos.vl_original, contratos.vl_atual, contratos.ds_situacao)
    is distinct from (excecao.vl_original_conferido, excecao.vl_atual_conferido, excecao.ds_situacao_conferida)
    and not exists (
        select 1
        from {{ ref('int_conferencia_registro') }} as conferencia
        where
            conferencia.cod_unidade_gestora = excecao.cod_unidade_gestora
            and conferencia.nu_contrato = excecao.nu_contrato
    )
