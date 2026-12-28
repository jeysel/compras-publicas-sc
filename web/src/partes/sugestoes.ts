import { pedir, umPorVez } from "../api.ts";
import { h, type Filho } from "../dom.ts";
import type { Busca } from "../tipos.ts";

const ESPERA = 220;

/** Sugestões da busca do início. Sem elas, Enter leva à lista de contratos. */
export function sugerir(form: HTMLElement, campo: HTMLInputElement, caixa: HTMLElement): void {
  const sinal = umPorVez();
  let relogio: number | undefined;
  const fechar = (): void => {
    caixa.hidden = true;
  };

  const grupo = (titulo: string, itens: Busca["orgaos"]): Filho[] =>
    itens.length === 0 ? [] : [h("h3", {}, titulo), ...itens.map((i) => h("a", { href: i.href }, i.titulo, h("span", {}, i.apoio)))];

  const buscar = async (): Promise<void> => {
    const q = campo.value.trim();
    const s = sinal();
    if (q.length < 2) return fechar();
    try {
      const r = await pedir<Busca>(`/api/v1/busca?q=${encodeURIComponent(q)}`, s);
      const itens = [...grupo("Órgãos", r.orgaos), ...grupo("Empresas", r.fornecedores), ...grupo("Contratos", r.contratos)];
      caixa.replaceChildren(...(itens.length === 0
        ? [h("p", { role: "status" }, "Nada encontrado com esse texto.")]
        : [...itens, h("a", { href: `/contratos?q=${encodeURIComponent(q)}` }, "Ver todos os contratos com esse texto")]) as Node[]);
      caixa.hidden = false;
    } catch {
      fechar(); // a busca completa, com Enter, continua funcionando
    }
  };

  campo.addEventListener("input", () => {
    window.clearTimeout(relogio);
    relogio = window.setTimeout(() => void buscar(), ESPERA);
  });
  form.addEventListener("keydown", (e) => {
    if (e.key === "Escape") {
      fechar();
      campo.focus();
      return;
    }
    if (e.key !== "ArrowDown" && e.key !== "ArrowUp") return;
    const alvos = [campo, ...caixa.querySelectorAll("a")];
    const i = alvos.indexOf(document.activeElement as HTMLAnchorElement);
    if (caixa.hidden || i < 0) return;
    e.preventDefault();
    alvos[Math.min(Math.max(i + (e.key === "ArrowDown" ? 1 : -1), 0), alvos.length - 1)]?.focus();
  });
  document.addEventListener("click", (e) => {
    if (!form.contains(e.target as Node)) fechar();
  });
  form.addEventListener("focusout", (e) => {
    if (e.relatedTarget instanceof Node && !form.contains(e.relatedTarget)) fechar();
  });
}
