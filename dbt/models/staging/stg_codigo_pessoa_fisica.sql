{{ config(materialized='table') }}

-- ─────────────────────────────────────────────────────────────────────────────
-- stg_codigo_pessoa_fisica.sql
-- Troca o documento de cada pessoa física por um código sequencial, para que
-- nenhum dígito dele chegue às marts. A ordem vem de um hash com sal sorteado
-- a cada execução: o código não revela o documento nem a ordem dos documentos,
-- e muda a cada carga. É tabela, e não view, para o sal ser sorteado uma vez só.
-- Fica no schema staging, que a API não lê.
-- ─────────────────────────────────────────────────────────────────────────────

with sal as materialized (

    select gen_random_uuid()::text as valor

),

pessoas as (

    select distinct idcontratado as id_origem
    from {{ source('raw', 'contratos') }}
    where {{ eh_pessoa_fisica('idcontratado') }}

)

select
    pessoas.id_origem,
    'PF-' || lpad(
        (row_number() over (order by md5(pessoas.id_origem || sal.valor)))::text, 6, '0'
    ) as cod_pessoa_fisica

from pessoas
cross join sal
