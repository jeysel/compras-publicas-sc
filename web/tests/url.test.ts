import assert from "node:assert/strict";
import { test } from "node:test";
import { lerBusca, montarBusca } from "../src/url.ts";

test("o que vai para a URL volta igual, sem os valores padrão", () => {
  const estado = { aba: "aumentos", q: "uniforme & cia", ramo: "", ano: "2026" };
  const busca = montarBusca(estado, { aba: "todos" });
  assert.equal(busca, "?aba=aumentos&q=uniforme+%26+cia&ano=2026");
  assert.deepEqual(lerBusca(busca, ["aba", "q", "ramo", "ano"], { aba: "todos" }), estado);
  assert.equal(montarBusca({ aba: "todos", q: "" }, { aba: "todos" }), "");
  assert.equal(lerBusca("", ["aba"], { aba: "todos" }).aba, "todos");
});
