import * as echarts from "echarts";
import type { FiltrosGrafico } from "./filtros";
import { setLegendaExclusao } from "./legend";
import { formatarMoedaBRL, formatarMoedaCompactaBRL, formatarPercentual } from "./format";
import { isMobileViewport, tituloResponsivo } from "./theme";

interface EscaladaCustoSerieAnual {
  ano_assinatura: number;
  qt_contratos: number;
  vl_variacao_total: string | number;
  perc_variacao_media: string | number;
  perc_variacao_mediana: string | number;
  perc_variacao_ponderada: string | number;
}

interface EscaladaCustoResumo {
  total_contratos: number;
  excluidos_aditivo: number;
  excluidos_valor: number;
  total_excluidos: number;
  series: EscaladaCustoSerieAnual[];
}

export async function renderEscaladaCusto(
  containerId: string,
  legendaId: string,
  filtros: FiltrosGrafico = {},
): Promise<void> {
  const container = document.getElementById(containerId);
  if (container === null) return;

  const params = new URLSearchParams();
  if (filtros.cod_unidade_gestora) params.set("cod_unidade_gestora", filtros.cod_unidade_gestora);
  if (filtros.nm_modalidade) params.set("nm_modalidade", filtros.nm_modalidade);
  if (filtros.ano_inicio) params.set("ano_inicio", filtros.ano_inicio);
  if (filtros.ano_fim) params.set("ano_fim", filtros.ano_fim);
  const query = params.toString();

  // Agregação server-side no PostgreSQL (~1 KB em vez de ~15 MB de linhas brutas)
  const resposta = await fetch(`/api/v1/escalada-custo/resumo${query ? `?${query}` : ""}`);
  if (!resposta.ok) {
    container.textContent = `Erro ao carregar dados (HTTP ${resposta.status})`;
    return;
  }

  const resumo = (await resposta.json()) as EscaladaCustoResumo;
  const mobile = isMobileViewport();

  const instanciaExistente = echarts.getInstanceByDom(container);
  const chart = instanciaExistente ?? echarts.init(container);
  chart.setOption(
    {
      title: tituloResponsivo("Escalada de custo por ano de assinatura"),
      tooltip: {
        trigger: "axis",
        axisPointer: { type: "cross" },
        formatter: (params: unknown) => {
          const lista = Array.isArray(params) ? params : [params];
          const primeiro = lista[0] as { dataIndex?: number } | undefined;
          const idx = primeiro?.dataIndex ?? -1;
          const item = resumo.series[idx];
          if (!item) return "";
          return [
            `<strong>${item.ano_assinatura}</strong>`,
            `Variação total: <strong>${formatarMoedaBRL(Number(item.vl_variacao_total))}</strong>`,
            `Variação ponderada: <strong>${formatarPercentual(Number(item.perc_variacao_ponderada))}</strong>`,
            `Mediana: ${formatarPercentual(Number(item.perc_variacao_mediana))}`,
            `Média aritmética: ${formatarPercentual(Number(item.perc_variacao_media))}`,
            `Contratos válidos: ${item.qt_contratos.toLocaleString("pt-BR")}`,
          ].join("<br/>");
        },
      },
      legend: { bottom: 0, left: "center" },
      grid: { left: mobile ? 8 : 24, right: mobile ? 8 : 24, top: 52, bottom: 42, containLabel: true },
      xAxis: {
        type: "category",
        data: resumo.series.map((item) => String(item.ano_assinatura)),
      },
      yAxis: [
        {
          type: "value",
          name: mobile ? undefined : "Variação total (R$)",
          axisLabel: {
            formatter: (value: number) => formatarMoedaCompactaBRL(value),
          },
        },
        {
          type: "value",
          name: mobile ? undefined : "Variação ponderada (%)",
          axisLabel: {
            formatter: (value: number) => `${value}%`,
          },
        },
      ],
      series: [
        {
          name: "Variação total (R$)",
          type: "bar",
          yAxisIndex: 0,
          itemStyle: { color: "#1d4ed8", borderRadius: [4, 4, 0, 0] },
          tooltip: {
            valueFormatter: (value: number | string) => formatarMoedaBRL(Number(value)),
          },
          data: resumo.series.map((item) => Number(item.vl_variacao_total)),
        },
        {
          name: "Variação ponderada (%)",
          type: "line",
          yAxisIndex: 1,
          smooth: true,
          itemStyle: { color: "#c2410c" },
          markLine: {
            silent: true,
            symbol: "none",
            lineStyle: { type: "dashed", color: "#c2410c" },
            label: { formatter: "Ref. legal 25%", position: "insideEndTop" },
            data: [{ yAxis: 25 }],
          },
          data: resumo.series.map((item) => Number(item.perc_variacao_ponderada)),
        },
      ],
    },
    true,
  );

  requestAnimationFrame(() => chart.resize());
  if (instanciaExistente === undefined) {
    window.addEventListener("resize", () => chart.resize());
  }

  setLegendaExclusao(
    legendaId,
    `${resumo.total_excluidos.toLocaleString("pt-BR")} de ${resumo.total_contratos.toLocaleString("pt-BR")} contratos ` +
      `excluídos desta agregação por inconsistência de dado (${resumo.excluidos_aditivo.toLocaleString("pt-BR")} por ` +
      `aditivo, ${resumo.excluidos_valor.toLocaleString("pt-BR")} por valor implausível; ver ` +
      `<a href="/qualidade#metodologia">metodologia</a>).`,
  );
}
