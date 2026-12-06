"""Testes unitários para dbt/scripts/upsert_csv.py (spec 039)."""

from __future__ import annotations

import sys
from decimal import Decimal
from pathlib import Path

import pytest

SCRIPTS_DIR = Path(__file__).resolve().parents[1]
if str(SCRIPTS_DIR) not in sys.path:
    sys.path.insert(0, str(SCRIPTS_DIR))

import upsert_csv  # noqa: E402


def _make_row(**overrides: str) -> list[str]:
    base = {col: "" for col in upsert_csv.EXPECTED_COLUMNS}
    base.update(
        {
            "cdunidadegestora": "150001",
            "nmunidadegestora": "Secretaria de Teste",
            "cdgestao": "1",
            "nmgestao": "Gestão Única",
            "nucontrato": "2026CT0001",
            "idcontratado": "11.111.111/0001-11",
            "contratado": "Fornecedor Teste",
            "objeto": "Serviço de manutenção",
            "dtassinatura": "2026-10-15 00:00:00",
            "dtinicio": "2026-10-20 00:00:00",
            "vloriginal": "12345,67",
            "vlatual": "15000,50",
            "vladitado": "2654,83",
            "diasoriginais": "365",
        }
    )
    base.update(overrides)
    return [base[col] for col in upsert_csv.EXPECTED_COLUMNS]


def _write_csv(path: Path, rows: list[list[str]], header: list[str] | None = None, encoding: str = "iso-8859-1") -> Path:
    hdr = header if header is not None else upsert_csv.EXPECTED_COLUMNS
    lines = [";".join(hdr), *[";".join(r) for r in rows]]
    path.write_bytes(("\n".join(lines) + "\n").encode(encoding))
    return path


def test_converte_iso8859_virgula_decimal_e_campos_vazios(tmp_path):
    csv_file = _write_csv(tmp_path / "ok.csv", [_make_row(objeto="Aquisição de gêneros alimentícios")])

    rows, stats = upsert_csv.load_and_prepare_csv(csv_file)

    assert stats.total_lidas == 1
    assert stats.prontas == 1
    assert stats.duplicadas_descartadas == 0

    row = rows[0]
    idx = {c: i for i, c in enumerate(upsert_csv.EXPECTED_COLUMNS)}
    assert row[idx["objeto"]] == "Aquisição de gêneros alimentícios"
    assert row[idx["vloriginal"]] == Decimal("12345.67")
    assert row[idx["vlatual"]] == Decimal("15000.50")
    assert row[idx["diasoriginais"]] == 365
    assert row[idx["diasaditados"]] is None
    assert row[idx["dtfimatual"]] is None


def test_deduplica_por_chave_mantendo_ultima_ocorrencia(tmp_path):
    csv_file = _write_csv(
        tmp_path / "dup.csv",
        [
            _make_row(nucontrato="2026CT0001", vlatual="1000,00"),
            _make_row(nucontrato="2026CT0001", vlatual="2500,00"),
        ],
    )

    rows, stats = upsert_csv.load_and_prepare_csv(csv_file)

    assert stats.total_lidas == 2
    assert stats.duplicadas_descartadas == 1
    assert stats.prontas == 1
    idx_atual = upsert_csv.EXPECTED_COLUMNS.index("vlatual")
    assert rows[0][idx_atual] == Decimal("2500.00")


def test_rejeita_cabecalho_incompativel(tmp_path):
    csv_file = _write_csv(tmp_path / "bad_hdr.csv", [["1", "2"]], header=["cdunidadegestora", "nucontrato"])

    with pytest.raises(upsert_csv.UpsertValidationError, match="Cabeçalho incompatível"):
        upsert_csv.load_and_prepare_csv(csv_file)


def test_rejeita_valor_numerico_malformado(tmp_path):
    csv_file = _write_csv(tmp_path / "bad_num.csv", [_make_row(vloriginal="nao_numero")])

    with pytest.raises(upsert_csv.UpsertValidationError, match="valor numérico inválido"):
        upsert_csv.load_and_prepare_csv(csv_file)
