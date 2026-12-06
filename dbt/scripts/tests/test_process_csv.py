"""Testes unitários para dbt/scripts/process_csv.py (spec 019)."""

from __future__ import annotations

import csv
import sys
from pathlib import Path

import pytest

SCRIPTS_DIR = Path(__file__).resolve().parents[1]
if str(SCRIPTS_DIR) not in sys.path:
    sys.path.insert(0, str(SCRIPTS_DIR))

import process_csv  # noqa: E402


def _write_raw(path: Path, content: str) -> Path:
    path.write_text(content, encoding="utf-8")
    return path


def test_filtra_colunas_extras_reordena_e_case_insensitive(tmp_path):
    seed = _write_raw(tmp_path / "seed.csv", "nucontrato;objeto;vloriginal\n")
    downloaded = _write_raw(
        tmp_path / "downloaded.csv",
        "VLORIGINAL;coluna_nova;NuContrato;OBJETO\n"
        "1000;extra_a;CT-001;Compra de papel\n"
        "2500;extra_b;CT-002;Servico de limpeza\n",
    )
    output = tmp_path / "out.csv"

    header, linhas_ok, quarentena, stats = process_csv.processar(str(seed), str(downloaded))
    process_csv.escrever_saida(str(output), header, linhas_ok)

    assert header == ["nucontrato", "objeto", "vloriginal"]
    assert stats == (2, 2, 0, 0)
    assert quarentena == []

    with output.open(encoding="utf-8") as f:
        rows = list(csv.reader(f, delimiter=";"))
    assert rows == [
        ["nucontrato", "objeto", "vloriginal"],
        ["CT-001", "Compra de papel", "1000"],
        ["CT-002", "Servico de limpeza", "2500"],
    ]


def test_repara_aspas_escapadas_com_barra_invertida(tmp_path):
    seed = _write_raw(tmp_path / "seed.csv", "nucontrato;objeto;vloriginal\n")
    # Linha 2 tem \" fora do padrão RFC4180 seguido de ';' dentro do campo citado
    downloaded = _write_raw(
        tmp_path / "downloaded.csv",
        'nucontrato;objeto;vloriginal\n'
        'CT-001;"Objeto com \\"aspas\\"; e ponto-e-virgula";1500\n',
    )

    _, linhas_ok, quarentena, stats = process_csv.processar(str(seed), str(downloaded))

    assert stats == (1, 0, 1, 0)
    assert quarentena == []
    assert linhas_ok == [["CT-001", 'Objeto com "aspas"; e ponto-e-virgula', "1500"]]


def test_quarentena_linha_irrecuperavel_e_cumulativa(tmp_path, monkeypatch, capsys):
    seed = _write_raw(tmp_path / "seed.csv", "nucontrato;objeto;vloriginal\n")
    downloaded = _write_raw(
        tmp_path / "downloaded.csv",
        "nucontrato;objeto;vloriginal\n"
        "CT-001;Linha valida;1000\n"
        "CT-002;Campo;extra;sem;aspas;2000\n",
    )
    output = tmp_path / "out.csv"
    quarantine = tmp_path / "logs" / "quarentena.csv"

    monkeypatch.setenv("QUARANTINE_FILE", str(quarantine))
    monkeypatch.setattr(sys, "argv", ["process_csv.py", str(seed), str(downloaded), str(output)])

    assert process_csv.main() == 0
    stdout = capsys.readouterr().out
    assert "2 linhas lidas | 1 ok | 0 reparadas | 1 em quarentena" in stdout

    # Executa uma segunda vez para confirmar comportamento cumulativo sem duplicar header
    assert process_csv.main() == 0
    with quarantine.open(encoding="utf-8") as f:
        q_rows = list(csv.reader(f, delimiter=";"))
    assert q_rows[0] == ["numero_linha", "motivo", "linha_bruta"]
    assert len(q_rows) == 3  # 1 header + 2 execuções


def test_falha_quando_coluna_esperada_esta_ausente(tmp_path, monkeypatch):
    seed = _write_raw(tmp_path / "seed.csv", "nucontrato;objeto;vloriginal\n")
    downloaded = _write_raw(tmp_path / "downloaded.csv", "nucontrato;objeto\nCT-001;Teste\n")
    output = tmp_path / "out.csv"
    quarantine = tmp_path / "quarentena.csv"

    monkeypatch.setenv("QUARANTINE_FILE", str(quarantine))
    monkeypatch.setattr(sys, "argv", ["process_csv.py", str(seed), str(downloaded), str(output)])

    assert process_csv.main() == 1
    assert not output.exists()
    assert not quarantine.exists()


def test_falha_em_arquivo_vazio(tmp_path):
    seed = _write_raw(tmp_path / "seed.csv", "nucontrato;objeto\n")
    downloaded = _write_raw(tmp_path / "empty.csv", "")

    with pytest.raises(process_csv.ProcessamentoError):
        process_csv.processar(str(seed), str(downloaded))
