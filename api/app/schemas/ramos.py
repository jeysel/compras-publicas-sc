from decimal import Decimal

from pydantic import BaseModel, Field


class RamoAtividade(BaseModel):
    ramo_atividade: str = Field(..., description="Ramo de atividade classificado por palavras-chave do objeto")
    qt_contratos: int = Field(..., description="Quantidade total de contratos no ramo")
    vl_total_atual: Decimal = Field(..., description="Valor total atual (R$), excluindo fl_valor_suspeito")
    perc_sobre_total_qt: Decimal | None = Field(None, description="Participação percentual sobre o total de contratos")
    perc_sobre_total_valor: Decimal | None = Field(None, description="Participação percentual sobre o valor total")
