import { h, type Filho } from "../dom.ts";

export interface Coluna<T> {
  titulo: string;
  /** principal e valor ficam no celular; as outras colunas somem. */
  papel?: "principal" | "valor" | "valor-apoio" | "apoio";
  celula: (linha: T) => Filho | Filho[];
}

const classes = { principal: "principal", valor: "valor", "valor-apoio": "valor so-largo", apoio: "so-largo" } as const;

/** Lista que, no celular, vira linhas de duas alturas em vez de tabela cortada. */
export function lista<T>(legenda: string, colunas: Coluna<T>[], linhas: readonly T[]): HTMLElement {
  const classe = (c: Coluna<T>): string => classes[c.papel ?? "apoio"];
  return h("table", { class: "lista" },
    h("caption", {}, legenda),
    h("thead", {}, h("tr", {}, ...colunas.map((c) => h("th", { scope: "col", class: classe(c) }, c.titulo)))),
    h("tbody", {}, ...linhas.map((l) => h("tr", {}, ...colunas.map((c) => h("td", { class: classe(c) }, ...[c.celula(l)].flat()))))));
}

/** Tabela pequena de números, igual em qualquer tela. */
export function quadro(legenda: string, titulos: string[], linhas: Filho[][]): HTMLElement {
  return h("div", { class: "rolagem", tabindex: 0, role: "region", "aria-label": legenda },
    h("table", {},
      h("caption", {}, legenda),
      h("thead", {}, h("tr", {}, ...titulos.map((t, i) => h("th", { scope: "col", class: i > 0 ? "valor" : undefined }, t)))),
      h("tbody", {}, ...linhas.map((l) => h("tr", {}, ...l.map((c, i) => h("td", { class: i > 0 ? "valor" : undefined }, c)))))));
}

export const dadosEmTabela = (tabela: HTMLElement, titulo = "Ver os dados em tabela"): HTMLElement =>
  h("details", { class: "dados" }, h("summary", {}, titulo), tabela);
