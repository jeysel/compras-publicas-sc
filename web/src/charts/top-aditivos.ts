import type { components } from "../api-types";
import { exportarCSV } from "./csv";
import { formatarMoedaBRL, formatarPercentual } from "./format";

type EscaladaCusto = components["schemas"]["EscaladaCusto"];

export async function renderTopAditivos(
  tableId: string,
  exportBtnId: string,
  topN = 20,
  tituloElId?: string,
): Promise<void> {
  const table = document.getElementById(tableId);
  const tbody = table?.querySelector("tbody");
  const exportBtn = document.getElementById(exportBtnId) as HTMLButtonElement | null;
  if (table === null || tbody == null) return;

  const tituloEl = tituloElId ? document.getElementById(tituloElId) : null;
  if (tituloEl !== null) {
    tituloEl.textContent = `Top ${topN} maiores aditivos de acréscimo`;
  }

  const resposta = await fetch(`/api/v1/top-aditivos?top_n=${topN}`);
  if (!resposta.ok) {
    tbody.textContent = "";
    const row = tbody.insertRow();
    const cell = row.insertCell();
    cell.colSpan = 6;
    cell.textContent = `Erro ao carregar top aditivos (HTTP ${resposta.status})`;
    return;
  }

  const linhas = (await resposta.json()) as EscaladaCusto[];
  tbody.textContent = "";
  for (const item of linhas) {
    const row = tbody.insertRow();
    row.insertCell().textContent = item.nu_contrato;
    row.insertCell().textContent = (item.nm_unidade_gestora ?? item.cod_unidade_gestora).trim();
    row.insertCell().textContent = (item.nm_contratado ?? item.id_contratado).trim();

    const cOrig = row.insertCell();
    cOrig.textContent = item.vl_original == null ? "—" : formatarMoedaBRL(Number(item.vl_original));
    cOrig.classList.add("num");

    const cVar = row.insertCell();
    cVar.textContent = item.vl_variacao == null ? "—" : formatarMoedaBRL(Number(item.vl_variacao));
    cVar.classList.add("num");

    const cPerc = row.insertCell();
    cPerc.textContent = item.perc_variacao == null ? "—" : formatarPercentual(Number(item.perc_variacao));
    cPerc.classList.add("num");
  }

  if (exportBtn !== null) {
    exportBtn.onclick = () => {
      exportarCSV(
        "top-20-aditivos-sc.csv",
        ["Contrato", "Órgão", "Fornecedor", "Valor Original (R$)", "Variação (R$)", "Variação (%)"],
        linhas.map((item) => [
          item.nu_contrato,
          (item.nm_unidade_gestora ?? item.cod_unidade_gestora).trim(),
          (item.nm_contratado ?? item.id_contratado).trim(),
          item.vl_original,
          item.vl_variacao,
          item.perc_variacao,
        ]),
      );
    };
  }
}
