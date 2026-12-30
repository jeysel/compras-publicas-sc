// Spec 066: filtros ativos, faixa de valor, mapa e avisos.
import assert from "node:assert/strict";
import { test } from "node:test";
import { filtrosAtivos } from "../src/paginas/contratos.ts";
import { type Elemento, rodar, type Pagina } from "./apoio/dom-falso.ts";

const corte = { ano: 2026, sigef: "2026-12-30", sicop: "2026-12-06", data: "2026-12-06", data_ano_anterior: "", texto: "" };
const opcoes = {
  ramos: [{ valor: "alimentacao", nome: "Alimentação" }],
  orgaos: [{ valor: "saude", nome: "Secretaria da Saúde" }],
  formas: [{ valor: "pregao", nome: "Pregão" }],
  anos: [2026, 2025],
};
const listaVazia = {
  corte, pagina: 1, por_pagina: 50, itens: [], empresa: "Setep Construções S.A.",
  total: { registros: 0, contratos: 0, fora_da_soma: 0, valor: 0, diferenca: 0 },
};
const espera = (): Promise<void> => new Promise((r) => setTimeout(r, 5));

async function abrirLista(busca: string, lista: unknown = listaVazia): Promise<Pagina> {
  return rodar({ "/api/v1/contratos/filtros": opcoes, "/api/v1/contratos": lista }, async () => {
    (await import("../src/paginas/contratos.ts")).iniciar();
  }, busca);
}
const botoes = (p: Pagina): Elemento[] => p.el("ativos").todos("button");
const nomes = (p: Pagina): string[] => botoes(p).map((b) => b.attrs.get("aria-label") ?? "");
const ativo = (): unknown => (globalThis.document as unknown as { activeElement: unknown }).activeElement;
const ultimo = (p: Pagina): string => p.pedidos.at(-1) ?? "";

test("cada filtro que muda a lista vira um item com o nome que a pessoa conhece", () => {
  const estado = {
    aba: "fora-da-soma", q: "uniforme escolar", motivo: "teste", ramo: "alimentacao", orgao: "saude", ano: "2026", forma: "pregao",
    tipo: "autorizacao", fornecedor: "83665141", prazo: "6", ordenar: "maior", pagina: "2",
  };
  const empresas = new Map([["83665141", "Setep Construções S.A."]]);
  assert.deepEqual(filtrosAtivos(estado, { filtros: opcoes, empresas }).map((f) => f.texto), [
    "Busca: uniforme escolar", "Motivo: Cadastros de teste", "Ramo: Alimentação", "Órgão: Secretaria da Saúde", "Ano: 2026",
    "Forma: Pregão", "Tipo: Autorização de fornecimento", "Empresa: Setep Construções S.A.",
  ]);
  assert.deepEqual(filtrosAtivos({ prazo: "6", ordenar: "maior", pagina: "2", aba: "todos" }, { filtros: opcoes, empresas }), []);
  assert.deepEqual(filtrosAtivos({ orgao: "saude", ano: "2026" }, { empresas }).map((f) => f.texto), ["Ano: 2026"], "o nome do órgão ainda não chegou");
  assert.deepEqual(filtrosAtivos({ orgao: "extinto" }, { filtros: opcoes, empresas }).map((f) => f.texto), ["Órgão: extinto"]);
});

test("a empresa aparece pelo nome mesmo com a lista vazia; sem nome, pela raiz do CNPJ", async () => {
  assert.deepEqual(nomes(await abrirLista("?fornecedor=83665141")), ["Remover filtro Empresa: Setep Construções S.A."]);
  assert.deepEqual(nomes(await abrirLista("?fornecedor=83665141", { ...listaVazia, empresa: undefined })), ["Remover filtro Empresa: 83.665.141"]);
});

test("sem filtro, a linha não ocupa espaço", async () => {
  const p = await abrirLista("?ordenar=maior&aba=terminam-em-breve&prazo=6");
  assert.equal(p.el("ativos").hidden, true);
  assert.equal(botoes(p).length, 0);
});

test("remover tira só aquele filtro, e o foco vai para o próximo ou para a contagem", async () => {
  const p = await abrirLista("?q=obra&ano=2026&fornecedor=83665141");
  assert.deepEqual(nomes(p), ["Remover filtro Busca: obra", "Remover filtro Ano: 2026", "Remover filtro Empresa: Setep Construções S.A."]);
  botoes(p)[1]!.disparar("click");
  assert.equal(ultimo(p), "/api/v1/contratos?q=obra&fornecedor=83665141");
  assert.equal(ativo(), botoes(p)[1]);
  await espera();
  assert.equal(ativo(), botoes(p)[1], "a chegada da lista não tira o foco");
  botoes(p)[0]!.disparar("click");
  assert.equal(ultimo(p), "/api/v1/contratos?fornecedor=83665141");
  assert.equal(p.el("q").value, "");
  botoes(p)[0]!.disparar("click");
  assert.equal(ultimo(p), "/api/v1/contratos");
  assert.equal(ativo(), p.el("contagem"));
  assert.equal(p.el("ativos").hidden, true);
  await espera();
});
