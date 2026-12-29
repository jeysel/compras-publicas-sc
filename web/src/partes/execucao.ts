import { h, link, type Filho } from "../dom.ts";
import { data, reaisExatos } from "../formato.ts";
import type { Execucao, ExecucaoAno, Ficha } from "../tipos.ts";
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

export interface LinhaExecucaoTabela {
  ano: number;
  rotulo: string;
  empenhado?: string;
  pago: string;
  parcela?: string;
}

/** Monta as linhas da tabela de execução combinando empenhado/pago com a parcela estimada pelo prazo (spec 065). */
export function montarLinhasExecucao(
  e: Pick<Execucao, "ate" | "anos">,
  parcelas: readonly { ano: number; parcela: number }[],
): { comEmpenhado: boolean; temParcelas: boolean; linhas: LinhaExecucaoTabela[] } {
  const temParcelas = parcelas.length > 0;
  const comEmpenhado = e.anos.length === 0 ? temParcelas : e.anos.some((a) => a.empenhado_no_ano !== null);
  const porAnoExec = new Map(e.anos.map((a) => [a.ano, a]));
  const porAnoParc = new Map(parcelas.map((p) => [p.ano, p.parcela]));
  const anosSet = new Set<number>([...porAnoExec.keys(), ...porAnoParc.keys()]);
  const anos = [...anosSet].sort((a, b) => a - b);
  const anoAte = Number(e.ate.slice(0, 4));
  const linhas: LinhaExecucaoTabela[] = anos.map((ano) => {
    const ex = porAnoExec.get(ano);
    const par = porAnoParc.get(ano);
    const futuro = anoAte > 0 && ano > anoAte;
    const linha: LinhaExecucaoTabela = {
      ano,
      rotulo: rotuloDoAno(ano, e.ate),
      pago: futuro || ex === undefined ? "–" : valor(ex.pago_no_ano),
    };
    if (comEmpenhado) {
      linha.empenhado = futuro || ex === undefined ? "–" : ex.empenhado_no_ano === null ? "Sem dados" : valor(ex.empenhado_no_ano);
    }
    if (temParcelas) {
      linha.parcela = par === undefined ? "–" : valor(par);
    }
    return linha;
  });
  return { comEmpenhado, temParcelas, linhas };
}

export const TEXTO_PARCELA = "O valor na assinatura dividido igualmente pelos dias do prazo. É uma conta do site: o Estado não publica essa divisão, e o pagamento pode seguir outro ritmo.";
export const TEXTO_PRAZO_ACIMA_LIMITE = "O prazo publicado passa de 10 anos. Não dividimos o valor, porque ele pode cobrir só parte desse prazo.";

/** Tabela e gráfico por ano. Só o pago tem total, e só quando o período cobre o contrato. */
export function secaoExecucao(d: Pick<Ficha, "tipo" | "parcelas_por_ano" | "prazo_acima_limite"> & { execucao: Execucao }): Filho {
  const e = d.execucao;
  const parcelas = d.prazo_acima_limite ? [] : (d.parcelas_por_ano ?? []);
  if (e.anos.length === 0 && parcelas.length === 0) {
    if (!d.prazo_acima_limite) return null;
    return h("section", { class: "bloco-pagina" },
      h("h2", {}, "Empenhado e pago por ano"),
      h("p", { class: "nota" }, TEXTO_PRAZO_ACIMA_LIMITE));
  }
  const { comEmpenhado, temParcelas, linhas: dados } = montarLinhasExecucao(e, parcelas);
  const linhas: Filho[][] = dados.map((l) => [
    l.rotulo,
    ...(comEmpenhado ? [l.empenhado ?? "–"] : []),
    l.pago,
    ...(temParcelas ? [l.parcela ?? "–"] : [])]);
  if (e.completa && e.pago !== null) {
    linhas.push([
      h("strong", { class: "junto" }, "Total pago"),
      ...(comEmpenhado ? [""] : []),
      h("strong", {}, valor(e.pago)),
      ...(temParcelas ? [""] : []),
    ]);
  }
  const legenda = temParcelas
    ? (comEmpenhado ? "Empenhado no ano, pago no ano e parcela estimada pelo prazo, em reais" : "Pago no ano e parcela estimada pelo prazo, em reais")
    : (comEmpenhado ? "Empenhado no ano e pago no ano, em reais" : "Pago no ano, em reais");
  const titulos = [
    "Ano",
    ...(comEmpenhado ? ["Empenhado no ano"] : []),
    "Pago no ano",
    ...(temParcelas ? ["Parcela estimada pelo prazo"] : []),
  ];
  return h("section", { class: "bloco-pagina" },
    h("h2", {}, comEmpenhado ? "Empenhado e pago por ano" : "Pago por ano"),
    comEmpenhado && h("p", { class: "nota" },
      "Empenhar é reservar o orçamento do ano. O que não foi usado pode ser empenhado de novo no ano seguinte, por isso os anos do empenhado não são somados. ",
      link("/metodologia#pago", "Entenda as etapas")),
    e.anos.length > 1 && barras(e.anos, comEmpenhado, d.tipo === "obra"),
    quadro(legenda, titulos, linhas),
    temParcelas && h("p", { class: "nota" }, `${TEXTO_PARCELA} `, link("/metodologia#parcelas", "Como calculamos")),
    d.prazo_acima_limite && h("p", { class: "nota" }, TEXTO_PRAZO_ACIMA_LIMITE));
}
