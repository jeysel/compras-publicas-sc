import pytest

pytestmark = pytest.mark.integration


def test_lista_contratos_do_orgao_sem_filtrar_flags_de_qualidade(client):
    # mart_escalada_custo expõe fl_aditivo_inconsistente/fl_valor_suspeito
    # como contexto, não filtro (decisão documentada no próprio .sql) — as 5
    # linhas do ORG_A (1, 2, 3, 6, 8) devem todas aparecer, inclusive a
    # linha 3 (fl_aditivo_inconsistente=true).
    response = client.get("/api/v1/escalada-custo", params={"cod_unidade_gestora": "900001"})

    assert response.status_code == 200
    body = response.json()

    assert len(body) == 5
    assert {c["nu_contrato"] for c in body} == {
        "CT-TESTE-001", "CT-TESTE-002", "CT-TESTE-003", "CT-TESTE-006", "CT-TESTE-008",
    }


def test_filtro_ano_sem_resultado_retorna_lista_vazia(client):
    response = client.get("/api/v1/escalada-custo", params={"ano_inicio": 2099})

    assert response.status_code == 200
    assert response.json() == []


def test_escalada_custo_resumo_agrega_no_banco_e_reporta_exclusoes(client):
    response = client.get("/api/v1/escalada-custo/resumo")

    assert response.status_code == 200
    body = response.json()
    assert body["total_contratos"] == 8
    assert body["excluidos_aditivo"] == 1
    assert body["excluidos_valor"] == 1
    assert body["total_excluidos"] == 2
    by_ano = {s["ano_assinatura"]: s for s in body["series"]}
    assert float(by_ano[2024]["vl_variacao_total"]) == 5000.0
    assert float(by_ano[2024]["perc_variacao_media"]) == 12.5
    assert float(by_ano[2024]["perc_variacao_mediana"]) == 12.5
    assert float(by_ano[2024]["perc_variacao_ponderada"]) == 12.5


def test_escalada_custo_aceita_modalidade_normalizada(client):
    response = client.get(
        "/api/v1/escalada-custo",
        params={"nm_modalidade": "Pregão Eletrônico - Leis 10.520/2002 e 14.133/2021"},
    )

    assert response.status_code == 200
    body = response.json()
    assert len(body) == 5


def test_escalada_custo_resumo_filtra_por_tipo_variacao(client):
    res_acrescimo = client.get("/api/v1/escalada-custo/resumo", params={"tipo_variacao": "acrescimo"})
    assert res_acrescimo.status_code == 200
    body_acrescimo = res_acrescimo.json()
    assert len(body_acrescimo["series"]) == 1
    assert body_acrescimo["series"][0]["ano_assinatura"] == 2024
    assert body_acrescimo["series"][0]["qt_contratos"] == 1
    assert float(body_acrescimo["series"][0]["vl_variacao_total"]) == 5000.0
    assert float(body_acrescimo["series"][0]["perc_variacao_ponderada"]) == 12.5

    res_reducao = client.get("/api/v1/escalada-custo/resumo", params={"tipo_variacao": "reducao"})
    assert res_reducao.status_code == 200
    assert res_reducao.json()["series"] == []

    res_invalido = client.get("/api/v1/escalada-custo/resumo", params={"tipo_variacao": "invalido"})
    assert res_invalido.status_code == 422


