-- ─────────────────────────────────────────────────────────────────────────────
-- mart_conferencia.sql
-- O que foi conferido fora da base, com fonte e data (spec 051): os destaques da
-- página inicial e os contratos retirados das somas por valor errado na fonte.
-- A chave é "unidade gestora|número" para contrato e a raiz do CNPJ para
-- fornecedor. Um destaque só exibe a conferência quando a chave é a mesma: se o
-- contrato em destaque mudar, a conferência antiga não aparece no lugar.
-- A exceção de valor some daqui quando a fonte muda o registro (fl_reconferir).
-- ─────────────────────────────────────────────────────────────────────────────

select
    tipo::text as tipo,
    chave::text as chave,
    texto::text as texto,
    fonte::text as fonte,
    url_fonte::text as url_fonte,
    dt_conferencia::date as dt_conferencia
from (
    values
    (
        'maior_contrato', '480091|CT-00267/2026/SES-FESAUDE',
        null,
        'NSC Total',
        'https://www.nsctotal.com.br/colunista/anderson-silva/'
        || 'definida-empresa-que-fara-obra-do-novo-hospital-publico-em-santa-catarina',
        '2026-12-27'
    ),
    (
        'maior_fornecedor', '03928516',
        'A fonte confirma a existência e o objeto do contrato 056/2026; o valor vem só do SICOP.',
        'Diário Oficial de SC de 16/10/2026',
        null,
        '2026-12-27'
    ),
    (
        'maior_aumento', '540096|2020CT004883',
        'Foi de R$ 50,4 mi, por um ano, para R$ 406,2 mi em seis anos, com prorrogações e reajustes.',
        'Portal da Transparência de SC, contratos 2020CT004883 e 2021CT001332',
        null,
        '2026-12-27'
    )
) as conferidos (tipo, chave, texto, fonte, url_fonte, dt_conferencia)

union all

select
    'valor_excluido' as tipo,
    excecao.cod_unidade_gestora || '|' || excecao.nu_contrato as chave,
    excecao.motivo as texto,
    excecao.fonte,
    null as url_fonte,
    excecao.dt_conferencia
from {{ ref('stg_excecao_valor') }} as excecao
left join {{ ref('mart_contrato') }} as contratos
    on excecao.cod_unidade_gestora = contratos.cod_unidade_gestora
    and excecao.nu_contrato = contratos.nu_contrato
where not coalesce(contratos.fl_reconferir, false)
