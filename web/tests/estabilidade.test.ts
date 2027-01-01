// Spec 068: o que já está na tela fica no lugar, e a lista avisa quando espera.
import assert from "node:assert/strict";
import { test } from "node:test";
import { Elemento, rodar } from "./apoio/dom-falso.ts";

const corte = { ano: 2026, sigef: "2026-12-27", sicop: "2026-12-27", data: "2026-12-27", data_ano_anterior: "", texto: "" };
const periodo = { contratos: 8, valor: 300, contratos_anterior: 5, valor_anterior: 200 };
const resumo = (valor_prazo_longo: number) => ({
  corte, total: periodo, obras: periodo, mediana: 0, faixas: [], grandes: [], destaques: [], orgaos: [], valor_prazo_longo,
  anos: [{ ano: 2026, bens_e_servicos: 100, obras: 50, contratos: 3, incompleto: true }],
});

/** Abre a inicial com #prazo-longo dentro da caixa que guarda as linhas, como no modelo HTML. */
async function inicial(respostas: Record<string, unknown>): Promise<{ caixa: Elemento; estado: Elemento }> {
  await rodar({}, () => {});
  const { iniciar } = await import("../src/paginas/inicio.ts");
  const caixa = new Elemento("p");
  const p = await rodar(respostas, () => {
    caixa.append(document.getElementById("prazo-longo") as unknown as Elemento);
    iniciar();
  });
  return { caixa, estado: p.el("estado") };
}

test("inicial: a caixa do prazo longo só ocupa espaço quando há texto", async () => {
  const com = await inicial({ "/api/v1/home/resumo": resumo(200e6) });
  assert.equal(com.caixa.hidden, false);
  assert.notEqual(com.caixa.textContent, "");
  assert.equal((await inicial({ "/api/v1/home/resumo": resumo(0) })).caixa.hidden, true);
});

test("inicial: com a API em erro, a caixa do prazo longo fica escondida e o aviso aparece", async () => {
  const { caixa, estado } = await inicial({});
  assert.equal(caixa.hidden, true);
  assert.match(estado.lido(), /Não foi possível carregar os dados agora\.[\s\S]*Tentar de novo/);
  assert.doesNotMatch(estado.lido(), /Carregando/);
});

const listas: [string, () => Promise<() => void>][] = [
  ["órgãos", async () => (await import("../src/paginas/listas.ts")).orgaos],
  ["fornecedores", async () => (await import("../src/paginas/listas.ts")).fornecedores],
  ["ramos", async () => (await import("../src/paginas/ramos.ts")).listaRamos],
  ["contratos", async () => (await import("../src/paginas/contratos.ts")).iniciar],
];
const espera = (): Promise<void> => new Promise((r) => setTimeout(r, 5));
const vazia = {
  corte, ano: 2026, anos: [2026], itens: [], pagina: 1, por_pagina: 50, registros: 0, contratos: 0, sem_contratos_recentes: 0, empresas: 0,
  dez_maiores: 0, total: { registros: 0, contratos: 0, fora_da_soma: 0, valor: 0, diferenca: 0 },
};

for (const [nome, carregar] of listas) {
  test(`${nome}: aria-busy acompanha a espera, e um pedido cancelado não o retira`, async () => {
    await rodar({}, () => {});
    const abrir = await carregar();
    const pendentes: { responder: (corpo: unknown) => void; falhar: (e: unknown) => void }[] = [];
    const p = await rodar({}, () => {
      globalThis.fetch = ((caminho: string) => caminho.endsWith("/filtros")
        ? Promise.reject(new Error("fora deste teste"))
        : new Promise((ok, falhar) => {
          pendentes.push({ responder: (corpo) => ok({ ok: true, json: async () => corpo } as Response), falhar });
        })) as typeof fetch;
      abrir();
    });
    const lista = p.el("lista");
    const ocupada = (): unknown[] => [lista.attrs.get("aria-busy"), lista.classList.contains("carregando")];
    assert.deepEqual(ocupada(), ["true", true]);

    p.el("ano").disparar("change");
    assert.equal(pendentes.length, 2);
    pendentes[0]!.falhar(new DOMException("cancelado", "AbortError"));
    await espera();
    assert.deepEqual(ocupada(), ["true", true], "o pedido novo ainda não respondeu");

    pendentes[1]!.responder(vazia);
    await espera();
    assert.deepEqual(ocupada(), [undefined, false]);
    assert.doesNotMatch(p.el("estado").lido(), /Carregando|Não foi possível/, "a lista vazia não é erro");

    p.el("ano").disparar("change");
    assert.deepEqual(ocupada(), ["true", true]);
    pendentes[2]!.falhar(new TypeError("sem rede"));
    await espera();
    assert.deepEqual(ocupada(), [undefined, false]);
    assert.match(p.el("estado").lido(), /Não foi possível carregar os dados agora\./);
    assert.doesNotMatch(p.el("estado").lido(), /Carregando/);
  });
}
