from datetime import date
from decimal import Decimal

from pydantic import BaseModel, Field


class DiversidadeVencedores(BaseModel):
    cod_unidade_gestora: str = Field(..., description="Código da unidade gestora")
    nm_unidade_gestora: str | None = Field(None, description="Nome da unidade gestora")
    nu_processo: str = Field(..., description="Número do processo licitatório")
    qt_contratos: int = Field(..., description="Quantidade de contratos vinculados a este processo")
    qt_fornecedores_distintos: int = Field(
        ..., description="Quantidade de fornecedores distintos que venceram contratos deste processo"
    )
    qt_modalidades_distintas: int | None = Field(
        None, description="Quantidade de modalidades distintas usadas nos contratos deste processo"
    )
    vl_total_original: Decimal | None = Field(None, description="Soma de vl_original dos contratos deste processo")
    vl_total_atual: Decimal | None = Field(None, description="Soma de vl_atual dos contratos deste processo")
    vl_total_variacao: Decimal | None = Field(None, description="Soma de vl_variacao dos contratos deste processo")
    dt_primeiro_contrato: date | None = Field(None, description="Data de assinatura do contrato mais antigo")
    dt_ultimo_contrato: date | None = Field(None, description="Data de assinatura do contrato mais recente")
    ano_abertura: int | None = Field(
        None, description="Ano de dt_primeiro_contrato — usado como filtro de ano do processo (spec 029)"
    )
    ds_diversidade: str | None = Field(
        None, description="Classificação: 'Fornecedor único' ou 'Múltiplos fornecedores'"
    )
    rank_por_diversidade: int | None = Field(
        None, description="Ranking do processo por quantidade de fornecedores distintos (1 = mais diverso)"
    )


class DiversidadeVencedoresResumo(BaseModel):
    ano_abertura: int = Field(..., description="Ano de abertura do processo")
    qt_fornecedor_unico: int = Field(..., description="Processos vencidos por um único fornecedor")
    qt_multiplos_fornecedores: int = Field(..., description="Processos vencidos por múltiplos fornecedores")
    qt_total: int = Field(..., description="Total de processos no ano")
    perc_multiplos: Decimal = Field(..., description="Percentual de processos com múltiplos fornecedores")

