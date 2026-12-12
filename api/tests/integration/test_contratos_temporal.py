import pytest

pytestmark = pytest.mark.integration


def test_recorte_por_orgao_soma_contratos_do_periodo(client):
    # ORG_A em 2023 só tem as linhas 1 (mar/2023) e 8 (jun/2023) — meses
    # diferentes, então int_contratos_evolucao_por_orgao gera 2 linhas
    # mensais distintas no recorte 'Órgão'. cod_unidade_gestora filtra
    # implicitamente pro recorte 'Órgão' (os outros dois recortes têm
    # cod_unidade_gestora NULL).
    response = client.get(
        "/api/v1/contratos-temporal",
        params={"cod_unidade_gestora": "900001", "ano_inicio": 2023, "ano_fim": 2023},
    )

    assert response.status_code == 200
    body = response.json()

    assert len(body) == 2
    assert all(r["tp_recorte"] == "Órgão" for r in body)
    assert sum(r["qt_contratos"] for r in body) == 2


def test_filtro_ano_sem_resultado_retorna_lista_vazia(client):
    response = client.get("/api/v1/contratos-temporal", params={"ano_inicio": 2099})

    assert response.status_code == 200
    assert response.json() == []


def test_filtro_por_modalidade_normalizada_retorna_serie(client):
    response = client.get(
        "/api/v1/contratos-temporal",
        params={"nm_modalidade": "Pregão Eletrônico - Leis 10.520/2002 e 14.133/2021"},
    )

    assert response.status_code == 200
    body = response.json()
    assert len(body) > 0
    assert all(r["tp_recorte"] == "Modalidade" for r in body)
    assert all(r["nm_modalidade"] == "Pregão Eletrônico - Leis 10.520/2002 e 14.133/2021" for r in body)


def test_tp_recorte_geral_devolve_so_o_total_sem_repetir_contratos(client):
    # Spec 045: os três recortes cobrem os mesmos contratos; somar todos
    # triplica o valor. 2024 no seed = 45.000 (linha 2) + 12.000 (linha 3).
    response = client.get(
        "/api/v1/contratos-temporal",
        params={"tp_recorte": "Geral", "ano_inicio": 2024, "ano_fim": 2024},
    )

    assert response.status_code == 200
    body = response.json()
    assert {r["tp_recorte"] for r in body} == {"Geral"}
    assert sum(float(r["vl_total_atual"]) for r in body) == 57_000


@pytest.mark.parametrize("recorte", ["Órgão", "Modalidade"])
def test_tp_recorte_filtra_os_demais_recortes(client, recorte):
    response = client.get("/api/v1/contratos-temporal", params={"tp_recorte": recorte})

    assert response.status_code == 200
    assert {r["tp_recorte"] for r in response.json()} == {recorte}


def test_sem_tp_recorte_continua_devolvendo_os_tres_recortes(client):
    response = client.get("/api/v1/contratos-temporal")

    assert response.status_code == 200
    assert {r["tp_recorte"] for r in response.json()} == {"Geral", "Órgão", "Modalidade"}


def test_tp_recorte_invalido_retorna_422(client):
    response = client.get("/api/v1/contratos-temporal", params={"tp_recorte": "Estado"})

    assert response.status_code == 422


def test_tp_recorte_geral_com_orgao_retorna_lista_vazia(client):
    # O recorte 'Geral' tem cod_unidade_gestora NULL — a combinação não casa.
    response = client.get(
        "/api/v1/contratos-temporal",
        params={"tp_recorte": "Geral", "cod_unidade_gestora": "900001"},
    )

    assert response.status_code == 200
    assert response.json() == []
