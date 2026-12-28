{{ config(materialized='table') }}

-- ─────────────────────────────────────────────────────────────────────────────
-- int_contratos_recadastro.sql
-- O SIGEF às vezes abre um número novo a cada exercício para o mesmo contrato
-- (spec 051). Formam um grupo os registros do mesmo órgão e fornecedor, com o
-- mesmo documento legal (número e ano), um por exercício, assinados até 15 dias
-- depois do primeiro. Conta só o do exercício mais antigo (principal), pulando os
-- que não viraram contrato (em edição, encerrado sem execução ou teste, spec 053)
-- quando há outro válido no grupo.
-- É uma aproximação: sem número de documento comparável, o recadastro fica.
--
-- O aumento do grupo compara o valor original do principal com o valor atual do
-- registro incluído por último (o zerado no encerramento só vale se não houver
-- outro), e só quando os dois tratam do mesmo período:
-- início de vigência a até 15 dias um do outro e o último já fora de edição.
-- ─────────────────────────────────────────────────────────────────────────────

with contratos as (

    select
        stg.cod_unidade_gestora,
        stg.nu_contrato,
        stg.id_contratado,
        stg.dt_assinatura,
        stg.dt_inclusao,
        stg.dt_inicio,
        stg.vl_atual,
        stg.ds_situacao,
        left(stg.nu_contrato, 4)::integer as exercicio,
        stg.fl_sem_execucao,
        stg.fl_em_edicao or stg.fl_sem_execucao or stg.fl_teste as fl_sem_contrato,
        {{ numero_do_documento('stg.nu_documento_legal') }} as numero_documento,
        substring(stg.nu_documento_legal from '\d\D+(\d+)\D*$') as ano_documento
    from {{ ref('stg_contratos') }} as stg
    left join {{ ref('int_contratos_repetidos') }} as repetidos
        on stg.cod_unidade_gestora = repetidos.cod_unidade_gestora
        and stg.nu_contrato = repetidos.nu_contrato
    where
        stg.sistema_origem = 'SIGEF'
        and stg.tipo_instrumento <> 'ata'
        and not stg.fl_inativo
        and not coalesce(stg.fl_valor_suspeito, false)
        and repetidos.nu_contrato is null

),

com_documento as (

    select
        contratos.*,
        concat_ws(
            '|', contratos.cod_unidade_gestora, contratos.id_contratado,
            contratos.numero_documento, right(contratos.ano_documento, 2)
        ) as grupo
    from contratos
    where
        contratos.numero_documento <> '0'
        and length(contratos.ano_documento) in (2, 4)

),

-- Exercício repetido no grupo: não é recadastro, e o grupo inteiro fica fora
grupos as (

    select
        grupo,
        min(dt_assinatura) as dt_primeira_assinatura
    from com_documento
    group by grupo
    having count(*) > 1 and count(*) = count(distinct exercicio)

),

registros as (

    select
        com_documento.*,
        count(*) over (partition by com_documento.grupo) as qt_registros,
        row_number() over (
            partition by com_documento.grupo
            order by com_documento.fl_sem_contrato asc, com_documento.exercicio asc
        ) as ordem,
        row_number() over (
            partition by com_documento.grupo
            order by
                com_documento.fl_sem_execucao asc, com_documento.dt_inclusao desc nulls last,
                com_documento.exercicio desc
        ) as ordem_inclusao
    from com_documento
    inner join grupos on com_documento.grupo = grupos.grupo
    where com_documento.dt_assinatura - grupos.dt_primeira_assinatura <= 15

)

select
    registros.cod_unidade_gestora,
    registros.nu_contrato,
    principal.nu_contrato as nu_contrato_principal,
    recente.nu_contrato as nu_contrato_recente,
    registros.qt_registros,
    registros.ordem > 1 as fl_recadastrado,
    case
        when
            abs(principal.dt_inicio - recente.dt_inicio) <= 15
            and recente.ds_situacao <> 'Em edição'
            then recente.vl_atual
    end as vl_atual_recente
from registros
inner join registros as principal
    on registros.grupo = principal.grupo
    and principal.ordem = 1
inner join registros as recente
    on registros.grupo = recente.grupo
    and recente.ordem_inclusao = 1
where registros.qt_registros > 1
