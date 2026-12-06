import type { components } from "../api-types";
import { formatarData, formatarMoedaCompactaBRL } from "./format";

type KpisResumo = components["schemas"]["KpisResumo"];

export async function renderKpisResumo(): Promise<void> {
  const totalContratosEl = document.getElementById("kpi-total-contratos");
  const valorTotalEl = document.getElementById("kpi-valor-total");
  const fornecedoresEl = document.getElementById("kpi-fornecedores-distintos");
  const orgaosEl = document.getElementById("kpi-orgaos-distintos");
  const comAditivoEl = document.getElementById("kpi-contratos-com-aditivo");
  const ultimaAtualizacaoEl = document.getElementById("kpi-ultima-atualizacao");
  if (
    totalContratosEl == null ||
    valorTotalEl == null ||
    fornecedoresEl == null ||
    orgaosEl == null ||
    comAditivoEl == null ||
    ultimaAtualizacaoEl == null
  ) {
    return;
  }

  const resposta = await fetch("/api/v1/kpis-resumo");
  if (!resposta.ok) {
    for (const el of [
      totalContratosEl,
      valorTotalEl,
      fornecedoresEl,
      orgaosEl,
      comAditivoEl,
      ultimaAtualizacaoEl,
    ]) {
      el.textContent = "—";
    }
    return;
  }

  const kpis = (await resposta.json()) as KpisResumo;
  totalContratosEl.textContent = kpis.total_contratos.toLocaleString("pt-BR");
  valorTotalEl.textContent = formatarMoedaCompactaBRL(Number(kpis.valor_total_atual));
  fornecedoresEl.textContent = kpis.fornecedores_distintos.toLocaleString("pt-BR");
  orgaosEl.textContent = kpis.orgaos_distintos.toLocaleString("pt-BR");
  comAditivoEl.textContent = kpis.contratos_com_aditivo.toLocaleString("pt-BR");
  ultimaAtualizacaoEl.textContent = formatarData(kpis.ultima_atualizacao);
}
