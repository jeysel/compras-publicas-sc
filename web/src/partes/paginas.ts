import { h } from "../dom.ts";
import { numero } from "../formato.ts";

export function paginar(onde: HTMLElement, pagina: number, porPagina: number, total: number, ir: (p: number) => void): void {
  const ultima = Math.min(Math.ceil(total / porPagina), 2000);
  onde.hidden = ultima <= 1;
  if (onde.hidden) return;
  const botao = (texto: string, p: number): HTMLElement =>
    h("button", { type: "button", class: "botao", disabled: p < 1 || p > ultima, click: () => ir(p) }, texto);
  onde.replaceChildren(botao("Anterior", pagina - 1), h("span", { class: "nota" }, `Página ${numero(pagina)} de ${numero(ultima)}`), botao("Próxima", pagina + 1));
}
