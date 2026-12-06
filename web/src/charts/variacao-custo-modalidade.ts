import * as echarts from "echarts";
import type { components } from "../api-types";
import type { FiltroAnoIntervalo } from "./filtros";
import { formatarPercentual, truncarTexto } from "./format";
import { criarPaginador } from "./pagination";
import { isMobileViewport } from "./theme";

type VariacaoCustoModalidade = components["schemas"]["VariacaoCustoModalidade"];

// Materialidade mínima para comparar taxa de variação entre modalidades — evita destacar
// uma modalidade com poucos contratos só porque a média saiu alta por acaso de amostra.
const LIMIAR_VOLUME_INSIGHT = 500;

// "Não informado"/"Não Aplicável" são rótulos residuais da fonte, não modalidades de
// licitação reais — excluídos da comparação de taxa para não produzir um insight sem
// sentido jurídico (ex.: comparar contra um "Não Aplicável" com variação média alta).
function ehModalidadeReal(nm_modalidade: string): boolean {
  return !nm_modalidade.startsWith("Não ");
}

function montarInsight(linhas: VariacaoCustoModalidade[]): string {
  const reais = linhas.filter((l) => ehModalidadeReal(l.nm_modalidade));
  if (reais.length === 0) return "";
  const totalContratos = linhas.reduce((soma, l) => soma + l.qt_contratos_com_aditivo, 0);
  const maisFrequente = reais.reduce((max, l) =>
    l.qt_contratos_com_aditivo > max.qt_contratos_com_aditivo ? l : max,
  );
  const percFrequente = formatarPercentual((maisFrequente.qt_contratos_com_aditivo / totalContratos) * 100);

  let texto =
    `${maisFrequente.nm_modalidade} concentra a maior parte dos contratos com aditivo de valor: ` +
    `${maisFrequente.qt_contratos_com_aditivo.toLocaleString("pt-BR")} contratos (${percFrequente} do total), ` +
    `com variação ponderada de custo de ${formatarPercentual(Number(maisFrequente.perc_variacao_ponderada))} ` +
    `(mediana de ${formatarPercentual(Number(maisFrequente.perc_variacao_mediana))}).`;

  const comVolumeRelevante = reais.filter((l) => l.qt_contratos_com_aditivo >= LIMIAR_VOLUME_INSIGHT);
  if (comVolumeRelevante.length > 0) {
    const maiorVariacao = comVolumeRelevante.reduce((max, l) =>
      Number(l.perc_variacao_ponderada) > Number(max.perc_variacao_ponderada) ? l : max,
    );
    if (maiorVariacao.nm_modalidade !== maisFrequente.nm_modalidade) {
      texto +=
        ` Entre modalidades com pelo menos ${LIMIAR_VOLUME_INSIGHT} contratos com aditivo, ${maiorVariacao.nm_modalidade} ` +
        `tem a maior variação ponderada de custo, ${formatarPercentual(Number(maiorVariacao.perc_variacao_ponderada))} — ` +
        `acima do ${formatarPercentual(Number(maisFrequente.perc_variacao_ponderada))} de ${maisFrequente.nm_modalidade}, ` +
        `com ${maiorVariacao.qt_contratos_com_aditivo.toLocaleString("pt-BR")} contratos com aditivo.`;
    }
  }
  return texto;
}

export async function renderVariacaoCustoModalidade(
  containerId: string,
  tableId: string,
  botaoId: string,
  insightId: string,
  filtros: FiltroAnoIntervalo = {},
): Promise<void> {
  const container = document.getElementById(containerId);
  const table = document.getElementById(tableId);
  const tbody = table?.querySelector("tbody");
  const botao = document.getElementById(botaoId) as HTMLButtonElement | null;
  const insight = document.getElementById(insightId);
  if (container === null || table === null || tbody == null) return;

  const params = new URLSearchParams();
  if (filtros.ano_inicio) params.set("ano_inicio", filtros.ano_inicio);
  if (filtros.ano_fim) params.set("ano_fim", filtros.ano_fim);
  const query = params.toString();

  const resposta = await fetch(`/api/v1/variacao-custo-modalidade${query ? `?${query}` : ""}`);
  if (!resposta.ok) {
    container.textContent = `Erro ao carregar dados (HTTP ${resposta.status})`;
    return;
  }

  // A API já retorna as linhas ordenadas por qt_contratos_com_aditivo (tabela); o gráfico
  // precisa de uma ordem própria por perc_variacao_ponderada para as barras saírem maior-primeiro.
  const linhas = (await resposta.json()) as VariacaoCustoModalidade[];
  const porVariacao = [...linhas].sort(
    (a, b) => Number(b.perc_variacao_ponderada) - Number(a.perc_variacao_ponderada),
  );
  const ordenadoInvertido = [...porVariacao].reverse();

  if (insight !== null) insight.textContent = montarInsight(linhas);

  const mobile = isMobileViewport();
  const alturaBarras = Math.max(380, ordenadoInvertido.length * (mobile ? 28 : 30) + 60);
  container.style.height = `${alturaBarras}px`;
  const maxChars = mobile ? 18 : 34;

  // notMerge: true evita que categorias/série de uma chamada anterior (outro filtro)
  // sobrevivam misturadas ao trocar o filtro e re-renderizar na mesma instância.
  const instanciaExistente = echarts.getInstanceByDom(container);
  const chart = instanciaExistente ?? echarts.init(container);
  chart.setOption(
    {
      tooltip: {
        trigger: "axis",
        axisPointer: { type: "shadow" },
        formatter: (params: unknown) => {
          const lista = Array.isArray(params) ? params : [params];
          const primeiro = lista[0] as { dataIndex?: number } | undefined;
          const idx = primeiro?.dataIndex ?? -1;
          const item = ordenadoInvertido[idx];
          if (!item) return "";
          return [
            `<strong>${item.nm_modalidade}</strong>`,
            `Variação ponderada: <strong>${formatarPercentual(Number(item.perc_variacao_ponderada))}</strong>`,
            `Mediana: ${formatarPercentual(Number(item.perc_variacao_mediana))}`,
            `Média aritmética: ${formatarPercentual(Number(item.perc_variacao_media))}`,
            `Contratos com aditivo: ${item.qt_contratos_com_aditivo.toLocaleString("pt-BR")}`,
          ].join("<br/>");
        },
      },
      grid: { left: mobile ? 8 : 16, right: mobile ? 24 : 48, top: 12, bottom: 32, containLabel: true },
      xAxis: { type: "value", axisLabel: { formatter: (value: number) => formatarPercentual(value) } },
      yAxis: {
        type: "category",
        axisLabel: { fontSize: mobile ? 11 : 12 },
        data: ordenadoInvertido.map((l) => truncarTexto(l.nm_modalidade, maxChars)),
      },
      series: [
        {
          name: "Variação ponderada de custo",
          type: "bar",
          barMaxWidth: 20,
          itemStyle: { color: "#1d4ed8", borderRadius: [0, 4, 4, 0] },
          markLine: {
            silent: true,
            symbol: "none",
            lineStyle: { type: "dashed", color: "#c2410c" },
            label: { formatter: "Ref. legal 25%", position: "insideEndTop" },
            data: [{ xAxis: 25 }],
          },
          data: ordenadoInvertido.map((l) => Number(l.perc_variacao_ponderada)),
        },
      ],
    },
    true,
  );

  // Fix especulativo para gráfico encolhido observado em iPhone real — causa não
  // confirmada em código (container já tem altura px explícita, listener de resize já
  // existia); força um resize após o primeiro layout do Safari por precaução. Investigação
  // em iOS real segue pendente (spec 036, "Não validado") — isto NÃO foi confirmado como
  // correção, só mantido por precaução.
  requestAnimationFrame(() => chart.resize());
  // Listener de resize só é anexado na primeira renderização — reaproveitar a instância
  // ao trocar filtro não deve empilhar um novo listener a cada troca.
  if (instanciaExistente === undefined) {
    window.addEventListener("resize", () => chart.resize());
  }

  tbody.textContent = "";
  criarPaginador(
    linhas,
    tbody,
    (linha, row) => {
      row.insertCell().textContent = linha.nm_modalidade;
      row.insertCell().textContent = String(linha.qt_contratos_com_aditivo);
      row.insertCell().textContent = formatarPercentual(Number(linha.perc_variacao_ponderada));
      row.insertCell().textContent = formatarPercentual(Number(linha.perc_variacao_mediana));
      for (const cell of Array.from(row.cells).slice(1)) cell.classList.add("num");
    },
    botao,
  );
}
