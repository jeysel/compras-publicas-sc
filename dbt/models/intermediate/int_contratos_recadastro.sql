{{ config(materialized='table') }}

-- ─────────────────────────────────────────────────────────────────────────────
-- int_contratos_recadastro.sql
-- O SIGEF às vezes abre um número novo a cada exercício para o mesmo contrato
-- (spec 051). Formam um grupo os registros do mesmo órgão e fornecedor, com o
-- mesmo documento legal (número e ano), um por exercício, assinados até 15 dias
-- depois do primeiro. Conta só o do exercício mais antigo (principal), pulando os
-- que não viraram contrato (em edição, encerrado sem execução ou teste, spec 053)
-- quando há outro válido no grupo.
-- Quando o número do documento está mal escrito ou há dois registros no mesmo
-- exercício, só liga quem tem o mesmo objeto (ou o mesmo valor e o mesmo processo)
-- e foi cadastrado um depois do outro: o anterior foi encerrado antes de o novo
-- valer. Lote e divisão por unidade são cadastrados juntos ou correm juntos, e
-- continuam na soma. Na dúvida, não liga (spec 055).
-- É uma aproximação: sem número de documento, o recadastro fica.
--
-- O aumento do grupo compara o valor original do principal com o valor atual do
-- registro incluído por último (o zerado no encerramento só vale se não houver
-- outro), e só quando os dois tratam do mesmo período:
-- início de vigência a até 15 dias um do outro e o último já fora de edição.
-- ─────────────────────────────────────────────────────────────────────────────

with recursive contratos as (

    select
        stg.cod_unidade_gestora,
        stg.nu_contrato,
        stg.id_contratado,
        stg.dt_assinatura,
        stg.dt_inclusao,
        stg.dt_inicio,
        stg.dt_fim,
        stg.vl_original,
        stg.vl_atual,
        stg.ds_situacao,
        left(stg.nu_contrato, 4)::integer as exercicio,
        stg.fl_sem_execucao,
        stg.fl_em_edicao or stg.fl_sem_execucao or stg.fl_teste as fl_sem_contrato,
        {{ numero_do_documento('stg.nu_documento_legal') }} as numero_documento,
        substring(stg.nu_documento_legal from '\d\D+(\d+)\D*$') as ano_documento,
        stg.cod_unidade_gestora || '|' || stg.nu_contrato as id_registro,
        stg.ds_situacao in ('Encerrado', 'Rescindido', 'Vencido') as fl_encerrado,
        -- O texto omitido é igual em todos: não prova que o objeto é o mesmo
        case
            when not coalesce(stg.fl_texto_omitido, false)
                then md5(nullif(lower(regexp_replace(stg.ds_objeto, '\W', '', 'g')), ''))
        end as objeto,
        substring(stg.nu_processo from '0*([1-9]\d*)/\d{4}\D*$') as numero_processo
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

-- Exercício repetido: só o número do documento não basta (ver pares)
grupos as (

    select
        grupo,
        min(dt_assinatura) as dt_primeira_assinatura
    from com_documento
    group by grupo
    having count(*) > 1 and count(*) = count(distinct exercicio)

),

por_documento as (

    select
        com_documento.id_registro,
        com_documento.grupo
    from com_documento
    inner join grupos on com_documento.grupo = grupos.grupo
    where com_documento.dt_assinatura - grupos.dt_primeira_assinatura <= 15

),

-- Número e ano lidos também de "00003712023" (ano colado), "00000000147" e
-- "148/202," (sem ano que se possa ler: aceita qualquer um)
documento_tolerante as (

    select
        contratos.*,
        case
            when
                contratos.ano_documento is null
                and length(contratos.numero_documento) > 4
                and right(contratos.numero_documento, 4) = extract(year from contratos.dt_assinatura)::text
                then left(contratos.numero_documento, -4)
            else contratos.numero_documento
        end as numero_lido,
        case
            when length(contratos.ano_documento) in (2, 4) then right(contratos.ano_documento, 2)
            when
                contratos.ano_documento is null
                and length(contratos.numero_documento) > 4
                and right(contratos.numero_documento, 4) = extract(year from contratos.dt_assinatura)::text
                then right(contratos.numero_documento, 2)
        end as ano_lido
    from contratos
    where contratos.numero_documento <> '0' and not contratos.fl_sem_contrato

),

-- Pares que parecem o mesmo contrato; fl_em_sequencia diz se um veio depois do outro
pares as (

    select
        anterior.id_registro as id_anterior,
        seguinte.id_registro as id_seguinte,
        case
            when anterior.exercicio <> seguinte.exercicio
                then anterior.fl_encerrado or coalesce(seguinte.dt_inicio >= anterior.dt_fim, false)
            -- No mesmo exercício, o anterior tem de ter parado no meio
            else
                anterior.fl_encerrado
                and anterior.vl_atual <= 0.75 * anterior.vl_original
                and seguinte.dt_inclusao - anterior.dt_inclusao >= 30
                and seguinte.vl_original between 0.5 * anterior.vl_original and 2 * anterior.vl_original
        end as fl_em_sequencia
    from documento_tolerante as anterior
    inner join documento_tolerante as seguinte
        on anterior.cod_unidade_gestora = seguinte.cod_unidade_gestora
        and anterior.id_contratado = seguinte.id_contratado
        and anterior.numero_lido = seguinte.numero_lido
        and (anterior.dt_inclusao, anterior.nu_contrato) < (seguinte.dt_inclusao, seguinte.nu_contrato)
    where
        abs(anterior.dt_assinatura - seguinte.dt_assinatura) <= 15
        and coalesce(anterior.ano_lido = seguinte.ano_lido, true)
        and (
            anterior.objeto = seguinte.objeto
            or (
                anterior.vl_original = seguinte.vl_original
                and anterior.vl_original > 0
                and anterior.numero_processo = seguinte.numero_processo
            )
        )

),

ligacoes as (

    select
        id_anterior as id_registro,
        id_seguinte as id_ligado
    from pares
    union
    select
        id_seguinte as id_registro,
        id_anterior as id_ligado
    from pares

),

alcance as (

    select
        id_registro,
        id_registro as id_alcancado
    from ligacoes
    union
    select
        alcance.id_registro,
        ligacoes.id_ligado as id_alcancado
    from alcance
    inner join ligacoes on alcance.id_alcancado = ligacoes.id_registro

),

cadeias as (

    select
        id_registro,
        min(id_alcancado) as cadeia
    from alcance
    group by id_registro

),

-- Um par fora de sequência basta para não ligar ninguém da cadeia
em_sequencia as (

    select cadeias.cadeia
    from cadeias
    inner join pares on cadeias.id_registro = pares.id_anterior
    group by cadeias.cadeia
    having bool_and(pares.fl_em_sequencia)

),

-- A cadeia que encontra um grupo já formado pelo documento entra nele
membros as (

    select
        coalesce(por_documento.id_registro, cadeias.id_registro) as id_registro,
        coalesce(
            por_documento.grupo,
            min(por_documento.grupo) over (partition by cadeias.cadeia),
            cadeias.cadeia
        ) as grupo
    from por_documento
    full join (
        select cadeias.*
        from cadeias
        inner join em_sequencia on cadeias.cadeia = em_sequencia.cadeia
    ) as cadeias
        on por_documento.id_registro = cadeias.id_registro

),

registros as (

    select
        contratos.*,
        membros.grupo,
        count(*) over (partition by membros.grupo) as qt_registros,
        row_number() over (
            partition by membros.grupo
            order by
                contratos.fl_sem_contrato asc, contratos.exercicio asc,
                contratos.dt_inclusao asc nulls last, contratos.nu_contrato asc
        ) as ordem,
        row_number() over (
            partition by membros.grupo
            order by
                contratos.fl_sem_execucao asc, contratos.dt_inclusao desc nulls last,
                contratos.exercicio desc, contratos.nu_contrato desc
        ) as ordem_inclusao
    from contratos
    inner join membros on contratos.id_registro = membros.id_registro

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
