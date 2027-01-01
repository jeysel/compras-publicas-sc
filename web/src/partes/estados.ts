import { ErroAPI, foiCancelado } from "../api.ts";
import { h } from "../dom.ts";

export function vazio(onde: HTMLElement, texto: string): void {
  onde.replaceChildren(h("p", { class: "aviso" }, texto));
}

export function falha(onde: HTMLElement, e: unknown, tentar: () => void): void {
  if (foiCancelado(e)) return;
  const texto = e instanceof ErroAPI && e.status === 422
    ? "Um dos filtros não é válido. Limpe os filtros e tente de novo."
    : "Não foi possível carregar os dados agora.";
  onde.replaceChildren(
    h("div", { class: "aviso", role: "alert" }, h("span", {}, texto), h("button", { type: "button", class: "botao", click: tentar }, "Tentar de novo")),
  );
}

export function carregando(onde: HTMLElement, linhas = 5): void {
  onde.replaceChildren(
    h("div", { "aria-busy": "true", role: "status", "aria-label": "Carregando" },
      ...Array.from({ length: linhas }, (_, i) => h("div", { class: "esqueleto", style: `width:${i % 3 === 2 ? 70 : 100}%` }))),
  );
}

/** Esmaece a lista enquanto a resposta nova não chega, e avisa o leitor de tela. */
export function ocupar(onde: HTMLElement, sim: boolean): void {
  onde.classList.toggle("carregando", sim);
  if (sim) onde.setAttribute("aria-busy", "true");
  else onde.removeAttribute("aria-busy");
}

export const limpar = (onde: HTMLElement): void => onde.replaceChildren();
