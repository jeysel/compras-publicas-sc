#!/usr/bin/env bash
# Prova que os modelos e os testes aceitam um contrato em que a fonte trocou o
# valor original depois da carga (spec 057, R29): conta o valor mantido e nenhum
# teste reprova. Rodar em base de teste, depois do `dbt build`.
set -euo pipefail
cd "$(dirname "$0")/.."

export PGHOST="$POSTGRES_HOST" PGPORT="${POSTGRES_PORT:-5432}" PGDATABASE="$POSTGRES_DB"
export PGUSER="$POSTGRES_USER" PGPASSWORD="$POSTGRES_PASSWORD"
sql() { psql -XAtq -v ON_ERROR_STOP=1 -c "$1"; }

if [[ -n "$(sql "select to_regclass('control.valor_original_historico')")" ]]; then
    echo "FALHA: control.valor_original_historico já existe; use uma base de teste recém-montada"; exit 1
fi
# O cascade leva só a visão que lê a tabela; o `dbt run` a recria vazia.
limpa() {
    PGOPTIONS="-c client_min_messages=warning" sql "drop table if exists control.valor_original_historico cascade"
    dbt --quiet run --select stg_valor_original_mantido+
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
     order by s.cod_unidade_gestora, s.nu_contrato limit 1"

dbt build --exclude-resource-type seed --exclude-resource-type unit_test --select stg_valor_original_mantido+

n=$(sql "select count(*) from intermediate.int_contratos_valor as v
         inner join control.valor_original_historico as h
             on v.cod_unidade_gestora = h.cod_unidade_gestora and v.nu_contrato = h.nu_contrato
         where v.sinal = 'original_mantido' and v.vl_conta = h.vl_original_mantido")
[[ "$n" == 1 ]] || { echo "FALHA: esperava 1 contrato com o valor mantido, veio $n"; exit 1; }
echo "OK: original trocado pela fonte aceito, conta o valor mantido"
