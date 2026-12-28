-- Refaz a conta da ficha com a lista de alterações guardada (spec 058):
-- atualizado − soma das alterações = valor na assinatura. Não vale para o valor que veio
-- do contrato assinado. Falha com o contrato que não fecha no centavo.

with alteracoes as (

    select
        fichas.cod_unidade_gestora,
        fichas.nu_contrato,
        sum(split_part(linha.texto, ';', 4)::numeric) as vl_alteracoes
    from {{ ref('stg_ficha_assinatura') }} as fichas
    cross join lateral string_to_table(fichas.alteracoes, '|') as linha (texto)
    where fichas.tipo = 'assinatura'
    group by fichas.cod_unidade_gestora, fichas.nu_contrato

)

select
    fichas.cod_unidade_gestora,
    fichas.nu_contrato,
    fichas.vl_atual_conferido,
    alteracoes.vl_alteracoes,
    fichas.vl_assinatura
from {{ ref('stg_ficha_assinatura') }} as fichas
left join alteracoes
    on fichas.cod_unidade_gestora = alteracoes.cod_unidade_gestora
    and fichas.nu_contrato = alteracoes.nu_contrato
where
    fichas.tipo = 'assinatura'
    and coalesce(fichas.conta, '') <> 'documento'
    and fichas.vl_atual_conferido - coalesce(alteracoes.vl_alteracoes, 0) is distinct from fichas.vl_assinatura
