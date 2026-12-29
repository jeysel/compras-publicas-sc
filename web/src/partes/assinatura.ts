import { h, link, type Filho } from "../dom.ts";
import { data, reaisExatos } from "../formato.ts";
import { publicadoComAlteracoes } from "../frases.ts";
import type { AlteracoesAno, AlteracoesFicha, ContaAssinatura, Ficha } from "../tipos.ts";
import { dadosEmTabela, quadro } from "./tabela.ts";

/** A linha do meio da conta, com o sinal certo quando as reduções passam dos aumentos. */
export function linhaDasAlteracoes(c: Pick<ContaAssinatura, "soma_das_alteracoes">): [rotulo: string, valor: string] {
  const v = c.soma_das_alteracoes;
  return v < 0
    ? ["Mais as reduções feitas depois da assinatura", `+\u00a0${reaisExatos(-v)}`]
    : ["Menos as alterações feitas depois da assinatura", `−\u00a0${reaisExatos(v)}`];
}

/** Valor com sinal e sem o R$, para a tabela em reais. */
const comSinalExato = (v: number): string => `${v > 0 ? "+" : v < 0 ? "−" : ""}${v === 0 ? "" : "\u00a0"}${reaisExatos(Math.abs(v)).replace("R$\u00a0", "")}`;

const datas = new Intl.ListFormat("pt-BR");

/** Ano, datas das alterações de prazo e soma das de valor, com o total no fim. */
export function linhasDasAlteracoes(c: Pick<ContaAssinatura, "soma_das_alteracoes" | "alteracoes_por_ano">): string[][] {
  return [
    ...c.alteracoes_por_ano.map((a: AlteracoesAno) => [String(a.ano),
      a.datas_das_alteracoes_de_prazo.length === 0 ? "nenhuma" : datas.format(a.datas_das_alteracoes_de_prazo.map((d) => data(d).slice(0, 5))),
      comSinalExato(a.valor)]),
    ["Total", "", comSinalExato(c.soma_das_alteracoes)],
  ];
}

function tabelaAlteracoesPorAno(c: Pick<ContaAssinatura, "soma_das_alteracoes" | "alteracoes_por_ano">): HTMLElement {
  const tabela = quadro("Em reais, pela data de cada alteração na ficha oficial. O sinal + aumenta o valor do contrato, e o − reduz.",
    ["Ano", "Alterações de prazo", "Alterações de valor"], linhasDasAlteracoes(c));
  tabela.classList.add("alteracoes-ano");
  return tabela;
}

function listaAlteracoes(c: Pick<ContaAssinatura, "alteracoes">): Filho {
  return c.alteracoes.length > 0 && dadosEmTabela(quadro("Alterações da ficha oficial, em reais. As de prazo podem não mudar o valor.", ["Data", "Tipo", "Valor"],
    c.alteracoes.map((a) => [data(a.data), a.tipo, reaisExatos(a.valor).replace("R$\u00a0", "")])), "Ver as alterações");
}

/** À vista, sem clicar, só quando as alterações são de mais de um ano (spec 059). */
function alteracoesPorAno(c: ContaAssinatura): Filho {
  if (c.alteracoes_por_ano.length < 2) return null;
  return h("div", {}, h("h3", {}, "Alterações por ano"), tabelaAlteracoesPorAno(c));
}

/** Alterações da ficha oficial em contrato cujo original publicado já estava certo (spec 060). */
function secaoAlteracoesDaFicha(a: AlteracoesFicha): Filho {
  if (a.alteracoes_por_ano.length === 0) return null;
  return h("section", { class: "bloco-pagina conta" },
    h("h2", {}, "Alterações por ano"),
    h("p", {}, "Alterações registradas na ficha oficial depois da assinatura. Somadas ao valor na assinatura, dão o valor atualizado."),
    h("p", { class: "nota" }, `${a.fonte}, em ${data(a.data)}. `, link("/metodologia#por-ano", "Como conferimos")),
    tabelaAlteracoesPorAno(a),
    listaAlteracoes(a));
}

/** A conta que leva do valor atualizado ao da assinatura, à vista, sem clicar (spec 058),
 * ou só as alterações por ano quando o original publicado já estava certo (spec 060). */
export function comoChegamos(d: Ficha): Filho {
  const c = d.conta_da_assinatura;
  if (c === undefined || d.leitura === undefined) {
    return d.alteracoes_da_ficha === undefined ? null : secaoAlteracoesDaFicha(d.alteracoes_da_ficha);
  }
  const [rotulo, mudancas] = linhaDasAlteracoes(c);
  const linha = (nome: string, v: string): HTMLElement => h("tr", {}, h("th", { scope: "row" }, nome), h("td", { class: "valor" }, v));
  return h("section", { class: "bloco-pagina conta" },
    h("h2", {}, "Como chegamos ao valor na assinatura"),
    h("table", {}, h("tbody", {},
      linha("Valor atualizado", reaisExatos(c.valor_atualizado)),
      linha(rotulo, mudancas),
      linha("Valor na assinatura", reaisExatos(c.valor_na_assinatura)))),
    h("p", {}, publicadoComAlteracoes(d)),
    h("p", { class: "nota" }, `${d.leitura.fonte}, em ${data(d.leitura.data)}. `, link("/metodologia#assinatura", "Como conferimos")),
    alteracoesPorAno(c),
    listaAlteracoes(c));
}
