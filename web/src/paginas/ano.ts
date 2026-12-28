// Contratos assinados em um ano: contratado e pago, sempre dos mesmos contratos.
import { pedir } from "../api.ts";
import { achar, h, link, trocar, type Filho } from "../dom.ts";
import { contar, data, numero, reais } from "../formato.ts";
import { avisoDasObras, periodoPorExtenso } from "../frases.ts";
import { carregando, falha, limpar } from "../partes/estados.ts";
import { quadro } from "../partes/tabela.ts";
import type { AnoResumo } from "../tipos.ts";

const GRUPOS = { bens_e_servicos: "Bens e serviços", obras: "Obras", total: "Total" } as const;

function desenhar(d: AnoResumo, corpo: HTMLElement): void {
  const total = d.grupos.find((g) => g.grupo === "total");
  if (total === undefined) return;
  const ate = d.pago_ate ?? "";
  const temPago = ate !== "" && total.pago !== null;
  if (d.ano === d.corte.ano) achar("apoio").textContent = `Assinados de ${periodoPorExtenso(d.corte)}.`;
  const grande = (rotulo: string, valor: string, nota: string): HTMLElement => h("div", {}, h("dt", {}, rotulo), h("dd", {}, valor, h("small", {}, nota)));
  const forte = (g: string, s: string): Filho => (g === "total" ? h("strong", {}, s) : s);
  const aviso = avisoDasObras(d);
  trocar(corpo,
    h("dl", { class: "numeros" },
      grande("Contratado", reais(total.contratado), `${contar(total.contratos, "contrato", "contratos")}, pelo valor na assinatura`),
      temPago && grande(`Pago até ${data(ate)}`, reais(total.pago ?? 0), `Nos mesmos contratos. ${numero(total.com_pagamento ?? 0)} têm pagamento encontrado`)),
    h("p", { class: "observacao", style: "margin-top:20px" },
      "O contratado é o valor na assinatura. Aditivos e prorrogações feitos depois também são pagos, e por isso o pago pode passar do contratado."),
    temPago && h("p", { class: "observacao" },
      "Contratos recentes ainda têm pagamentos por vir. Por isso, a parte já paga de um ano não serve para comparar com a de outro."),
    aviso !== "" && h("p", { class: "observacao" }, aviso),
    h("section", { class: "bloco-pagina", style: "padding-top:24px" },
      quadro(`Contratos assinados em ${d.ano}${temPago ? `, com o pago até ${data(ate)}` : ""}`, ["Tipo", "Contratado", ...(temPago ? ["Pago"] : [])],
        d.grupos.map((g) => [
          h("span", {}, forte(g.grupo, GRUPOS[g.grupo]), h("span", { class: "sub" }, contar(g.contratos, "contrato", "contratos"))),
          forte(g.grupo, reais(g.contratado)), ...(temPago ? [forte(g.grupo, reais(g.pago ?? 0))] : [])])),
      h("p", {}, link(`/contratos?ano=${d.ano}`, `Ver os contratos assinados em ${d.ano}`)),
      temPago && h("p", { class: "nota" }, link("/metodologia#pago", "De onde vem o pago"))),
    h("nav", { class: "bloco-pagina outros-anos", "aria-label": "Outros anos" }, h("h2", {}, "Outros anos"),
      h("p", {}, ...d.anos.map((a) => (a === d.ano ? h("strong", { "aria-current": "page" }, String(a)) : link(`/anos/${a}`, String(a)))))));
}

export function iniciar(): void {
  const estado = achar("estado");
  const abrir = async (): Promise<void> => {
    carregando(estado, 6);
    try {
      const d = await pedir<AnoResumo>(document.body.dataset.dados ?? "");
      limpar(estado);
      desenhar(d, achar("corpo"));
    } catch (e) {
      falha(estado, e, () => void abrir());
    }
  };
  void abrir();
}
