import assert from "node:assert/strict";
import { test } from "node:test";
import { linhasDasAlteracoes } from "../src/partes/assinatura.ts";
import { fraseDoAnoIncompleto, fraseSemContratoNovo, linhasPorAno } from "../src/partes/por-ano.ts";
import type { AssinadoPagoAno } from "../src/tipos.ts";

const semNbsp = (s: string): string => s.replaceAll("\u00a0", " ");
const ano = (n: number, muda: Partial<AssinadoPagoAno> = {}): AssinadoPagoAno =>
  ({ ano: n, bens_e_servicos: 0, obras: 0, contratos: 0, em_vigencia: 0, pago: null, incompleto: false, ...muda });
const corte = { data: "2026-12-06" };

test("lista só os anos sem contrato novo que tinham contrato em vigência", () => {
  const anos = [ano(2020, { contratos: 2, em_vigencia: 1 }), ano(2021), ano(2022, { em_vigencia: 2 }), ano(2023, { em_vigencia: 1 })];
  assert.equal(fraseSemContratoNovo(anos, corte), "Em 2022 e 2023 não houve contrato novo, mas havia contratos em vigência. Prorrogação sem número próprio não conta como contrato novo.");
});

test("sem vigência, a página não diz que havia contrato", () => {
  assert.equal(fraseSemContratoNovo([ano(2020, { contratos: 1 }), ano(2021, { pago: 10 })], corte), "");
});

test("o ano em curso leva a data na frase", () => {
  assert.match(fraseSemContratoNovo([ano(2026, { em_vigencia: 1, incompleto: true })], corte), /^Em 2026 \(até 06\/12\) não houve/);
});

test("o ano incompleto mostra as duas datas", () => {
  const anos = [ano(2026, { incompleto: true })];
  assert.match(fraseDoAnoIncompleto(anos, corte, "2026-12-24"), /o assinado vai até 06\/12\/2026, e o pago, até 24\/12\/2026\./);
  assert.match(fraseDoAnoIncompleto(anos, corte, undefined), /^2026 está incompleto: o assinado vai até 06\/12\/2026\./);
  assert.match(fraseDoAnoIncompleto([ano(2026, { incompleto: true, pago: 5 })], corte, "2026-12-24"), /^2026 está incompleto, e por isso tracejado:/);
  assert.equal(fraseDoAnoIncompleto([ano(2025)], corte, "2026-12-24"), "");
});

test("sem contrato novo e sem pagamento levam texto; estorno leva o sinal; zero pago continua zero", () => {
  const linhas = linhasPorAno([ano(2021, { contratos: 1, bens_e_servicos: 100, obras: 50.5, em_vigencia: 1 }), ano(2022, { em_vigencia: 1, pago: -5.25 }), ano(2023, { pago: 0 })]);
  assert.deepEqual(linhas.map((l) => l.map(semNbsp)), [
    ["2021", "150,50", "1", "1", "nenhum encontrado"],
    ["2022", "sem contrato novo", "0", "1", "−5,25"],
    ["2023", "sem contrato novo", "0", "0", "0,00"]]);
});

test("alterações por ano terminam na soma da conta, também negativa", () => {
  const linhas = linhasDasAlteracoes({ soma_das_alteracoes: -50.5, alteracoes_por_ano: [
    { ano: 2024, datas_das_alteracoes_de_prazo: ["2024-01-08", "2024-12-02"], valor: 100 },
    { ano: 2025, datas_das_alteracoes_de_prazo: [], valor: -150.5 }] });
  assert.deepEqual(linhas.map((l) => l.map(semNbsp)), [
    ["2024", "08/01 e 02/12", "+ 100,00"], ["2025", "nenhuma", "− 150,50"], ["Total", "", "− 50,50"]]);
});
