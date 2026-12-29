-- ─────────────────────────────────────────────────────────────────────────────
-- stg_excecao_valor.sql
-- Contratos com valor conferido um a um e considerado errado na fonte (specs
-- 021 e 051). A chave é composta porque o número se repete entre órgãos. É
-- modelo, e não seed, porque `dbt seed` nunca roda em base real.
-- Valores e situação são os que a fonte publicava na conferência. Se um deles
-- mudar em uma carga nova, a exceção continua valendo e o registro entra na lista
-- de reconferir (int_reconferir, spec 058).
-- ─────────────────────────────────────────────────────────────────────────────

{% set portal = 'Página de detalhe do contrato no Portal da Transparência de SC' %}
{% set auditoria = 'Comparação do objeto e do órgão com o valor publicado (spec 021)' %}
{% set aceitas = adapter.get_relation(
    database=target.database, schema='control', identifier='conferencia_aceita'
) if execute else none %}

with todas as (

    select
        cod_unidade_gestora::varchar as cod_unidade_gestora,
        nu_contrato::varchar as nu_contrato,
        vl_original::numeric(18, 2) as vl_original_conferido,
        vl_atual::numeric(18, 2) as vl_atual_conferido,
        ds_situacao::text as ds_situacao_conferida,
        motivo::text as motivo,
        fonte::text as fonte,
        dt_conferencia::date as dt_conferencia
    from (
        values
        (
            '540091', '2024CT010186', 10495768960.16, 10495768960.16, 'Vencido',
            'Peças registradas por R$ 10,50 bi',
            '{{ auditoria }}', '2026-08-21'
        ),
        (
            '540096', '2022CT005403', 6476368432.60, 6474559478.26, 'Encerrado',
            'Registrado por R$ 6,48 bi',
            '{{ auditoria }}', '2026-08-21'
        ),
        (
            '530001', '2020CT004866', 6270672958.20, 354622.42, 'Encerrado',
            'Registrado por R$ 6,27 bi, com R$ 354,6 mil atuais',
            '{{ auditoria }}', '2026-08-21'
        ),
        (
            '160085', '2025CT003501', 4466169730.55, 4468518422.16, 'Em Execução Especial',
            'Registrado por R$ 4,47 bi',
            '{{ auditoria }}', '2026-08-21'
        ),
        (
            '440023', '2024CT009992', 330796160.00, 330796160.00, 'Em edição',
            'Limpeza e copa por R$ 330,80 mi',
            '{{ auditoria }}', '2026-12-06'
        ),
        (
            '450001', 'CT-00079/2022/SED', 336546460.00, 3939286.64, 'Concluído',
            'Quadra escolar por R$ 336,55 mi, com R$ 3,94 mi atuais',
            '{{ auditoria }}', '2026-12-06'
        ),
        (
            '540001', 'IN-00040/2026/SEJURI-Inativo', 167837207.46, 167837207.46, 'Inativado',
            'Registro inativo de CT-00040/2026/SEJURI',
            '{{ auditoria }}', '2026-12-06'
        ),
        (
            '540096', '2026CT000778', 104423500.00, 104423500.00, 'Em Execução Especial',
            'Registrado por R$ 104.423.500,00, com R$ 25.000,00 empenhados',
            '{{ portal }}', '2026-12-27'
        ),
        (
            '470022', '2020CT003997', 398608678.40, 398608678.40, 'Vencido',
            'Registrado por R$ 398.608.678,40, com R$ 3.585.710,07 pagos e vigência encerrada',
            '{{ portal }}', '2026-12-27'
        ),
        (
            '160085', '2020CT004370', 155939870.64, 2080737.04, 'Vencido',
            'Registrado por R$ 155.939.870,64, com R$ 1.179.473,32 pagos: ajuste de R$ 154.598.720,00 desfeito em 9 dias',
            '{{ portal }}', '2026-12-27'
        ),
        (
            '160020', '2022CT000803', 276014837.25, 274752894.02, 'Encerrado',
            'Registrado por R$ 276.014.837,25, com R$ 6.659.561,44 pagos: um aditivo de R$ 268,5 mi',
            '{{ portal }}', '2026-12-27'
        )
    ) as conferidos (
        cod_unidade_gestora, nu_contrato, vl_original, vl_atual, ds_situacao, motivo, fonte, dt_conferencia
    )
    {% if aceitas is not none %}

    union all

    select
        cod_unidade_gestora::varchar,
        nu_contrato::varchar,
        vl_original_conferido::numeric(18, 2),
        vl_atual_conferido::numeric(18, 2),
        ds_situacao_conferida::text,
        texto::text as motivo,
        fonte::text,
        dt_conferencia::date
    from {{ aceitas }}
    where tipo = 'valor_excluido'
    {% endif %}

)

select distinct on (cod_unidade_gestora, nu_contrato)
    cod_unidade_gestora,
    nu_contrato,
    vl_original_conferido,
    vl_atual_conferido,
    ds_situacao_conferida,
    motivo,
    fonte,
    dt_conferencia
from todas
order by cod_unidade_gestora asc, nu_contrato asc, dt_conferencia desc
