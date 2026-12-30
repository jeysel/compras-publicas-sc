// DOM mínimo para rodar as páginas nos testes, sem navegador nem dependência nova.
type No = Elemento | string;

export class Elemento {
  readonly tag: string;
  readonly attrs = new Map<string, string>();
  filhos: No[] = [];
  style = { cssText: "" };
  dataset: Record<string, string> = {};
  hidden = false;
  value = "";
  clientWidth = 700;
  clientHeight = 400;
  scrollWidth = 0;
  scrollHeight = 0;
  classList = { add: (): void => {}, remove: (): void => {}, toggle: (): void => {}, contains: (): boolean => false };

  constructor(tag: string) {
    this.tag = tag;
  }

  setAttribute(k: string, v: string): void { this.attrs.set(k, v); }
  toggleAttribute(): void {}
  addEventListener(): void {}
  append(...f: No[]): void { this.filhos.push(...f); }
  replaceChildren(...f: No[]): void { this.filhos = f; }
  get children(): Elemento[] { return this.filhos.filter((f): f is Elemento => f instanceof Elemento); }
  get childElementCount(): number { return this.children.length; }
  get textContent(): string { return this.filhos.map((f) => (typeof f === "string" ? f : f.textContent)).join(""); }
  set textContent(s: string) { this.filhos = [s]; }

  /** Tudo o que a pessoa lê ou ouve: o texto e os rótulos do leitor de tela. */
  lido(): string {
    const rotulo = this.attrs.get("aria-label");
    return [rotulo ?? "", ...this.filhos.map((f) => (typeof f === "string" ? f : f.lido()))].filter((s) => s !== "").join("\n");
  }

  todos(tag: string): Elemento[] {
    return this.children.flatMap((c) => [...(c.tag === tag ? [c] : []), ...c.todos(tag)]);
  }
}

export interface Pagina {
  el: (id: string) => Elemento;
  texto: () => string;
}

/** Prepara a página, responde aos pedidos com `respostas` (por começo do caminho) e roda `abrir`. */
export async function rodar(respostas: Record<string, unknown>, abrir: () => Promise<void> | void, busca = ""): Promise<Pagina> {
  const porId = new Map<string, Elemento>();
  const el = (id: string): Elemento => {
    if (!porId.has(id)) porId.set(id, new Elemento("div"));
    return porId.get(id)!;
  };
  const body = new Elemento("body");
  body.dataset.dados = "/dados";
  const location = { search: busca, pathname: "/", hash: "" };
  const janela = {
    location, history: { pushState: () => {}, replaceState: () => {} },
    matchMedia: () => ({ matches: false, addEventListener: () => {} }),
    addEventListener: () => {}, clearTimeout, setTimeout,
  };
  Object.assign(globalThis, {
    window: janela,
    document: { createElement: (t: string) => new Elemento(t), getElementById: el, body, addEventListener: () => {}, fonts: { ready: Promise.resolve() } },
    ResizeObserver: class { observe(): void {} },
    fetch: async (caminho: string) => {
      const chave = Object.keys(respostas).find((k) => caminho.startsWith(k));
      if (chave === undefined) throw new Error(`pedido sem resposta no teste: ${caminho}`);
      return { ok: true, json: async () => structuredClone(respostas[chave]) };
    },
  });
  await abrir();
  await new Promise((r) => setTimeout(r, 5));
  return { el, texto: () => [...porId.values()].map((e) => e.lido()).join("\n").replaceAll("\u00a0", " ") };
}
