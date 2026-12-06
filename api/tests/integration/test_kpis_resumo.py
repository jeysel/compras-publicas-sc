import pytest

pytestmark = pytest.mark.integration


def test_kpis_resumo_agrega_sobre_todo_o_fixture(client):
    # mart_escalada_custo não exclui fl_valor_suspeito/fl_aditivo_inconsistente
    # (decisão documentada no próprio mart — "contexto, não filtro"), por isso
    # as 8 linhas de 2016+ do fixture contam todas aqui. A 9ª linha
    # (CT-TESTE-PRE2016, assinada em 2014) é cortada em stg_contratos pela
    # fronteira de cobertura oficial (spec 034) e não chega à mart.
    # contratos_com_aditivo conta vl_variacao <> 0: linhas 2 (+5000),
    # 3 (+2000) e 4 (+599500000) = 3.
    # valor_total_atual soma vl_atual excluindo fl_valor_suspeito (linha 4):
    # 50000 + 45000 + 12000 + 20000 + 15000 + 30000 + 25000 = 197000.00.
    # ultima_atualizacao cai no fallback MAX(dt_assinatura) = 2025-04-18.
    response = client.get("/api/v1/kpis-resumo")

    assert response.status_code == 200
    assert response.json() == {
        "total_contratos": 8,
        "fornecedores_distintos": 3,
        "orgaos_distintos": 2,
        "contratos_com_aditivo": 3,
        "valor_total_atual": "197000.00",
        "ultima_atualizacao": "2025-04-18",
    }
