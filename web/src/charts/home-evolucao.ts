import * as echarts from "echarts";
import type { components } from "../api-types";
import { formatarMoedaBRL, formatarMoedaCompactaBRL } from "./format";
import { isMobileViewport } from "./theme";

type ContratosTemporal = components["schemas"]["ContratosTemporal"];

export async function renderHomeEvolucao(containerId: string): Promise<void> {
  const container = document.getElementById(containerId);
  if (container === null) return;

  const resposta = await fetch("/api/v1/contratos-temporal?tp_recorte=Geral");
  if (!resposta.ok) {
    container.textContent = `Erro ao carregar evolução anual (HTTP ${resposta.status})`;
    return;
  }

  const linhas = (await resposta.json()) as ContratosTemporal[];
  const porAno = new Map<number, number>();
  for (const item of linhas) {
    const atual = porAno.get(item.ano_assinatura) ?? 0;
    porAno.set(item.ano_assinatura, atual + Number(item.vl_total_atual ?? 0));
  }

  const anos = Array.from(porAno.keys()).sort((a, b) => a - b);
  const valores = anos.map((ano) => porAno.get(ano) ?? 0);
  const mobile = isMobileViewport();

  const instanciaExistente = echarts.getInstanceByDom(container);
  const chart = instanciaExistente ?? echarts.init(container);
  chart.setOption(
    {
      tooltip: {
        trigger: "axis",
        valueFormatter: (value: number | string) => formatarMoedaBRL(Number(value)),
      },
      grid: { left: mobile ? 8 : 24, right: 16, top: 20, bottom: 28, containLabel: true },
      xAxis: {
        type: "category",
        data: anos.map(String),
      },
      yAxis: {
        type: "value",
        axisLabel: {
          formatter: (value: number) => formatarMoedaCompactaBRL(value),
        },
      },
      series: [
        {
          name: "Valor contratado",
          type: "bar",
          barMaxWidth: 44,
          itemStyle: { color: "#1d4ed8", borderRadius: [4, 4, 0, 0] },
          data: valores,
        },
      ],
    },
    true,
  );

  requestAnimationFrame(() => chart.resize());
  if (instanciaExistente === undefined) {
    window.addEventListener("resize", () => chart.resize());
  }
}
