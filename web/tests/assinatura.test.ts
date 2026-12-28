import assert from "node:assert/strict";
import { test } from "node:test";
import { linhaDasAlteracoes } from "../src/partes/assinatura.ts";

test("a conta diz se as alterações somaram ou reduziram", () => {
  assert.deepEqual(linhaDasAlteracoes({ soma_das_alteracoes: 35436352.78 }), ["Menos as alterações feitas depois da assinatura", "−\u00a0R$\u00a035.436.352,78"]);
  assert.deepEqual(linhaDasAlteracoes({ soma_das_alteracoes: -100.5 }), ["Mais as reduções feitas depois da assinatura", "+\u00a0R$\u00a0100,50"]);
});
