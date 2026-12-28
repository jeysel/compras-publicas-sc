import { h, link, type Filho } from "../dom.ts";
import { data, reaisExatos } from "../formato.ts";
import { publicadoComAlteracoes } from "../frases.ts";
import type { ContaAssinatura, Ficha } from "../tipos.ts";
import { dadosEmTabela, quadro } from "./tabela.ts";

/** A linha do meio da conta, com o sinal certo quando as reduções passam dos aumentos. */
export function linhaDasAlteracoes(c: Pick<ContaAssinatura, "soma_das_alteracoes">): [rotulo: string, valor: string] {
  const v = c.soma_das_alteracoes;
  return v < 0
    ? ["Mais as reduções feitas depois da assinatura", `+\u00a0${reaisExatos(-v)}`]
    : ["Menos as alterações feitas depois da assinatura", `−\u00a0${reaisExatos(v)}`];
}

/** A conta que leva do valor atualizado ao da assinatura, à vista, sem clicar (spec 058). */
export function comoChegamos(d: Ficha): Filho {
  const c = d.conta_da_assinatura;
  if (c === undefined || d.leitura === undefined) return null;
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
    c.alteracoes.length > 0 && dadosEmTabela(quadro("Alterações da ficha oficial, em reais. As de prazo podem não mudar o valor.", ["Data", "Tipo", "Valor"],
      c.alteracoes.map((a) => [data(a.data), a.tipo, reaisExatos(a.valor).replace("R$\u00a0", "")])), "Ver as alterações"));
}
