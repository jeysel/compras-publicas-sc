import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { normalizarAba } from "../src/paginas/contratos.ts";
import { cortarObjeto } from "../src/partes/topo-contrato.ts";

describe("spec 063: abas, forma de contratação e objeto expansível", () => {
  it("reconhece a aba terminam-em-breve mantendo as abas antigas", () => {
    assert.deepEqual(normalizarAba("terminam-em-breve"), {
      aba: "terminam-em-breve",
      abaVisivel: "terminam-em-breve",
    });
    assert.deepEqual(normalizarAba("aumentos"), { aba: "aumentos", abaVisivel: "mudancas" });
    assert.deepEqual(normalizarAba("reducoes"), { aba: "reducoes", abaVisivel: "mudancas" });
    assert.deepEqual(normalizarAba("fora-da-soma"), { aba: "fora-da-soma", abaVisivel: "fora-da-soma" });
    assert.deepEqual(normalizarAba(undefined), { aba: "todos", abaVisivel: "todos" });
  });

  it("corta objeto longo preservando o texto completo para alternar entre ver completo e mostrar menos", () => {
    const longo = "Contratação de empresa especializada para prestação de serviços contínuos de manutenção preventiva e corretiva em equipamentos de tecnologia da informação nas unidades do Estado.";
    const res = cortarObjeto(longo);
    assert.equal(res.cortado, true);
    assert.equal(res.completo, longo);
    assert.ok(res.resumo.endsWith("…"));
    assert.ok(res.resumo.length < longo.length);
  });
});
