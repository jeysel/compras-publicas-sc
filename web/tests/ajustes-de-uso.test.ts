// Spec 066: filtros ativos, faixa de valor, mapa e avisos.
import assert from "node:assert/strict";
import { test } from "node:test";
import { ajustarFaixa, filtrosAtivos } from "../src/paginas/contratos.ts";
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
    tipo: "autorizacao", fornecedor: "83665141", faixa: "de-1-a-10-milhoes", prazo: "6", ordenar: "maior", pagina: "2",
  };
  const empresas = new Map([["83665141", "Setep Construções S.A."]]);
  assert.deepEqual(filtrosAtivos(estado, { filtros: opcoes, empresas }).map((f) => f.texto.replaceAll("\u00a0", " ")), [
    "Busca: uniforme escolar", "Motivo: Cadastros de teste", "Ramo: Alimentação", "Órgão: Secretaria da Saúde", "Ano: 2026",
    "Forma: Pregão", "Tipo: Autorização de fornecimento", "Faixa de valor: De R$ 1 milhão a R$ 10 milhões", "Empresa: Setep Construções S.A.",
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

const bloco = (n: number) => ({
  fornecedor: `Empresa ${n}`, curto: `E${n}`, objeto: `objeto ${n}`, orgao: `Órgão ${n}`, numero: `CT${n}`, href: `/contratos/o/ct${n}`, valor: 50e6 - n * 1e6, obra: false,
});
const home = {
  corte, total: { contratos: 60, valor: 200e6 }, grandes: [bloco(0), bloco(1), bloco(2)],
  faixas: [
    { chave: "ate-100-mil", contratos: 40, valor: 1e6 }, { chave: "de-100-mil-a-1-milhao", contratos: 12, valor: 6e6 },
    { chave: "de-1-a-10-milhoes", contratos: 5, valor: 46e6 }, { chave: "a-partir-de-10-milhoes", contratos: 3, valor: 147e6 },
  ],
};
async function abrirMapa(dados: unknown = home): Promise<{ onde: Elemento; blocos: Elemento[]; mapa: Elemento; mostra: () => string }> {
  const p = await rodar({}, async () => {
    const { mapaDoDinheiro } = await import("../src/partes/mapa.ts");
    mapaDoDinheiro(document.getElementById("mapa")!, dados as never);
  });
  const onde = p.el("mapa");
  const blocos = onde.todos("button");
  const mostra = (): string => onde.todos("p").find((e) => e.attrs.get("class") === "mapa-detalhe")!.textContent.match(/Empresa \d/)?.[0] ?? "";
  return { onde, blocos, mapa: blocos[0]!.pai!, mostra };
}
const presos = (blocos: Elemento[]): number[] => blocos.flatMap((b, i) => (b.attrs.get("aria-pressed") === "true" ? [i] : []));

test("mapa: passar o mouse mostra; clicar fixa, troca e solta", async () => {
  const { blocos: [a, b, c], blocos, mapa, mostra } = await abrirMapa();
  assert.equal(mostra(), "Empresa 0");
  b!.disparar("mouseenter");
  assert.equal(mostra(), "Empresa 1");
  b!.disparar("click");
  assert.deepEqual(presos(blocos), [1]);
  c!.disparar("mouseenter");
  a!.disparar("mouseenter");
  mapa.disparar("mouseleave");
  assert.equal(mostra(), "Empresa 1", "fixado, o mouse em outro bloco não troca");
  c!.disparar("click");
  assert.deepEqual([mostra(), presos(blocos)], ["Empresa 2", [2]]);
  c!.disparar("click");
  assert.deepEqual(presos(blocos), []);
  a!.disparar("mouseenter");
  assert.equal(mostra(), "Empresa 0");
});

test("mapa: o valor vem antes do nome, mesmo com um nome muito comprido", async () => {
  const nome = `${"Consórcio de Engenharia e Construções Rodoviárias ".repeat(6)}S.A.`;
  const { onde } = await abrirMapa({ ...home, grandes: [{ ...bloco(0), fornecedor: nome, valor: 223.1e6 }] });
  const negrito = onde.todos("p").find((e) => e.attrs.get("class") === "mapa-detalhe")!.todos("strong")[0]!;
  assert.equal(negrito.textContent.replace(/\u00a0/g, " "), `R$ 223,1 milhões: ${nome}`);
});

test("mapa: o número do contrato vem antes do órgão, que é o único cortado no celular", async () => {
  const { onde } = await abrirMapa();
  const origem = onde.todos("span").find((e) => e.attrs.get("class") === "mapa-origem")!;
  assert.equal(origem.textContent, "Contrato CT0, Órgão 0.");
  assert.equal(origem.todos("a")[0]!.attrs.get("href"), "/contratos/o/ct0");
});

test("mapa: Esc solta e as setas andam entre os blocos", async () => {
  const { blocos, mostra } = await abrirMapa();
  const tecla = (key: string): void => (document as unknown as Elemento).disparar("keydown", { key });
  blocos[1]!.disparar("click");
  tecla("Enter");
  assert.deepEqual(presos(blocos), [1]);
  tecla("Escape");
  assert.deepEqual(presos(blocos), []);
  blocos[2]!.disparar("mouseenter");
  assert.equal(mostra(), "Empresa 2");
  blocos[1]!.disparar("keydown", { key: "ArrowLeft" });
  assert.equal(ativo(), blocos[0]);
  blocos[0]!.disparar("focus");
  assert.equal(mostra(), "Empresa 0");
});

test("a faixa vale só na aba Todos, sem atas e com chave conhecida", () => {
  const com = { aba: "todos", faixa: "ate-100-mil", ano: "2026" };
  assert.equal(ajustarFaixa(com).faixa, "ate-100-mil");
  assert.equal(ajustarFaixa({ ...com, tipo: "obra" }).faixa, "ate-100-mil");
  for (const muda of [{ tipo: "ata" }, { faixa: "outra" }, ...["mudancas", "aumentos", "reducoes", "terminam-em-breve", "fora-da-soma"].map((aba) => ({ aba }))]) {
    assert.equal(ajustarFaixa({ ...com, ...muda }).faixa, "", JSON.stringify(muda));
  }
});

test("a faixa do endereço chega à API e ao CSV, e sai ao mudar de aba", async () => {
  const p = await abrirLista("?ano=2026&faixa=ate-100-mil");
  assert.equal(p.pedidos.find((u) => u.includes("faixa")), "/api/v1/contratos?ano=2026&faixa=ate-100-mil");
  assert.equal((p.el("csv") as unknown as { href: string }).href, "/api/v1/contratos.csv?ano=2026&faixa=ate-100-mil");
  assert.equal(p.el("faixa").value, "ate-100-mil");
  p.el("aba-fora-da-soma").dataset.aba = "fora-da-soma";
  p.el("aba-fora-da-soma").disparar("click");
  assert.equal(ultimo(p), "/api/v1/contratos?aba=fora-da-soma&ano=2026");
  assert.equal(p.el("campo-faixa").hidden, true);
  await espera();
});

test("escolher atas tira a faixa; endereço guardado com aba e faixa também", async () => {
  const p = await abrirLista("?faixa=ate-100-mil");
  assert.equal(p.el("campo-faixa").hidden, false);
  assert.equal(ultimo(p), "/api/v1/contratos?faixa=ate-100-mil");
  p.el("tipo").value = "ata";
  p.el("tipo").disparar("change");
  assert.equal(ultimo(p), "/api/v1/contratos?tipo=ata");
  await espera();
  assert.equal(ultimo(await abrirLista("?aba=aumentos&faixa=ate-100-mil")).includes("faixa"), false);
});

test("mapa: as três faixas e as quatro linhas da tabela levam à lista", async () => {
  // Aqui a menor faixa vale o bastante para ter 24 px ou mais.
  const { onde, mapa } = await abrirMapa({ ...home, faixas: home.faixas.map((f) => (f.chave === "ate-100-mil" ? { ...f, valor: 40e6 } : f)) });
  const enderecos = (e: Elemento): string[] => e.todos("a").map((a) => a.attrs.get("href") ?? "");
  const de = (f: string): string => `/contratos?ano=2026&faixa=${f}`;
  assert.deepEqual(enderecos(mapa), [de("de-1-a-10-milhoes"), de("de-100-mil-a-1-milhao"), de("ate-100-mil")]);
  assert.deepEqual(enderecos(onde.todos("details")[0]!), [de("a-partir-de-10-milhoes"), de("de-1-a-10-milhoes"), de("de-100-mil-a-1-milhao"), de("ate-100-mil")]);
  assert.match(mapa.todos("a")[2]!.attrs.get("aria-label") ?? "", /^40 de até R\$.100.mil .*Ver em lista$/);
  for (const faixa of mapa.todos("a")) assert.equal(faixa.attrs.has("aria-hidden"), false);
});

test("mapa: a faixa com menos de 24 px vira só desenho, e o link fica na frase acima", async () => {
  const { onde, mapa } = await abrirMapa();
  const [maior, , fina] = mapa.todos("a");
  assert.ok(fina!.clientHeight < 24 && maior!.clientHeight >= 24, `${fina!.clientHeight} e ${maior!.clientHeight}`);
  assert.deepEqual([fina!.attrs.has("href"), fina!.attrs.get("aria-hidden")], [false, "true"]);
  assert.deepEqual([maior!.attrs.get("href"), maior!.attrs.has("aria-hidden")], ["/contratos?ano=2026&faixa=de-1-a-10-milhoes", false]);
  const frase = onde.todos("p").find((e) => e.textContent.includes("A faixa fina na base"))!;
  assert.match(frase.textContent, /A faixa fina na base reúne 40 contratos de até R\$.100.mil: são /);
  assert.deepEqual(frase.todos("a").map((a) => a.attrs.get("href")), ["/contratos?ano=2026&faixa=ate-100-mil"]);
});

test("página do ano: os outros anos ficam só no topo", async () => {
  const p = await rodar({
    "/dados": {
      ano: 2026, anos: [2026, 2025, 2024], corte, formas_contratacao: [], obras_fora_da_base: false,
      grupos: [{ grupo: "total", contratos: 2, contratado: 300, pago: null, com_pagamento: null }],
    },
  }, async () => (await import("../src/paginas/ano.ts")).iniciar());
  const topo = p.el("outros-anos");
  assert.deepEqual(topo.todos("a").map((a) => a.attrs.get("href")), ["/anos/2025", "/anos/2024"]);
  assert.equal(topo.todos("strong")[0]!.attrs.get("aria-current"), "page");
  assert.equal(p.el("corpo").todos("nav").length, 0);
  assert.doesNotMatch(p.el("corpo").lido(), /Outros anos/);
});

const ficha = {
  corte, numero: "2026CT000001", orgao: "Órgão X", orgao_slug: "orgao-x", fornecedor: "Empresa X", raiz_cnpj: "99999999", objeto: "objeto", objeto_completo: "objeto",
  tipo: "contrato", ramo: "Ramo", ramo_slug: "ramo", ramo_origem: "texto", situacao: "Ativo", assinatura: "2026-02-01", inicio: "", fim: "", fim_atual: "", fim_na_assinatura: "",
  valor_original: 100, valor_na_assinatura: 100, valor_atual: 100, diferenca: 0, valor_na_soma: null, limite_ata: null, origem_valor: "original", outros_registros: [],
  link_oficial: "https://exemplo.test", detalhe_oficial: true, aviso_cadastro_tardio: "Este contrato entrou na base muito tempo depois da assinatura.",
};
const avisos = async (dados: unknown): Promise<Elemento[]> => {
  const p = await rodar({ "/dados": dados }, async () => (await import("../src/paginas/detalhes.ts")).contrato());
  assert.equal(p.el("estado").textContent, "");
  return p.el("corpo").todos("p").filter((e) => e.attrs.get("class")?.includes("observacao"));
};

test("ficha fora da soma: só esse aviso se destaca e começa com Fora da soma", async () => {
  const [fora, ...outros] = await avisos({ ...ficha, fora_das_somas: { codigo: "teste", texto: "Cadastro de teste na fonte" } });
  assert.equal(fora!.attrs.get("class"), "observacao aviso-fora");
  assert.equal(fora!.textContent, "Fora da soma. Este registro não entra nas somas do site. Cadastro de teste na fonte");
  assert.equal(fora!.todos("strong")[0]!.textContent, "Fora da soma.");
  assert.ok(outros.length > 0 && outros.every((e) => e.attrs.get("class") === "observacao"));
  assert.ok((await avisos(ficha)).every((e) => e.attrs.get("class") === "observacao"));
});

test("ficha encerrada sem execução não mostra o equivalente a 12 meses", async () => {
  const cartoes = async (dados: unknown): Promise<string[]> => {
    const p = await rodar({ "/dados": dados }, async () => (await import("../src/paginas/detalhes.ts")).contrato());
    return p.el("corpo").todos("dt").map((e) => e.textContent);
  };
  const longa = { ...ficha, valor_atual: 0, diferenca: -100, equivalente_12_meses: 30 };
  const semExecucao = await cartoes({ ...longa, fora_das_somas: { codigo: "sem_execucao", texto: "Encerrado sem execução: a fonte zerou o valor" } });
  assert.ok(semExecucao.includes("Valor atualizado"));
  assert.ok(!semExecucao.includes("Equivalente a 12 meses"));
  assert.ok((await cartoes(longa)).includes("Equivalente a 12 meses"));
  assert.ok((await cartoes({ ...longa, fora_das_somas: { codigo: "teste", texto: "Cadastro de teste na fonte" } })).includes("Equivalente a 12 meses"));
});
