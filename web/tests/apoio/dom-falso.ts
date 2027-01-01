// DOM mínimo para rodar as páginas nos testes, sem navegador nem dependência nova.
type No = Elemento | string;
type Ouvinte = (e: Record<string, unknown>) => void;

export class Elemento {
  readonly tag: string;
  readonly attrs = new Map<string, string>();
  filhos: No[] = [];
  pai: Elemento | undefined;
  readonly ouvintes: [string, Ouvinte][] = [];
  style = { cssText: "" };
  dataset: Record<string, string> = {};
  hidden = false;
  value = "";
  id = "";
  clientWidth = 700;
  scrollWidth = 0;
  scrollHeight = 0;
  /** As classes moram no atributo, como no navegador. */
  classList = {
    add: (c: string): void => this.classList.toggle(c, true),
    remove: (c: string): void => this.classList.toggle(c, false),
    toggle: (c: string, sim = !this.classList.contains(c)): void => {
      const outras = (this.attrs.get("class") ?? "").split(" ").filter((x) => x !== "" && x !== c);
      this.attrs.set("class", [...outras, ...(sim ? [c] : [])].join(" "));
    },
    contains: (c: string): boolean => (this.attrs.get("class") ?? "").split(" ").includes(c),
  };

  constructor(tag: string) {
    this.tag = tag;
  }

  /** Com altura em % no estilo, como no mapa, é a parte da altura do pai. */
  get clientHeight(): number {
    const parte = /height:([\d.]+)%/.exec(this.style.cssText)?.[1];
    return parte !== undefined && this.pai ? Math.round((this.pai.clientHeight * Number(parte)) / 100) : 400;
  }
  get parentElement(): Elemento | null { return this.pai ?? null; }

  setAttribute(k: string, v: string): void { this.attrs.set(k, v); }
  toggleAttribute(k: string, sim: boolean): void { if (sim) this.attrs.set(k, ""); else this.attrs.delete(k); }
  removeAttribute(k: string): void { this.attrs.delete(k); }
  addEventListener(tipo: string, f: Ouvinte): void { this.ouvintes.push([tipo, f]); }
  querySelector(): null { return null; }
  focus(): void { (globalThis.document as unknown as { activeElement: Elemento }).activeElement = this; }
  before(...f: No[]): void { this.mover(f, 0); }
  after(...f: No[]): void { this.mover(f, 1); }

  private mover(f: No[], depois: 0 | 1): void {
    const pai = this.pai;
    if (pai === undefined) throw new Error("elemento sem pai");
    pai.replaceChildren(...pai.filhos.filter((x) => !f.includes(x)).flatMap((x) => (x === this ? (depois ? [x, ...f] : [...f, x]) : [x])));
  }

  /** Avisa quem escuta, como o navegador faria. */
  disparar(tipo: string, dados: Record<string, unknown> = {}): void {
    for (const [t, f] of this.ouvintes) if (t === tipo) f({ preventDefault: () => {}, currentTarget: this, ...dados });
  }

  append(...f: No[]): void { this.filhos.push(...this.adotar(f)); }
  replaceChildren(...f: No[]): void { this.filhos = this.adotar(f); }
  private adotar(f: No[]): No[] {
    for (const x of f) if (x instanceof Elemento) x.pai = this;
    return f;
  }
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
  /** O que a página pediu, na ordem. */
  pedidos: string[];
}

/** Prepara a página, responde aos pedidos com `respostas` (por começo do caminho) e roda `abrir`. */
export async function rodar(respostas: Record<string, unknown>, abrir: () => Promise<void> | void, busca = ""): Promise<Pagina> {
  const porId = new Map<string, Elemento>();
  const el = (id: string): Elemento => {
    if (!porId.has(id)) porId.set(id, Object.assign(new Elemento("div"), { id }));
    return porId.get(id)!;
  };
  const pedidos: string[] = [];
  const documento = new Elemento("html");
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
    document: { createElement: (t: string) => new Elemento(t), getElementById: el, body, activeElement: body, fonts: { ready: Promise.resolve() },
      addEventListener: (t: string, f: Ouvinte) => documento.addEventListener(t, f), disparar: (t: string, d: Record<string, unknown>) => documento.disparar(t, d) },
    ResizeObserver: class { observe(): void {} },
    fetch: async (caminho: string) => {
      pedidos.push(caminho);
      const chave = Object.keys(respostas).find((k) => caminho.startsWith(k));
      if (chave === undefined) throw new Error(`pedido sem resposta no teste: ${caminho}`);
      return { ok: true, json: async () => structuredClone(respostas[chave]) };
    },
  });
  await abrir();
  await new Promise((r) => setTimeout(r, 5));
  return { el, pedidos, texto: () => [...porId.values()].map((e) => e.lido()).join("\n").replaceAll("\u00a0", " ") };
}
