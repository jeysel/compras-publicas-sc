// Roda com o test runner nativo do Node (npm test), sem dependência extra.
import assert from "node:assert/strict";
import { test } from "node:test";
import { somarValorPorAno } from "../src/charts/evolucao-anual.ts";

test("soma só o recorte Geral quando os três recortes vêm na resposta (spec 045)", () => {
  const linhas = [
    { tp_recorte: "Geral", ano_assinatura: 2024, vl_total_atual: "45000.00" },
    { tp_recorte: "Geral", ano_assinatura: 2024, vl_total_atual: "12000.00" },
    { tp_recorte: "Órgão", ano_assinatura: 2024, vl_total_atual: "57000.00" },
    { tp_recorte: "Modalidade", ano_assinatura: 2024, vl_total_atual: "57000.00" },
    { tp_recorte: "Geral", ano_assinatura: 2025, vl_total_atual: "35000.00" },
  ];

  assert.deepEqual([...somarValorPorAno(linhas)], [[2024, 57000], [2025, 35000]]);
});

test("resposta vazia resulta em série vazia", () => {
  assert.equal(somarValorPorAno([]).size, 0);
});
