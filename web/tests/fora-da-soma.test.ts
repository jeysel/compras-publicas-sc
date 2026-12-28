import assert from "node:assert/strict";
import { test } from "node:test";
import type { Contrato } from "../src/tipos.ts";
import { foraDaSoma, MOTIVOS, naAssinatura, naSoma } from "../src/partes/contratos.ts";

test("o endereço da aba leva só os filtros preenchidos", () => {
  assert.equal(foraDaSoma(), "/contratos?aba=fora-da-soma");
  assert.equal(foraDaSoma({ motivo: "em_edicao", q: "", orgao: "orgao-x" }), "/contratos?aba=fora-da-soma&motivo=em_edicao&orgao=orgao-x");
});

test("nenhum motivo usa palavra que sugira irregularidade", () => {
  assert.equal(Object.keys(MOTIVOS).length, 7);
  assert.doesNotMatch(Object.values(MOTIVOS).join(" "), /anomalia|quarentena|suspeit/i);
});

test("o valor na soma só aparece quando conta e difere do publicado", () => {
  const c = { valor_original: 100, valor_na_soma: 60 } as Contrato;
  assert.equal(naSoma(c), 60);
  assert.equal(naSoma({ ...c, valor_na_soma: 100 }), null);
  assert.equal(naAssinatura({ ...c, origem_valor: "final" }), 100);
  assert.equal(naAssinatura({ ...c, origem_valor: "assinatura" }), 60);
  assert.equal(naSoma({ ...c, fora_das_somas: { codigo: "em_dobro", texto: "" } }), null);
});
