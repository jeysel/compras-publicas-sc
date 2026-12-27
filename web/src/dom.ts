export type Filho = Node | string | null | undefined | false;
type Atributos = Record<string, string | number | boolean | undefined | ((e: Event) => void)>;

/** Cria um elemento. Texto entra sempre como texto, nunca como HTML. */
export function h<K extends keyof HTMLElementTagNameMap>(tag: K, attrs: Atributos = {}, ...filhos: Filho[]): HTMLElementTagNameMap[K] {
  const el = document.createElement(tag);
  for (const [k, v] of Object.entries(attrs)) {
    if (v === undefined || v === false) continue;
    if (typeof v === "function") el.addEventListener(k, v);
    else if (k === "style") el.style.cssText = String(v);
    else el.setAttribute(k, v === true ? "" : String(v));
  }
  el.append(...filhos.filter((f): f is Node | string => f !== null && f !== undefined && f !== false && f !== ""));
  return el;
}

export function achar<T extends HTMLElement = HTMLElement>(id: string): T {
  const el = document.getElementById(id);
  if (el === null) throw new Error(`falta o elemento #${id}`);
  return el as T;
}

export const link = (href: string, texto: string, classe?: string): HTMLAnchorElement => h("a", { href, class: classe }, texto);

/** Troca o conteúdo de um elemento, pulando o que não existe. */
export function trocar(el: HTMLElement, ...filhos: Filho[]): void {
  el.replaceChildren(...filhos.filter((f): f is Node | string => f !== null && f !== undefined && f !== false && f !== ""));
}
