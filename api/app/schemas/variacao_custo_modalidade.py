from decimal import Decimal

from pydantic import BaseModel, Field


class VariacaoCustoModalidade(BaseModel):
    nm_modalidade: str = Field(..., description="Modalidade de licitação normalizada (nm_modalidade_norm, spec 025)")
    qt_contratos_com_aditivo: int = Field(
        ..., description="Quantidade de contratos com vl_variacao <> 0, excluindo fl_aditivo_inconsistente/fl_valor_suspeito"
    )
    perc_variacao_media: Decimal = Field(
        ..., description="Média de perc_variacao entre os contratos com aditivo de valor"
    )
    perc_variacao_mediana: Decimal = Field(
        ..., description="Mediana de perc_variacao entre os contratos com aditivo de valor (resiliente a outliers)"
    )
    perc_variacao_ponderada: Decimal = Field(
        ..., description="Variação percentual ponderada pelo valor: sum(vl_variacao) / sum(vl_original) * 100"
    )
