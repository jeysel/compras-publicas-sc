export class ErroAPI extends Error {
  readonly status: number;
  constructor(status: number) {
    super(`resposta ${status}`);
    this.status = status;
  }
}

export async function pedir<T>(caminho: string, sinal?: AbortSignal): Promise<T> {
  const r = await fetch(caminho, sinal ? { signal: sinal } : {});
  if (!r.ok) throw new ErroAPI(r.status);
  return (await r.json()) as T;
}

export const foiCancelado = (e: unknown): boolean => e instanceof DOMException && e.name === "AbortError";

/** Cada pedido novo cancela o anterior: a resposta velha nunca pisa na nova. */
export function umPorVez(): () => AbortSignal {
  let atual: AbortController | undefined;
  return () => {
    atual?.abort();
    atual = new AbortController();
    return atual.signal;
  };
}
