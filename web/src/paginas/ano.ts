// Contratos assinados em um ano: contratado e pago, sempre dos mesmos contratos.
import { pedir } from "../api.ts";
import { achar, h, link, trocar, type Filho } from "../dom.ts";
import { contar, data, diaMes, numero, reais } from "../formato.ts";
import { avisoDasObras, avisoSistemaFaltando, comparacao, CONTA_DO_SITE, periodoPorExtenso, rumo, semPrazo } from "../frases.ts";
import { carregando, falha, limpar } from "../partes/estados.ts";
import { secaoFormas } from "../partes/formas.ts";
import { quadro } from "../partes/tabela.ts";
import type { AnoResumo, Periodo } from "../tipos.ts";

const GRUPOS = { bens_e_servicos: "Bens e serviços", obras: "Obras", total: "Total" } as const;

/** Total, bens e serviços e equivalente a 12 meses, ao lado do ano anterior (spec 058). */
function secaoComparacao(d: AnoResumo): Filho {
  const c = d.comparacao;
  if (c === undefined) return null;
  const b = c.bens_e_servicos;
  const parcial = d.ano === d.corte.ano;
  const comAnterior = c.total_anterior > 0;
  const linha = (nome: string, agora: number, antes: number): Filho[] => {
    const p: Periodo = { contratos: 0, contratos_anterior: 0, valor: agora, valor_anterior: antes };
    return [h("span", {}, nome, rumo(p) !== "sem-base" && h("span", { class: "sub" }, comparacao(p, d.ano))), reais(agora), ...(comAnterior ? [reais(antes)] : [])];
  };
  const duasDatas = d.corte.sigef !== "" && d.corte.sicop !== "" && d.corte.sigef !== d.corte.sicop;
  const legenda = parcial && comAnterior
    ? (duasDatas ? `No mesmo período de cada sistema (${periodoPorExtenso(d.corte)})` : `De 1º de janeiro a ${diaMes(d.corte.data)} de cada ano`)
    : "Valor na assinatura";
  return h("section", { class: "bloco-pagina" },
    h("h2", {}, comAnterior ? `Assinado em ${d.ano} e em ${d.ano - 1}` : `Assinado em ${d.ano}`),
    h("p", { class: "nota" }, `Um contrato assinado por 5 anos tem valor para 5 anos. O equivalente a 12 meses permite comparar contratos de prazos diferentes. ${CONTA_DO_SITE} `,
      link("/metodologia#equivalente", "Como calculamos")),
    quadro(legenda, ["Valor", String(d.ano), ...(comAnterior ? [String(d.ano - 1)] : [])], [
      linha("Total assinado", c.total, c.total_anterior),
      linha("Bens e serviços, sem o ramo de obras", b.valor_na_assinatura, c.bens_e_servicos_anterior),
      linha("Os mesmos, no equivalente a 12 meses", b.equivalente_12_meses, c.equivalente_12_meses_anterior)]),
    semPrazo(b) !== "" && h("p", { class: "nota" }, `Em ${d.ano}, ${semPrazo(b)}`));
}

/** Para quais anos vale o valor de bens e serviços assinado no ano (spec 065). */
function secaoDistribuicao(d: AnoResumo): Filho {
  const dist = d.distribuicao_prazo;
  if (dist === undefined || (dist.linhas.length === 0 && dist.contratos_sem_divisao === 0)) return null;
  const motivos = dist.sem_divisao
    .map((m) => `${contar(m.contratos, "contrato", "contratos")} (${reais(m.valor)}) por ${m.motivo}`)
    .join("; ");
  return h("section", { class: "bloco-pagina" },
    h("h2", {}, `Para quais anos vale o que foi assinado em ${d.ano}`),
    dist.total_dividido > 0 && h("p", {},
      `Dos ${reais(dist.total_dividido)} em bens e serviços assinados em ${d.ano}, ${reais(dist.valor_anos_seguintes)} valem para ${d.ano + 1} em diante.`),
    dist.linhas.length > 0 && quadro(
      `Distribuição pelo prazo na assinatura dos contratos de bens e serviços assinados em ${d.ano}`,
      ["Ano", "Valor", "Contratos"],
      dist.linhas.map((l) => [l.rotulo, reais(l.valor), numero(l.contratos)])),
    dist.contratos_sem_divisao > 0 && h("p", { class: "nota" },
      `Ficaram de fora da divisão ${contar(dist.contratos_sem_divisao, "contrato", "contratos")} de bens e serviços (${reais(dist.total_sem_divisao)}): ${motivos}.`),
    h("p", { class: "nota" },
      "Estimativa pelo prazo na assinatura. Não desconta contratos encerrados antes do prazo nem inclui prorrogações. Não é previsão de gasto. Obras ficam fora. ",
      link("/metodologia#parcelas", "Como calculamos")));
}

function desenhar(d: AnoResumo, corpo: HTMLElement): void {
  const total = d.grupos.find((g) => g.grupo === "total");
  if (total === undefined) return;
  const ate = d.pago_ate ?? "";
  const temPago = ate !== "" && total.pago !== null;
  if (d.ano === d.corte.ano) achar("apoio").textContent = `Assinados de ${periodoPorExtenso(d.corte)}.`;
  const grande = (rotulo: string, valor: string, nota: string): HTMLElement => h("div", {}, h("dt", {}, rotulo), h("dd", {}, valor, h("small", {}, nota)));
  const forte = (g: string, s: string): Filho => (g === "total" ? h("strong", {}, s) : s);
  const aviso = avisoDasObras(d);
  const avisoSistema = avisoSistemaFaltando(d.corte, d.ano);
  trocar(corpo,
    avisoSistema !== "" && h("p", { class: "observacao" }, avisoSistema),
    h("dl", { class: "numeros" },
      grande("Contratado", reais(total.contratado), `${contar(total.contratos, "contrato", "contratos")}, pelo valor na assinatura`),
      temPago && grande(`Pago até ${data(ate)}`, reais(total.pago ?? 0), `Nos mesmos contratos. ${numero(total.com_pagamento ?? 0)} têm pagamento encontrado`),
      d.comparacao && grande("Equivalente a 12 meses", reais(d.comparacao.bens_e_servicos.equivalente_12_meses), "Só bens e serviços. É uma conta do site, explicada abaixo")),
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
    secaoComparacao(d),
    secaoDistribuicao(d),
    secaoFormas(d.formas_contratacao, { ano: String(d.ano) }, `Forma de contratação dos contratos assinados em ${d.ano}`),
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
