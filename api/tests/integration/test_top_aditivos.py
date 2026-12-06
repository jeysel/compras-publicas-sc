import pytest

pytestmark = pytest.mark.integration


def test_top_aditivos_retorna_apenas_acrescimos_validos(client):
    # Apenas CT-TESTE-002 (vl_variacao=+5000) é acréscimo válido no fixture:
    # CT-TESTE-003 tem fl_aditivo_inconsistente=true e CT-TESTE-004 tem
    # fl_valor_suspeito=true — ambos devem ser excluídos.
    response = client.get("/api/v1/top-aditivos")

    assert response.status_code == 200
    body = response.json()
    assert len(body) == 1
    assert body[0]["nu_contrato"] == "CT-TESTE-002"
    assert float(body[0]["vl_variacao"]) == 5000.0
