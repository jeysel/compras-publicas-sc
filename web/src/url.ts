// Filtros na URL, com o botão Voltar funcionando, e cancelamento de pedidos.

export type Estado = Record<string, string>;

export function montarBusca(estado: Estado, padrao: Estado = {}): string {
  const p = new URLSearchParams();
  for (const [k, v] of Object.entries(estado)) {
    if (v !== "" && v !== padrao[k]) p.set(k, v);
  }
  const s = p.toString();
  return s === "" ? "" : `?${s}`;
}

export function lerBusca(busca: string, chaves: readonly string[], padrao: Estado = {}): Estado {
  const p = new URLSearchParams(busca);
  return Object.fromEntries(chaves.map((k) => [k, p.get(k)?.trim() ?? padrao[k] ?? ""]));
}

export function gravarURL(busca: string, modo: "push" | "replace"): void {
  const nova = `${window.location.pathname}${busca}`;
  if (nova === `${window.location.pathname}${window.location.search}`) return;
  if (modo === "push") window.history.pushState(null, "", nova);
  else window.history.replaceState(null, "", nova);
}
