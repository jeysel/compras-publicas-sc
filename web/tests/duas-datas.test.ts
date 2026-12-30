// Cada sistema conta até a sua própria data (spec 057, R49): nenhum texto do ano em curso
// pode dizer uma data só quando as duas são diferentes.
import assert from "node:assert/strict";
import { test } from "node:test";
import { anoIncompleto, assinadosNoAno, comPeriodo, nomeDoAno, periodoDoAno, periodoPorExtenso, periodoTotal } from "../src/frases.ts";
import { rodar, type Pagina } from "./apoio/dom-falso.ts";

const corte = (ano: number, sigef: string, sicop: string) =>
  ({ ano, sigef, sicop, data: sigef < sicop ? sigef : sicop, data_ano_anterior: "", texto: "" });

const iguais = corte(2026, "2026-12-27", "2026-12-27");
const diferentes = corte(2026, "2026-12-27", "2026-12-06");
const janeiro = corte(2026, "2027-01-31", "2026-12-06");
const abril = corte(2027, "2027-04-01", "2026-12-06");

test("período do ano: os cinco casos, e os mesmos com os sistemas trocados", () => {
  const trocar = (c: ReturnType<typeof corte>) => corte(c.ano, c.sicop, c.sigef);
  for (const [c, ano, quero, trocado] of [
    [iguais, 2026, "até 27 de dezembro", "até 27 de dezembro"],
    [diferentes, 2026, "bens e serviços até 27 de dezembro e obras até 6 de dezembro", "bens e serviços até 6 de dezembro e obras até 27 de dezembro"],
    [janeiro, 2026, "bens e serviços do ano inteiro e obras até 6 de dezembro", "bens e serviços até 6 de dezembro e obras do ano inteiro"],
    [janeiro, 2027, "bens e serviços até 31 de janeiro; obras ainda sem dados de 2027", "obras até 31 de janeiro; bens e serviços ainda sem dados de 2027"],
    [abril, 2027, "bens e serviços até 1º de abril; obras ainda sem dados de 2027", "obras até 1º de abril; bens e serviços ainda sem dados de 2027"],
  ] as const) {
    assert.equal(periodoDoAno(c, ano), quero);
    assert.equal(periodoDoAno(trocar(c), ano), trocado);
  }
});

test("sem a data de um sistema, vale a que existe", () => {
  assert.equal(periodoDoAno({ ...iguais, sicop: "" }), "até 27 de dezembro");
  assert.equal(periodoPorExtenso({ ...iguais, sicop: "" }), "1º de janeiro a 27 de dezembro de 2026");
});

test("com o ano escrito, sem data de outro ano ao lado do total de 2026", () => {
  assert.equal(periodoPorExtenso(iguais), "1º de janeiro a 27 de dezembro de 2026");
  assert.equal(periodoPorExtenso(diferentes), "bens e serviços até 27 de dezembro e obras até 6 de dezembro de 2026");
  assert.equal(periodoPorExtenso(janeiro), "bens e serviços do ano inteiro e obras até 6 de dezembro de 2026");
  assert.equal(periodoPorExtenso(janeiro, 2027), "bens e serviços até 31 de janeiro; obras ainda sem dados de 2027");
});

test("abertura da página do ano", () => {
  assert.equal(assinadosNoAno(diferentes), "Bens e serviços assinados até 27 de dezembro e obras até 6 de dezembro de 2026.");
  assert.equal(assinadosNoAno(janeiro), "Bens e serviços assinados no ano inteiro e obras até 6 de dezembro de 2026.");
  assert.equal(assinadosNoAno(iguais), "Assinados de 1º de janeiro a 27 de dezembro de 2026.");
  assert.equal(assinadosNoAno(janeiro, 2027),
    "Bens e serviços assinados até 31 de janeiro; obras ainda sem dados de 2027. O ano está incompleto, e a comparação com 2026 usa o mesmo período.");
  assert.equal(assinadosNoAno(corte(2027, "2026-12-06", "2027-04-01")), "Obras assinadas até 1º de abril; bens e serviços ainda sem dados de 2027.");
});

test("todos os anos, seletor e ligação com outro texto", () => {
  assert.equal(periodoTotal(iguais), "De 2016 a 27/12/2026");
  assert.equal(periodoTotal(diferentes), "De 2016 a 2026: bens e serviços até 27/12/2026 e obras até 06/12/2026");
  assert.equal(periodoTotal(janeiro), "De 2016 a 2027: bens e serviços até 31/01/2027 e obras até 06/12/2026");
  assert.deepEqual([2025, 2026, 2027].map((a) => nomeDoAno(a, janeiro)), ["2025", "2026 (incompleto)", "2027 (incompleto)"]);
  assert.equal(anoIncompleto(2025, janeiro), false);
  assert.equal(comPeriodo("8 contratos", iguais), "8 contratos até 27 de dezembro");
  assert.equal(comPeriodo("8 contratos", diferentes), "8 contratos: bens e serviços até 27 de dezembro e obras até 6 de dezembro");
});

// ── Páginas inteiras ────────────────────────────────────────────────────────

const periodo = { contratos: 8, valor: 300, contratos_anterior: 5, valor_anterior: 200 };
const bens = { contratos: 0, valor_na_assinatura: 0, equivalente_12_meses: 0, prazo_nao_confirmado: 0 };
const ano = (n: number, incompleto = false) => ({ ano: n, bens_e_servicos: 100, obras: 50, contratos: 3, incompleto });
const porAno = (n: number, incompleto = false) => ({ ...ano(n, incompleto), em_vigencia: 2, pago: 10 });

/** O erro que este PR corrige: 6 de dezembro como data de tudo. */
function semDataUnica(p: Pagina): void {
  for (const linha of p.texto().split("\n")) {
    assert.doesNotMatch(linha, /(?<!obras |obras de )até (6 de dezembro|06\/12)(?!\/2026 em obras)/, linha);
  }
}

const entidade = (c: ReturnType<typeof corte>) => ({
  corte: c, slug: "x", nome: "Órgão X", raiz_cnpj: "99999999", contratos: 8, valor: 300, ultimo_contrato: "2026-12-20", primeiro_contrato: "2016-01-04",
  no_ano: periodo, mediana_no_ano: null, bens_e_servicos_no_ano: bens, fora_da_soma: 0, outros_nomes: [], estabelecimentos: 1,
  assinado_e_pago_por_ano: [porAno(2025), porAno(2026, true), ...(c.sigef > "2027" ? [porAno(2027)] : [])],
  pago: { ate: "2026-12-24", total: 30, anos: [] }, anos: [ano(2025), ano(2026, true)],
  formas_contratacao: [], fornecedores: [], orgaos: [], ramos: [], recentes: [], maiores: [], maiores_no_ano: [], qt_orgaos: 1,
});

test("órgão, empresa e ramo: contratado no ano, por ano e gráfico", async () => {
  await rodar({}, () => {});
  const { orgao, fornecedor } = await import("../src/paginas/detalhes.ts");
  const { detalheRamo } = await import("../src/paginas/ramos.ts");
  const frase = "8 contratos: bens e serviços até 27 de dezembro e obras até 6 de dezembro.";
  for (const abrir of [orgao, fornecedor, detalheRamo]) {
    const p = await rodar({ "/dados": entidade(diferentes) }, abrir);
    assert.ok(p.texto().includes(frase), p.texto());
    semDataUnica(p);
  }
  const p = await rodar({ "/dados": entidade(janeiro) }, orgao);
  assert.match(p.texto(), /8 contratos: bens e serviços do ano inteiro e obras até 6 de dezembro\./);
  assert.match(p.texto(), /2027 está incompleto, e por isso tracejado\. Assinado: bens e serviços até 31 de janeiro; obras ainda sem dados de 2027\./);
});

test("gráfico por ano: rótulos do leitor de tela, nota, legenda e tabela", async () => {
  const { graficoAnual } = await import("../src/partes/anual.ts");
  let g = { lido: () => "", todos: (_: string): { attrs: Map<string, string> }[] => [] };
  const desenhar = async (c: ReturnType<typeof corte>): Promise<string> => {
    await rodar({}, () => { g = graficoAnual("Título", [ano(2025), ano(2026, true)], c) as unknown as typeof g; });
    return g.lido().replaceAll("\u00a0", " ");
  };
  const texto = await desenhar(diferentes);
  const periodo26 = "2026, incompleto: bens e serviços até 27 de dezembro e obras até 6 de dezembro";
  const rotulos = g.todos("a").map((a) => a.attrs.get("aria-label") ?? "").filter((r) => r.startsWith("2026"));
  assert.deepEqual(rotulos.map((r) => r.replaceAll("\u00a0", " ")), [`${periodo26}. Soma R$ 150,00 em 3 contratos. Ver contratado e pago`]);
  assert.ok(texto.split("\n").some((l) => l.startsWith("Barras por ano") && l.includes(` ${periodo26}. Soma `)), texto);
  assert.ok(texto.includes("2026 está tracejado porque ainda está incompleto: bens e serviços até 27 de dezembro e obras até 6 de dezembro. Contratos podem entrar no sistema meses depois da assinatura, então o total ainda deve subir."));
  assert.ok(texto.includes(`Valor na assinatura, em R$ mil. ${periodo26}.`));
  assert.ok(texto.split("\n").includes("2026 (incompleto)"));
  assert.match(await desenhar(iguais), /2026 está tracejado porque vai só até 27 de dezembro\./);
  assert.match(await desenhar(janeiro), /incompleto: bens e serviços do ano inteiro e obras até 6 de dezembro\./);
});

const resposta = (c: ReturnType<typeof corte>, n: number) => ({
  corte: c, ano: n, anos: [2027, 2026, 2025], itens: [], registros: 0, por_pagina: 50, pagina: 1, total: 300, contratos: 8,
  empresas: 3, dez_maiores: 100, sem_contratos_recentes: 0,
});

test("listas de órgãos, empresas e ramos: período e seletor de ano", async () => {
  const { orgaos, fornecedores } = await import("../src/paginas/listas.ts");
  const { listaRamos } = await import("../src/paginas/ramos.ts");
  for (const abrir of [orgaos, fornecedores, listaRamos]) {
    for (const [c, n, quero] of [
      [diferentes, 2026, "Bens e serviços até 27 de dezembro e obras até 6 de dezembro de 2026"],
      [diferentes, 0, "De 2016 a 2026: bens e serviços até 27/12/2026 e obras até 06/12/2026"],
      [diferentes, 2025, "Ano de 2025"],
      [janeiro, 2026, "Bens e serviços do ano inteiro e obras até 6 de dezembro de 2026"],
      [janeiro, 2027, "Bens e serviços até 31 de janeiro; obras ainda sem dados de 2027"],
    ] as const) {
      const p = await rodar({ "/api/v1/": resposta(c, n) }, abrir);
      assert.equal(p.el("periodo").textContent, quero);
      assert.deepEqual(p.el("ano").children.map((o) => o.textContent), ["2027 (incompleto)", "2026 (incompleto)", "2025", "Todos os anos"]);
    }
  }
});

test("página do ano: 2026, e 2027 antes de a página inicial virar", async () => {
  const { iniciar } = await import("../src/paginas/ano.ts");
  const resumo = (c: ReturnType<typeof corte>, n: number) => ({
    corte: c, ano: n, anos: [2026, 2027], pago_ate: "2026-12-24", formas_contratacao: [], obras_fora_da_base: false,
    grupos: [{ grupo: "total", contratos: 8, contratado: 300, pago: 10, com_pagamento: 1 }],
    comparacao: { total: 300, total_anterior: 200, bens_e_servicos: { ...bens, contratos: 1 }, bens_e_servicos_anterior: 1, equivalente_12_meses_anterior: 1 },
  });
  const p26 = await rodar({ "/dados": resumo(diferentes, 2026) }, iniciar);
  assert.equal(p26.el("apoio").textContent, "Bens e serviços assinados até 27 de dezembro e obras até 6 de dezembro de 2026.");
  semDataUnica(p26);
  const p27 = await rodar({ "/dados": resumo(janeiro, 2027) }, iniciar);
  assert.match(p27.el("apoio").textContent, /O ano está incompleto, e a comparação com 2026 usa o mesmo período\.$/);
  assert.match(p27.texto(), /No mesmo período de cada sistema \(bens e serviços até 31 de janeiro; obras ainda sem dados de 2027\)/);
  const p25 = await rodar({ "/dados": resumo(diferentes, 2025) }, iniciar);
  assert.equal(p25.el("apoio").textContent, "");
});

test("página inicial: topo, gráfico e tabela por faixa de valor", async () => {
  const { iniciar } = await import("../src/paginas/inicio.ts");
  const home = (c: ReturnType<typeof corte>) => ({
    corte: c, total: periodo, obras: periodo, mediana: 0, faixas: [], grandes: [], destaques: [], orgaos: [], valor_prazo_longo: 0,
    anos: [ano(2025), ano(2026, true), ...(c.sigef > "2027" ? [ano(2027, true)] : [])],
  });
  const p = await rodar({ "/api/v1/home/resumo": home(diferentes) }, iniciar);
  assert.match(p.texto(), /Contratos de 2026 por faixa de valor: bens e serviços até 27 de dezembro e obras até 6 de dezembro\./);
  semDataUnica(p);
  const j = await rodar({ "/api/v1/home/resumo": home(janeiro) }, iniciar);
  assert.match(j.el("periodo").textContent, /^Governo do Estado, bens e serviços do ano inteiro e obras até 6 de dezembro de 2026/);
  assert.doesNotMatch(j.texto(), /31\/01\/2027|31 de janeiro/);
});
