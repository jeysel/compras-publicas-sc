import pytest

pytestmark = pytest.mark.integration


def test_ramos_lista_segmentos_com_outros_ao_final(client):
    response = client.get("/api/v1/ramos")

    assert response.status_code == 200
    body = response.json()
    assert len(body) > 0
    nomes = [r["ramo_atividade"] for r in body]
    assert "Combustíveis e Energia" in nomes
    if "Outros" in nomes:
        assert nomes[-1] == "Outros"
