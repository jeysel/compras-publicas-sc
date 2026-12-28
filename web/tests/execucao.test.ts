import assert from "node:assert/strict";
import { test } from "node:test";
import { avisoDasObras } from "../src/frases.ts";
import { notaDaDiferenca, pagoDaFicha, rotuloDoAno } from "../src/partes/execucao.ts";
import type { Execucao } from "../src/tipos.ts";

const semNbsp = (s: string): string => s.replaceAll("\u00a0", " ");
const execucao = (muda: Partial<Execucao> = {}): Execucao =>
  ({ desde: "2016-01-01", ate: "2026-12-24", completa: true, pago: 1000.5, pago_por_outra_unidade: 0, anos: [], ...muda });

test("o pago diz até quando vale", () => {
  assert.deepEqual({ ...pagoDaFicha({ tipo: "contrato", execucao: execucao() }) }, { rotulo: "Pago até 24/12/2026", valor: "R$\u00a01.000,50", nota: "" });
});

test("sem documento, não conclui que nada foi pago", () => {
  assert.equal(pagoDaFicha({ tipo: "contrato", execucao: execucao({ pago: null }) }).valor, "Nenhum pagamento encontrado no período");
});

test("contrato anterior aos dados mostra o período, não um total", () => {
  const p = pagoDaFicha({ tipo: "contrato", execucao: execucao({ desde: "2018-01-01", completa: false }) });
  assert.equal(p.rotulo, "Pago de 01/2018 a 24/12/2026");
  assert.match(p.nota, /não é o total pago/);
});

test("só no SIGEF a ficha oficial deixa de somar o que outra unidade pagou", () => {
  const e = execucao({ pago_por_outra_unidade: 200 });
  assert.equal(semNbsp(pagoDaFicha({ tipo: "contrato", execucao: e }).nota), "Inclui R$ 200,00 pagos por outra unidade gestora, que a ficha oficial não soma.");
  assert.equal(semNbsp(pagoDaFicha({ tipo: "obra", execucao: e }).nota), "Inclui R$ 200,00 pagos por outra unidade gestora.");
});

test("saldo não usado não é dito quando o pago passa do valor atualizado", () => {
  const saldo = "Na maioria dos casos é saldo não usado no encerramento.";
  const nota = (pago: number | null): string => notaDaDiferenca({ diferenca: -500, valor_atual: 1000, execucao: execucao({ pago }) });
  assert.equal(nota(1000.01), "");
  assert.equal(nota(1000), saldo);
  assert.equal(nota(null), saldo);
  assert.equal(notaDaDiferenca({ diferenca: -500, valor_atual: 1000 }), saldo);
});

test("a nota da diferença positiva não depende do pago", () => {
  assert.equal(notaDaDiferenca({ diferenca: 500, valor_atual: 1500, execucao: execucao({ pago: 9000 }) }), "Reúne prorrogações, reajustes e acréscimos.");
  assert.equal(notaDaDiferenca({ diferenca: 0, valor_atual: 1000, execucao: execucao({ pago: 9000 }) }), "");
});

test("o ano dos dados em curso leva a data", () => {
  assert.equal(rotuloDoAno(2026, "2026-12-24"), "2026 (até 24/12)");
  assert.equal(rotuloDoAno(2025, "2026-12-24"), "2025");
  assert.equal(rotuloDoAno(2026, "2026-12-31"), "2026");
});

test("o aviso das obras só vale no ano em curso, com a data da carga", () => {
  const d = { ano: 2026, pago_ate: "2026-12-24", obras_fora_da_base: true, corte: { ano: 2026, sicop: "2026-12-06" } };
  assert.equal(avisoDasObras(d), "Obras com dados até 06/12/2026. Há pagamentos de obras que ainda não estão na base.");
  assert.equal(avisoDasObras({ ...d, ano: 2025 }), "");
  assert.equal(avisoDasObras({ ...d, obras_fora_da_base: false }), "");
});
