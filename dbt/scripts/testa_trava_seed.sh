#!/usr/bin/env bash
# Prova que, sem PERMITE_SEED_CONTRATOS=1, `dbt seed` e `dbt build` falham e
# raw.contratos não é tocada. Rodar em base de teste, já com o seed carregado.
set -euo pipefail
cd "$(dirname "$0")/.."

export PGHOST="$POSTGRES_HOST" PGPORT="${POSTGRES_PORT:-5432}" PGDATABASE="$POSTGRES_DB"
export PGUSER="$POSTGRES_USER" PGPASSWORD="$POSTGRES_PASSWORD"

# Arquivo físico, linhas e transação de cada linha: qualquer recarga muda algum.
estado() {
    psql -XAt -v ON_ERROR_STOP=1 -c "select pg_relation_filenode('raw.contratos'), count(*),
        md5(string_agg(xmin::text || ctid::text, ',' order by ctid)) from raw.contratos"
}

[[ -f seeds/contratos.csv ]] || { echo "FALHA: gere o seed antes (ingest gen-seed)"; exit 1; }
antes=$(estado)

for comando in "seed" "seed --full-refresh" "build"; do
    # shellcheck disable=SC2086
    if saida=$(env -u PERMITE_SEED_CONTRATOS dbt $comando 2>&1); then
        echo "FALHA: 'dbt $comando' rodou sem PERMITE_SEED_CONTRATOS"; exit 1
    fi
    grep -q "bloqueado: recarregaria raw.contratos" <<<"$saida" \
        || { echo "FALHA: 'dbt $comando' parou por outro motivo:"; tail -20 <<<"$saida"; exit 1; }
    [[ "$(estado)" == "$antes" ]] || { echo "FALHA: 'dbt $comando' alterou raw.contratos"; exit 1; }
    echo "OK: 'dbt $comando' bloqueado, raw.contratos intacta"
done
