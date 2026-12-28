import assert from "node:assert/strict";
import { test } from "node:test";
import { foraDaSoma, MOTIVOS } from "../src/partes/contratos.ts";

test("o endereço da aba leva só os filtros preenchidos", () => {
  assert.equal(foraDaSoma(), "/contratos?aba=fora-da-soma");
  assert.equal(foraDaSoma({ motivo: "em_edicao", q: "", orgao: "orgao-x" }), "/contratos?aba=fora-da-soma&motivo=em_edicao&orgao=orgao-x");
});

test("nenhum motivo usa palavra que sugira irregularidade", () => {
  assert.equal(Object.keys(MOTIVOS).length, 7);
  assert.doesNotMatch(Object.values(MOTIVOS).join(" "), /anomalia|quarentena|suspeit/i);
});
