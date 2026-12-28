import { h, link, type Filho } from "../dom.ts";
import { data, reais, reaisExatos } from "../formato.ts";
import type { Execucao, ExecucaoAno, Ficha, Pago } from "../tipos.ts";
import { quadro } from "./tabela.ts";

/** Mês e ano de uma data AAAA-MM-DD: 01/2018. */
const mesAno = (iso: string): string => data(iso).slice(3);

/** O ano dos dados em curso leva a data: "2026 (até 24/12)". */
export const rotuloDoAno = (ano: number, ate: string): string =>
  ate.startsWith(String(ano)) && !ate.endsWith("-12-31") ? `${ano} (até ${data(ate).slice(0, 5)})` : String(ano);

/** Rótulo, valor e nota do pago na ficha. Sem pagamento, não conclui que nada foi pago. */
export function pagoDaFicha(d: Pick<Ficha, "tipo"> & { execucao: Execucao }): { rotulo: string; valor: string; nota: string } {
  const e = d.execucao;
  const rotulo = e.completa ? `Pago até ${data(e.ate)}` : `Pago de ${mesAno(e.desde)} a ${data(e.ate)}`;
  if (e.pago === null) return { rotulo, valor: "Nenhum pagamento encontrado no período", nota: "" };
  const notas = [
    !e.completa && "O contrato é anterior aos dados: não é o total pago.",
    e.pago_por_outra_unidade !== 0 &&
      `Inclui ${reaisExatos(e.pago_por_outra_unidade)} pagos por outra unidade gestora${d.tipo === "obra" ? "" : ", que a ficha oficial não soma"}.`,
  ];
  return { rotulo, valor: reaisExatos(e.pago), nota: notas.filter(Boolean).join(" ") };
}

/**
 * Nota da diferença entre o valor na assinatura e o atualizado. "Saldo não usado" não cabe
 * quando o pago passa do valor atualizado: aí a ficha mostra só os números.
 */
export function notaDaDiferenca(d: Pick<Ficha, "diferenca" | "valor_atual" | "execucao">): string {
  const diferenca = d.diferenca ?? 0;
  if (diferenca > 0) return "Reúne prorrogações, reajustes e acréscimos.";
  if (diferenca === 0) return "";
  const pago = d.execucao?.pago ?? null;
  if (pago !== null && d.valor_atual !== null && pago > d.valor_atual) return "";
  return "Na maioria dos casos é saldo não usado no encerramento.";
}

/** Barras lado a lado: contorno para o empenhado, cheia para o pago. A cor é a do tipo. */
function barras(anos: readonly ExecucaoAno[], comEmpenhado: boolean, obra: boolean): HTMLElement {
  const maior = Math.max(...anos.flatMap((a) => [a.empenhado_no_ano ?? 0, a.pago_no_ano]), 1);
  const altura = (v: number): string => `height:${((Math.max(v, 0) / maior) * 180).toFixed(1)}px`;
  const barra = (classe: string, nome: string, a: ExecucaoAno, v: number | null): Filho =>
    h("i", { class: (v ?? 0) > 0 ? classe : "vazia", style: altura(v ?? 0), title: `${nome} em ${a.ano}: ${v === null ? "sem dados" : reaisExatos(v)}` });
  return h("div", { class: `execucao${obra ? " de-obra" : ""}` },
    h("div", { class: "legenda" },
      comEmpenhado && h("span", {}, h("i", { class: "empenhado", "aria-hidden": "true" }), "Empenhado no ano"),
      h("span", {}, h("i", { class: "pago", "aria-hidden": "true" }), "Pago no ano")),
    h("div", { role: "img", "aria-label": `Barras por ano, de ${anos[0]?.ano} a ${anos.at(-1)?.ano}. Os valores estão na tabela.` },
      h("p", { class: "teto" }, reaisExatos(maior)),
      h("div", { class: "barras" }, ...anos.map((a) => h("div", { class: "par" },
        comEmpenhado && barra("empenhado", "Empenhado", a, a.empenhado_no_ano),
        barra("pago", "Pago", a, a.pago_no_ano)))),
      h("div", { class: "anos" }, ...anos.map((a) => h("span", {}, h("span", { class: "sec" }, String(a.ano).slice(0, 2)), String(a.ano).slice(2))))));
}

/** Sem o R$: a legenda da tabela já diz "em reais", e cabe no celular. */
const valor = (v: number): string => reaisExatos(v).replace("R$\u00a0", "");

/** Pago por ano nos contratos da soma de uma empresa ou de um órgão (spec 058). */
export function secaoPago(p: Pago, limite: string): HTMLElement {
  const titulo = `Pago nesses contratos até ${data(p.ate)}`;
  return h("section", { class: "bloco-pagina" },
    h("h2", {}, `${titulo}: ${reais(p.total)}`),
    h("p", { class: "nota" }, `${limite} `, link("/metodologia#pago", "De onde vem o pago")),
    p.anos.length > 0 && quadro("Pago por ano, em reais, nos contratos que entram na soma desta página", ["Ano do pagamento", "Pago"], [
      ...p.anos.map((a) => [rotuloDoAno(a.ano, p.ate).replace("(até", "(incompleto, até"), valor(a.pago)]),
      [h("strong", {}, "Total pago"), h("strong", {}, valor(p.total))]]));
}

/** Tabela e gráfico por ano. Só o pago tem total, e só quando o período cobre o contrato. */
export function secaoExecucao(d: Pick<Ficha, "tipo"> & { execucao: Execucao }): Filho {
  const e = d.execucao;
  if (e.anos.length === 0) return null;
  const comEmpenhado = e.anos.some((a) => a.empenhado_no_ano !== null);
  const linhas: Filho[][] = e.anos.map((a) => [
    rotuloDoAno(a.ano, e.ate),
    ...(comEmpenhado ? [a.empenhado_no_ano === null ? "Sem dados" : valor(a.empenhado_no_ano)] : []),
    valor(a.pago_no_ano)]);
  if (e.completa && e.pago !== null) {
    linhas.push([h("strong", { class: "junto" }, "Total pago"), ...(comEmpenhado ? [""] : []), h("strong", {}, valor(e.pago))]);
  }
  return h("section", { class: "bloco-pagina" },
    h("h2", {}, comEmpenhado ? "Empenhado e pago por ano" : "Pago por ano"),
    comEmpenhado && h("p", { class: "nota" },
      "Empenhar é reservar o orçamento do ano. O que não foi usado pode ser empenhado de novo no ano seguinte, por isso os anos do empenhado não são somados. ",
      link("/metodologia#pago", "Entenda as etapas")),
    e.anos.length > 1 && barras(e.anos, comEmpenhado, d.tipo === "obra"),
    quadro(comEmpenhado ? "Empenhado no ano e pago no ano, em reais" : "Pago no ano, em reais",
      ["Ano", ...(comEmpenhado ? ["Empenhado no ano"] : []), "Pago no ano"], linhas));
}
