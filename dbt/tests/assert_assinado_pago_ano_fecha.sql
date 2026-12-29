-- Assinado e pago por ano (spec 059) somam o total da página da empresa e do órgão, em
-- contratos, valor e pago, e a série não pula nenhum ano. Falha com a página que diverge.

with publicado as (

    {% for pagina, chave in [('fornecedor', 'cod_fornecedor'), ('orgao', 'cod_unidade_gestora')] %}
    select
        '{{ pagina }}' as pagina,
        {{ chave }} as chave,
        sum(qt_contratos) as qt_contratos,
        sum(vl_bens_e_servicos + vl_obras) as vl_assinado,
        coalesce(sum(vl_pago), 0) as vl_pago,
        max(ano) - min(ano) + 1 = count(*) as fl_sem_buraco
    from {{ ref('mart_' ~ pagina ~ '_assinado_pago_ano') }}
    group by {{ chave }}
    {{ 'union all' if not loop.last }}
    {% endfor %}

),

esperado as (

    {% for pagina, chave in [('fornecedor', 'cod_fornecedor'), ('orgao', 'cod_unidade_gestora')] %}
    select
        '{{ pagina }}' as pagina,
        paginas.{{ chave }} as chave,
        paginas.qt_contratos,
        paginas.vl_original as vl_assinado,
        coalesce(
            (
                select sum(pagos.vl_pago)
                from {{ ref('mart_' ~ pagina ~ '_pagamento_ano') }} as pagos
                where pagos.{{ chave }} = paginas.{{ chave }}
            ), 0
        ) as vl_pago
    from {{ ref('mart_' ~ pagina) }} as paginas
    where paginas.qt_contratos > 0
    {{ 'union all' if not loop.last }}
    {% endfor %}

)

select
    coalesce(esperado.pagina, publicado.pagina) as pagina,
    coalesce(esperado.chave, publicado.chave) as chave,
    esperado.vl_assinado as vl_esperado,
    publicado.vl_assinado as vl_publicado,
    esperado.vl_pago as vl_pago_esperado,
    publicado.vl_pago as vl_pago_publicado
from esperado
full join publicado
    on esperado.pagina = publicado.pagina
    and esperado.chave = publicado.chave
where
    (esperado.qt_contratos, esperado.vl_assinado, esperado.vl_pago)
    is distinct from (publicado.qt_contratos, publicado.vl_assinado, publicado.vl_pago)
    or not publicado.fl_sem_buraco
