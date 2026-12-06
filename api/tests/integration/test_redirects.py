import pytest

pytestmark = pytest.mark.integration


@pytest.mark.parametrize(
    "path",
    [
        "/",
        "/serie-temporal",
        "/aditivos",
        "/fornecedores",
        "/segmentos",
        "/orgaos",
        "/qualidade",
    ],
)
def test_paginas_consolidadas_retornam_200(client, path):
    response = client.get(path)
    assert response.status_code == 200


@pytest.mark.parametrize(
    ("old_path", "expected_target"),
    [
        ("/graficos/serie-temporal", "/serie-temporal"),
        ("/graficos/escalada-custo", "/aditivos"),
        ("/relatorios/variacao-custo-modalidade", "/aditivos#modalidade"),
        ("/relatorios/variacao-prazo-modalidade", "/aditivos"),
        ("/graficos/concentracao-fornecedor", "/fornecedores"),
        ("/relatorios/perfil-fornecedores", "/fornecedores#perfil"),
        ("/graficos/fornecedor-por-segmento", "/segmentos"),
        ("/relatorios/fornecedor-por-segmento", "/segmentos#contratos"),
        ("/graficos/diversidade-vencedores", "/orgaos"),
        ("/relatorios/perfil-orgaos", "/orgaos#perfil"),
        ("/relatorios/qualidade-dado-orgao", "/qualidade"),
        ("/metodologia", "/qualidade#metodologia"),
    ],
)
def test_rotas_legadas_redirecionam_com_308(client, old_path, expected_target):
    response = client.get(old_path, follow_redirects=False)
    assert response.status_code == 308
    assert response.headers["location"] == expected_target
