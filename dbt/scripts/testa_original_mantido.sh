#!/usr/bin/env bash
# Prova que os modelos e os testes aceitam um contrato em que a fonte trocou o
# valor original depois da carga (spec 057, R29): conta o valor mantido e nenhum
# teste reprova. Prova também que uma conferência aceita sem valor atual nem
# situação anotados vale e não pede nova conferência. Rodar em base de teste, depois do `dbt build`.
set -euo pipefail
cd "$(dirname "$0")/.."

export PGHOST="$POSTGRES_HOST" PGPORT="${POSTGRES_PORT:-5432}" PGDATABASE="$POSTGRES_DB"
export PGUSER="$POSTGRES_USER" PGPASSWORD="$POSTGRES_PASSWORD"
MODELOS="stg_valor_original_mantido+ int_conferencia_registro+"
sql() { psql -XAtq -v ON_ERROR_STOP=1 -c "$1"; }

if [[ -n "$(sql "select coalesce(to_regclass('control.valor_original_historico'), to_regclass('control.conferencia_aceita'))")" ]]; then
    echo "FALHA: as tabelas de conferência já existem; use uma base de teste recém-montada"; exit 1
fi
# O cascade leva só as visões que leem as tabelas; o `dbt run` as recria vazias.
limpa() {
    PGOPTIONS="-c client_min_messages=warning" sql "drop table if exists control.valor_original_historico, control.conferencia_aceita cascade"
    # shellcheck disable=SC2086  # duas seleções
    dbt --quiet run --select $MODELOS
}
trap limpa EXIT

# Um contrato que conta pelo original e não está em nenhuma lista conferida.
sql "create schema if not exists control;
     create table control.valor_original_historico (
         id bigserial primary key, cod_unidade_gestora varchar not null, cod_gestao varchar not null,
         nu_contrato varchar not null, vl_original_mantido numeric(18, 2), vl_original_novo numeric(18, 2),
         status text not null, dt_evento date not null default current_date);
     insert into control.valor_original_historico
         (cod_unidade_gestora, cod_gestao, nu_contrato, vl_original_mantido, vl_original_novo, status)
     select s.cod_unidade_gestora, coalesce(s.cod_gestao, ''), s.nu_contrato, s.vl_original - 1, s.vl_original, 'pendente'
     from staging.stg_contratos as s
     where s.vl_original > 1000 and s.ds_situacao <> 'Encerrado'
         and not exists (select 1 from intermediate.int_contratos_valor as v
             where v.cod_unidade_gestora = s.cod_unidade_gestora and v.nu_contrato = s.nu_contrato)
         and not exists (select 1 from intermediate.int_conferencia_registro as c
             where c.cod_unidade_gestora = s.cod_unidade_gestora and c.nu_contrato = s.nu_contrato)
     order by s.cod_unidade_gestora, s.nu_contrato limit 1;
     create table control.conferencia_aceita (
         tipo text, cod_unidade_gestora varchar, cod_gestao varchar, nu_contrato varchar, chave text,
         vl_original_conferido numeric(18, 2), vl_atual_conferido numeric(18, 2), ds_situacao_conferida text,
         dt_assinatura_conferida date, vl_conta numeric(18, 2), nu_contrato_relacionado varchar,
         dt_inicio_periodo date, dt_fim_periodo date, texto text, fonte text, url_fonte text,
         dt_conferencia date default current_date);
     insert into control.conferencia_aceita (tipo, cod_unidade_gestora, cod_gestao, nu_contrato,
         vl_original_conferido, dt_assinatura_conferida, vl_conta, texto, fonte)
     select 'assinatura', s.cod_unidade_gestora, s.cod_gestao, s.nu_contrato, s.vl_original, s.dt_assinatura,
         s.vl_original - 2, 'teste', 'teste'
     from staging.stg_contratos as s
     where s.vl_original > 1000 and s.cod_gestao is not null
         and not exists (select 1 from control.valor_original_historico as h
             where h.cod_unidade_gestora = s.cod_unidade_gestora and h.nu_contrato = s.nu_contrato)
         and not exists (select 1 from intermediate.int_contratos_valor as v
             where v.cod_unidade_gestora = s.cod_unidade_gestora and v.nu_contrato = s.nu_contrato)
         and not exists (select 1 from intermediate.int_conferencia_registro as c
             where c.cod_unidade_gestora = s.cod_unidade_gestora and c.nu_contrato = s.nu_contrato)
     order by s.cod_unidade_gestora, s.nu_contrato limit 1"

# shellcheck disable=SC2086  # duas seleções
dbt build --exclude-resource-type seed --exclude-resource-type unit_test --select $MODELOS

n=$(sql "select count(*) from intermediate.int_contratos_valor as v
         inner join control.valor_original_historico as h
             on v.cod_unidade_gestora = h.cod_unidade_gestora and v.nu_contrato = h.nu_contrato
         where v.sinal = 'original_mantido' and v.vl_conta = h.vl_original_mantido")
[[ "$n" == 1 ]] || { echo "FALHA: esperava 1 contrato com o valor mantido, veio $n"; exit 1; }
echo "OK: original trocado pela fonte aceito, conta o valor mantido"

n=$(sql "select count(*) from marts.mart_contrato as m
         inner join control.conferencia_aceita as a
             on m.cod_unidade_gestora = a.cod_unidade_gestora and m.nu_contrato = a.nu_contrato
         where m.vl_conta = a.vl_conta and not m.fl_reconferir")
[[ "$n" == 1 ]] || { echo "FALHA: a conferência aceita sem situação não valeu ou pediu nova conferência"; exit 1; }
echo "OK: conferência aceita sem situação anotada vale e não pede nova conferência"
