#!/usr/bin/env python3
"""Upsert idempotente de CSV exportado de https://transparencia.sc.gov.br/contratos
para raw.contratos (spec 030 / spec 039).

Uso:
    python3 upsert_csv.py <caminho_csv> [--dry-run] [--yes] [--encoding iso-8859-1]

Variáveis de ambiente de conexão (mesmas do dbt/profiles.yml):
    POSTGRES_HOST, POSTGRES_PORT, POSTGRES_DB, POSTGRES_USER, POSTGRES_PASSWORD
"""

from __future__ import annotations

import argparse
import csv
import io
import os
import sys
from dataclasses import dataclass
from datetime import datetime
from decimal import Decimal, InvalidOperation
from pathlib import Path

DELIMITER = ";"

EXPECTED_COLUMNS: list[str] = [
    "cdunidadegestora",
    "nmunidadegestora",
    "cdgestao",
    "nmgestao",
    "nucontrato",
    "idcontratado",
    "contratado",
    "resumo",
    "objeto",
    "dtinicio",
    "dtfim",
    "dtfimatual",
    "dtassinatura",
    "situacao",
    "nuprocesso",
    "vloriginal",
    "vlatual",
    "nmfiscal",
    "nuedital",
    "nmbempublico",
    "nmregimeexecucao",
    "detipocontrato",
    "detipodocumentolegal",
    "nudocumentolegal",
    "demulta",
    "nuautorizacaoorgao",
    "nuprazo",
    "nminterveniente",
    "nmlocalexecucao",
    "nmmodalidade",
    "nmrepcredor",
    "nmrepinterveniente",
    "nmrepug",
    "dtautorizacao",
    "dtinclusao",
    "dtlimiteproposta",
    "vlgarantia",
    "vlpercgarantia",
    "vlpercmulta",
    "nutitulo",
    "vladitado",
    "cdugfiscalizador",
    "ugfiscalizador",
    "cdgestaofiscalizador",
    "gestaofiscalizador",
    "bempublico",
    "deesptitulo",
    "dataproposta",
    "diasoriginais",
    "diasaditados",
    "diasatuais",
]

NUMERIC_COLUMNS = {
    "vloriginal",
    "vlatual",
    "vladitado",
    "vlgarantia",
    "vlpercgarantia",
    "vlpercmulta",
}

INTEGER_COLUMNS = {
    "diasoriginais",
    "diasaditados",
    "diasatuais",
    "cdugfiscalizador",
    "cdgestaofiscalizador",
}

TIMESTAMP_COLUMNS = {
    "dtinicio",
    "dtfim",
    "dtfimatual",
    "dtassinatura",
    "dtautorizacao",
    "dtinclusao",
    "dtlimiteproposta",
    "dataproposta",
}

KEY_COLUMNS = ("cdunidadegestora", "nucontrato")


class UpsertValidationError(Exception):
    """Erro de validação de arquivo, cabeçalho ou tipo de dado."""


@dataclass
class ParseStats:
    total_lidas: int
    reparadas: int
    duplicadas_descartadas: int
    prontas: int


def parse_numeric(raw: str, col: str, line_num: int) -> Decimal | None:
    text = raw.strip()
    if not text:
        return None
    normalized = text.replace(",", ".")
    try:
        return Decimal(normalized)
    except InvalidOperation as exc:
        raise UpsertValidationError(
            f"Linha {line_num}, coluna '{col}': valor numérico inválido: {raw!r}"
        ) from exc


def parse_integer(raw: str, col: str, line_num: int) -> int | None:
    text = raw.strip()
    if not text:
        return None
    try:
        return int(text)
    except ValueError as exc:
        raise UpsertValidationError(
            f"Linha {line_num}, coluna '{col}': valor inteiro inválido: {raw!r}"
        ) from exc


def parse_timestamp(raw: str, col: str, line_num: int) -> str | None:
    text = raw.strip()
    if not text:
        return None
    for fmt in ("%Y-%m-%d %H:%M:%S", "%Y-%m-%d", "%d/%m/%Y %H:%M:%S", "%d/%m/%Y"):
        try:
            dt = datetime.strptime(text, fmt)
            return dt.strftime("%Y-%m-%d %H:%M:%S")
        except ValueError:
            continue
    raise UpsertValidationError(
        f"Linha {line_num}, coluna '{col}': data/timestamp inválido: {raw!r}"
    )


def convert_row(raw_row: list[str], line_num: int) -> tuple:
    converted: list[object] = []
    for col, val in zip(EXPECTED_COLUMNS, raw_row):
        if col in NUMERIC_COLUMNS:
            converted.append(parse_numeric(val, col, line_num))
        elif col in INTEGER_COLUMNS:
            converted.append(parse_integer(val, col, line_num))
        elif col in TIMESTAMP_COLUMNS:
            converted.append(parse_timestamp(val, col, line_num))
        else:
            text = val.strip()
            converted.append(text if text != "" else None)
    return tuple(converted)


def load_and_prepare_csv(
    csv_path: str | Path,
    encoding: str = "iso-8859-1",
) -> tuple[list[tuple], ParseStats]:
    path = Path(csv_path)
    if not path.is_file():
        raise UpsertValidationError(f"Arquivo não encontrado: {path}")
    if path.stat().st_size == 0:
        raise UpsertValidationError(f"Arquivo vazio: {path}")

    with path.open("r", encoding=encoding, errors="replace", newline="") as f:
        linhas_fisicas = f.readlines()

    if not linhas_fisicas:
        raise UpsertValidationError(f"Arquivo vazio: {path}")

    with path.open("r", encoding=encoding, errors="replace", newline="") as f:
        reader = csv.reader(f, delimiter=DELIMITER)
        try:
            header = next(reader)
        except StopIteration as exc:
            raise UpsertValidationError(f"Arquivo sem cabeçalho: {path}") from exc

        header_lower = [c.strip().lower() for c in header]
        if header_lower != EXPECTED_COLUMNS:
            faltando = [c for c in EXPECTED_COLUMNS if c not in header_lower]
            extras = [c for c in header_lower if c not in EXPECTED_COLUMNS]
            raise UpsertValidationError(
                f"Cabeçalho incompatível ({len(header_lower)} colunas; esperado {len(EXPECTED_COLUMNS)}). "
                f"Faltando={faltando[:10]} Extras={extras[:10]}"
            )

        idx_ug = EXPECTED_COLUMNS.index("cdunidadegestora")
        idx_ct = EXPECTED_COLUMNS.index("nucontrato")

        dedup: dict[tuple[str, str], tuple] = {}
        total = reparadas = duplicadas = 0
        prev = reader.line_num

        for row in reader:
            atual = reader.line_num
            line_num = prev + 1
            total += 1

            if len(row) != len(EXPECTED_COLUMNS):
                texto_bruto = "".join(linhas_fisicas[prev:atual])
                reparado = texto_bruto.replace('\\"', '""')
                tentativa = list(csv.reader(io.StringIO(reparado), delimiter=DELIMITER))
                if len(tentativa) == 1 and len(tentativa[0]) == len(EXPECTED_COLUMNS):
                    row = tentativa[0]
                    reparadas += 1
                else:
                    raise UpsertValidationError(
                        f"Linha {line_num}: contagem de campos inválida "
                        f"(esperado {len(EXPECTED_COLUMNS)}, obtido {len(row)})"
                    )

            converted = convert_row(row, line_num)
            key = (str(converted[idx_ug] or ""), str(converted[idx_ct] or ""))
            if not key[0] or not key[1]:
                raise UpsertValidationError(
                    f"Linha {line_num}: chave composta (cdunidadegestora, nucontrato) vazia: {key}"
                )
            if key in dedup:
                duplicadas += 1
            # Última ocorrência prevalece (REQ-9 da spec 030)
            dedup[key] = converted
            prev = atual

    if total == 0:
        raise UpsertValidationError(f"CSV sem linhas de dados: {path}")

    stats = ParseStats(
        total_lidas=total,
        reparadas=reparadas,
        duplicadas_descartadas=duplicadas,
        prontas=len(dedup),
    )
    return list(dedup.values()), stats


def _connect():
    conn_kwargs = {
        "host": os.environ.get("POSTGRES_HOST", "localhost"),
        "port": int(os.environ.get("POSTGRES_PORT", "5432")),
        "dbname": os.environ.get("POSTGRES_DB", "compras_publicas"),
        "user": os.environ.get("POSTGRES_USER", "cp_user"),
        "password": os.environ.get("POSTGRES_PASSWORD", "cp_pass"),
    }
    try:
        import psycopg2  # type: ignore

        return psycopg2.connect(**conn_kwargs), "psycopg2"
    except ImportError:
        import psycopg  # type: ignore

        return psycopg.connect(**conn_kwargs), "psycopg3"


def execute_upsert(rows: list[tuple], dry_run: bool, auto_confirm: bool) -> int:
    conn, driver = _connect()
    conn.autocommit = False
    try:
        with conn.cursor() as cur:
            # Garante índice único necessário para ON CONFLICT (idempotente)
            cur.execute(
                "CREATE UNIQUE INDEX IF NOT EXISTS ux_raw_contratos_ug_contrato "
                "ON raw.contratos (cdunidadegestora, nucontrato)"
            )

            # Tabela temporária com exatamente o mesmo layout físico de raw.contratos
            cur.execute(
                "CREATE TEMP TABLE tmp_contratos_upsert "
                "(LIKE raw.contratos INCLUDING DEFAULTS) ON COMMIT DROP"
            )

            cols_sql = ", ".join(EXPECTED_COLUMNS)
            placeholders = ", ".join(["%s"] * len(EXPECTED_COLUMNS))
            insert_tmp_sql = f"INSERT INTO tmp_contratos_upsert ({cols_sql}) VALUES ({placeholders})"

            if driver == "psycopg2":
                from psycopg2.extras import execute_batch  # type: ignore

                execute_batch(cur, insert_tmp_sql, rows, page_size=1000)
            else:
                cur.executemany(insert_tmp_sql, rows)

            # Preview exato de impacto antes de tocar em raw.contratos
            cur.execute("SELECT count(*) FROM raw.contratos")
            total_atual = cur.fetchone()[0]

            cur.execute(
                """
                SELECT
                    count(*) FILTER (WHERE r.nucontrato IS NULL) AS novas,
                    count(*) FILTER (WHERE r.nucontrato IS NOT NULL) AS atualizadas
                FROM tmp_contratos_upsert t
                LEFT JOIN raw.contratos r
                  ON r.cdunidadegestora = t.cdunidadegestora
                 AND r.nucontrato = t.nucontrato
                """
            )
            novas, atualizadas = cur.fetchone()
            preservadas = total_atual - atualizadas

            print(
                f"Impacto estimado em raw.contratos (atual={total_atual}): "
                f"+{novas} novas | ~{atualizadas} atualizadas | {preservadas} preservadas fora do CSV"
            )

            if dry_run:
                conn.rollback()
                print("Dry-run concluído: nenhuma alteração aplicada.")
                return 0

            if not auto_confirm:
                resp = input("Confirmar upsert em raw.contratos? [s/N] ").strip().lower()
                if resp not in ("s", "sim", "y", "yes"):
                    conn.rollback()
                    print("Operação cancelada pelo usuário.")
                    return 0

            non_key_cols = [c for c in EXPECTED_COLUMNS if c not in KEY_COLUMNS]
            update_set = ", ".join(f"{c} = EXCLUDED.{c}" for c in non_key_cols)

            cur.execute(
                f"""
                WITH upserted AS (
                    INSERT INTO raw.contratos ({cols_sql})
                    SELECT {cols_sql} FROM tmp_contratos_upsert
                    ON CONFLICT (cdunidadegestora, nucontrato) DO UPDATE
                    SET {update_set}
                    RETURNING (xmax = 0) AS inserted
                )
                SELECT
                    count(*) FILTER (WHERE inserted) AS real_inseridas,
                    count(*) FILTER (WHERE NOT inserted) AS real_atualizadas
                FROM upserted
                """
            )
            real_ins, real_upd = cur.fetchone()

            cur.execute(
                """
                CREATE SCHEMA IF NOT EXISTS control;
                CREATE TABLE IF NOT EXISTS control.pipeline_metadata (
                    chave varchar primary key,
                    valor varchar,
                    atualizado_em timestamp
                );
                """
            )
            if real_ins > 0 or real_upd > 0:
                cur.execute(
                    """
                    INSERT INTO control.pipeline_metadata (chave, valor, atualizado_em)
                    VALUES ('contratos_manual_upsert', %s, now())
                    ON CONFLICT (chave) DO UPDATE
                        SET valor = EXCLUDED.valor,
                            atualizado_em = EXCLUDED.atualizado_em;
                    """,
                    (f"inserted={real_ins},updated={real_upd}",),
                )

            cur.execute("SELECT count(*) FROM raw.contratos")
            total_final = cur.fetchone()[0]

        conn.commit()
        print(
            f"Upsert concluído com sucesso: +{real_ins} inseridas | "
            f"~{real_upd} atualizadas | total em raw.contratos={total_final}"
        )
        return 0
    except Exception:
        conn.rollback()
        raise
    finally:
        conn.close()


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(
        description="Upsert idempotente de CSV do Portal da Transparência SC em raw.contratos."
    )
    parser.add_argument("csv_file", help="Caminho do arquivo CSV exportado do portal.")
    parser.add_argument(
        "--encoding",
        default="iso-8859-1",
        help="Encoding do CSV (padrão: iso-8859-1, formato oficial do portal).",
    )
    parser.add_argument(
        "--dry-run",
        action="store_true",
        help="Valida tudo e mostra preview de impacto sem gravar no banco.",
    )
    parser.add_argument(
        "--yes",
        action="store_true",
        help="Aplica o upsert sem prompt interativo de confirmação.",
    )
    args = parser.parse_args(argv)

    try:
        rows, stats = load_and_prepare_csv(args.csv_file, encoding=args.encoding)
        print(
            f"CSV validado: {stats.total_lidas} linhas lidas | {stats.reparadas} reparadas | "
            f"{stats.duplicadas_descartadas} duplicadas descartadas | {stats.prontas} prontas para upsert"
        )
        return execute_upsert(rows, dry_run=args.dry_run, auto_confirm=args.yes)
    except UpsertValidationError as exc:
        print(f"ERRO DE VALIDAÇÃO: {exc}", file=sys.stderr)
        return 1


if __name__ == "__main__":
    sys.exit(main())
