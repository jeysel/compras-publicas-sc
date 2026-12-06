import type { components } from "../api-types";
import { exportarCSV } from "./csv";
import type { FiltroAnoIntervalo } from "./filtros";
import { formatarPercentual } from "./format";
import { criarPaginador } from "./pagination";

type QualidadeDadoOrgao = components["schemas"]["QualidadeDadoOrgao"];

export async function renderQualidadeDadoOrgao(
  tableId: string,
  botaoId: string,
  filtros: FiltroAnoIntervalo = {},
  exportBtnId?: string,
): Promise<void> {
  const table = document.getElementById(tableId);
  const tbody = table?.querySelector("tbody");
  const botao = document.getElementById(botaoId) as HTMLButtonElement | null;
  const exportBtn = exportBtnId ? (document.getElementById(exportBtnId) as HTMLButtonElement | null) : null;
  if (table === null || tbody == null) return;

  const params = new URLSearchParams();
  if (filtros.ano_inicio) params.set("ano_inicio", filtros.ano_inicio);
  if (filtros.ano_fim) params.set("ano_fim", filtros.ano_fim);
  const query = params.toString();

  const resposta = await fetch(`/api/v1/qualidade-dado-orgao${query ? `?${query}` : ""}`);
  if (!resposta.ok) {
    tbody.textContent = "";
    const row = tbody.insertRow();
    const cell = row.insertCell();
    cell.colSpan = 4;
    cell.textContent = `Erro ao carregar dados (HTTP ${resposta.status})`;
    return;
  }

  const linhas = (await resposta.json()) as QualidadeDadoOrgao[];

  tbody.textContent = "";
  criarPaginador(
    linhas,
    tbody,
    (linha, row) => {
      row.insertCell().textContent = (linha.nm_unidade_gestora ?? linha.cod_unidade_gestora).trim();
      row.insertCell().textContent = linha.qt_contratos.toLocaleString("pt-BR");
      row.insertCell().textContent = formatarPercentual(Number(linha.perc_aditivo_inconsistente));
      row.insertCell().textContent = formatarPercentual(Number(linha.perc_valor_suspeito));
      for (const cell of Array.from(row.cells).slice(1)) cell.classList.add("num");
    },
    botao,
  );

  if (exportBtn !== null) {
    exportBtn.onclick = () => {
      exportarCSV(
        "qualidade-dados-por-orgao-sc.csv",
        ["Código UG", "Órgão", "Contratos", "Aditivo Inconsistente (%)", "Valor Suspeito (%)"],
        linhas.map((linha) => [
          linha.cod_unidade_gestora,
          (linha.nm_unidade_gestora ?? "").trim(),
          linha.qt_contratos,
          linha.perc_aditivo_inconsistente,
          linha.perc_valor_suspeito,
        ]),
      );
    };
  }
}
