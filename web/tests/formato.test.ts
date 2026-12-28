import assert from "node:assert/strict";
import { test } from "node:test";
import { comSinal, data, diaMes, escala, milhoes, porcento, raizCNPJ, reais, reaisExatos, reaisPorExtenso } from "../src/formato.ts";

const semNbsp = (s: string): string => s.replaceAll("\u00a0", " ");

test("dinheiro resumido tem sempre a unidade", () => {
  for (const [v, quer] of [
    [223_100_000, "R$ 223,1 mi"], [4_978_718_417, "R$ 5 bi"], [999_960_000, "R$ 1 bi"], [999_999, "R$ 1 mi"],
    [47_610.08, "R$ 47,6 mil"], [9_999.95, "R$ 9.999,95"], [0, "R$ 0,00"], [-1_500_000, "−R$ 1,5 mi"],
  ] as const) assert.equal(semNbsp(reais(v)), quer);
});

test("dinheiro por extenso, com singular abaixo de dois", () => {
  for (const [v, quer] of [
    [4_978_718_417, "R$ 5 bilhões"], [1_647_540_744, "R$ 1,6 bilhão"], [1_990_000_000, "R$ 2 bilhões"],
    [422_209_917, "R$ 422,2 milhões"], [1_000_000, "R$ 1 milhão"],
  ] as const) assert.equal(semNbsp(reaisPorExtenso(v)), quer);
});

test("milhões nunca saem sem a unidade", () => {
  assert.equal(semNbsp(milhoes(1_496_226_825)), "1.496 mi");
});

test("valor exato, sinal, porcentagem e raiz do CNPJ", () => {
  assert.equal(semNbsp(reaisExatos(50_355_570.41)), "R$ 50.355.570,41");
  assert.equal(semNbsp(comSinal(355_845_029.25)), "+ R$ 355,8 mi");
  assert.equal(porcento(68.04, 4978.7), "1,4%");
  assert.equal(porcento(2840.9, 4978.7), "57%");
  assert.equal(porcento(1, 0), "0%");
  assert.equal(raizCNPJ("03928516"), "03.928.516");
});

test("datas não passam por fuso horário", () => {
  assert.equal(data("2026-12-06"), "06/12/2026");
  assert.equal(data(""), "");
  assert.equal(diaMes("2026-12-06"), "6 de dezembro");
  assert.equal(diaMes("2026-03-01"), "1º de março");
});

test("a escala do gráfico muda com o maior valor", () => {
  assert.deepEqual([escala(5e9), escala(5e6), escala(5e4)].map((e) => e.unidade), ["R$ bilhões", "R$ milhões", "R$ mil"]);
  assert.equal(escala(9e9).escrever(8.8e9), "8,8");
});

test("no gráfico, valor pequeno não aparece como zero", () => {
  assert.deepEqual([0, 7_600_000, 60_000_000].map(escala(3.8e9).escrever), ["0", "<0,1", "0,1"]);
});
