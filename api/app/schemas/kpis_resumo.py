from datetime import date
from decimal import Decimal

from pydantic import BaseModel, Field


class KpisResumo(BaseModel):
    total_contratos: int = Field(..., description="Total de contratos")
    fornecedores_distintos: int = Field(..., description="Quantidade de fornecedores distintos")
    orgaos_distintos: int = Field(..., description="Quantidade de órgãos distintos")
    contratos_com_aditivo: int = Field(..., description="Quantidade de contratos com vl_variacao <> 0")
    valor_total_atual: Decimal = Field(
        ...,
        description="Soma de vl_atual dos contratos válidos (excluindo fl_valor_suspeito)",
    )
    ultima_atualizacao: date | None = Field(
        None,
        description="Data do último insert/carga (mart_pipeline_metadata / pipeline_metadata, fallback para MAX(dt_assinatura))",
    )
