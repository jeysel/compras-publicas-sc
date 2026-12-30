import assert from "node:assert/strict";
import { test } from "node:test";
import { linhasDasAlteracoes } from "../src/partes/assinatura.ts";
import { fraseDoAnoIncompleto, fraseSemContratoNovo, linhasPorAno, resumoGrafico } from "../src/partes/por-ano.ts";
import type { AssinadoPagoAno } from "../src/tipos.ts";

const semNbsp = (s: string): string => s.replaceAll("\u00a0", " ");
const ano = (n: number, muda: Partial<AssinadoPagoAno> = {}): AssinadoPagoAno =>
  ({ ano: n, bens_e_servicos: 0, obras: 0, contratos: 0, em_vigencia: 0, pago: null, incompleto: false, ...muda });
const corte = { ano: 2026, data: "2026-12-06", sigef: "2026-12-27", sicop: "2026-12-06" };
const mesmaData = { ano: 2026, data: "2026-12-06", sigef: "2026-12-06", sicop: "2026-12-06" };

test("frase: um ano, dois seguidos, três seguidos e intervalos separados", () => {
  assert.equal(fraseSemContratoNovo([ano(2022, { em_vigencia: 1 })], corte),
    "Em 2022 não houve contrato novo, mas havia contratos em vigência. Prorrogação sem número próprio não conta como contrato novo.");
  assert.equal(fraseSemContratoNovo([ano(2020, { contratos: 2, em_vigencia: 1 }), ano(2021), ano(2022, { em_vigencia: 2 }), ano(2023, { em_vigencia: 1 })], corte),
    "Em 2022 e 2023 não houve contrato novo, mas havia contratos em vigência. Prorrogação sem número próprio não conta como contrato novo.");
  assert.equal(fraseSemContratoNovo([ano(2022, { em_vigencia: 1 }), ano(2023, { em_vigencia: 1 }), ano(2024, { em_vigencia: 1 }), ano(2025, { em_vigencia: 1 })], corte),
    "De 2022 a 2025 não houve contrato novo, mas havia contratos em vigência. Prorrogação sem número próprio não conta como contrato novo.");
  assert.equal(fraseSemContratoNovo([ano(2017, { em_vigencia: 1 }), ano(2018, { em_vigencia: 1 }), ano(2019, { em_vigencia: 1 }), ano(2022, { em_vigencia: 1 })], corte),
    "De 2017 a 2019 e em 2022 não houve contrato novo, mas havia contratos em vigência. Prorrogação sem número próprio não conta como contrato novo.");
  assert.equal(fraseSemContratoNovo([ano(2017, { em_vigencia: 1 }), ano(2020, { em_vigencia: 1 }), ano(2021, { em_vigencia: 1 }), ano(2022, { em_vigencia: 1 })], corte),
    "Em 2017 e de 2020 a 2022 não houve contrato novo, mas havia contratos em vigência. Prorrogação sem número próprio não conta como contrato novo.");
});

test("sem vigência, a página não diz que havia contrato", () => {
  assert.equal(fraseSemContratoNovo([ano(2020, { contratos: 1 }), ano(2021, { pago: 10 })], corte), "");
});

test("o ano em curso leva o aviso na frase", () => {
  assert.match(fraseSemContratoNovo([ano(2026, { em_vigencia: 1, incompleto: true })], corte), /^Em 2026 \(incompleto\) não houve/);
  assert.match(fraseSemContratoNovo([ano(2024, { em_vigencia: 1 }), ano(2025, { em_vigencia: 1 }), ano(2026, { em_vigencia: 1, incompleto: true })], corte),
    /^De 2024 a 2026 \(incompleto\) não houve/);
});

test("o ano incompleto mostra as duas datas", () => {
  const anos = [ano(2026, { incompleto: true })];
  assert.match(fraseDoAnoIncompleto(anos, corte, "2026-12-24"), /^2026 está incompleto\. Assinado: bens e serviços até 27 de dezembro e obras até 6 de dezembro\. Pago: até 24\/12\/2026\. Contratos podem/);
  assert.match(fraseDoAnoIncompleto(anos, corte, undefined), /^2026 está incompleto\. Assinado: bens e serviços até 27 de dezembro e obras até 6 de dezembro\. Contratos podem/);
  assert.match(fraseDoAnoIncompleto([ano(2026, { incompleto: true, pago: 5 })], corte, "2026-12-24"), /^2026 está incompleto, e por isso tracejado\. Assinado:/);
  assert.match(fraseDoAnoIncompleto([ano(2026, { incompleto: true, pago: 5 })], corte, "2026-12-24", false), /^2026 está incompleto\. Assinado:/);
  assert.equal(fraseDoAnoIncompleto([ano(2025)], corte, "2026-12-24"), "");
  assert.match(fraseDoAnoIncompleto(anos, mesmaData, "2026-12-24"), /^2026 está incompleto: o assinado vai até 06\/12\/2026, e o pago, até 24\/12\/2026\./);
});

test("na virada, o ano novo e o anterior aparecem como incompletos", () => {
  const virada = { ano: 2026, data: "2026-12-06", sigef: "2027-01-31", sicop: "2026-12-06" };
  assert.equal(fraseDoAnoIncompleto([ano(2026, { incompleto: true }), ano(2027, { incompleto: true })], virada, "2027-01-31"),
    "2026 está incompleto. Assinado: bens e serviços do ano inteiro e obras até 6 de dezembro. " +
    "2027 está incompleto. Assinado: bens e serviços até 31 de janeiro; obras ainda sem dados de 2027. " +
    "Pago: até 31/01/2027. Contratos podem entrar no sistema meses depois da assinatura.");
});

test("tabela: anos parados no começo, meio e fim, sozinho, com vigência, pago negativo e ano em curso", () => {
  const linhas = linhasPorAno([
    ano(2016),
    ano(2017),
    ano(2018, { contratos: 1, bens_e_servicos: 100, obras: 50.5, em_vigencia: 1 }),
    ano(2019),
    ano(2020, { em_vigencia: 1 }),
    ano(2021),
    ano(2022),
    ano(2023, { pago: -5.25 }),
    ano(2024),
    ano(2025),
    ano(2026, { incompleto: true }),
  ]);
  assert.deepEqual(linhas.map((l) => l.map(semNbsp)), [
    ["2016 a 2017", "sem contrato novo", "0", "0", "nenhum encontrado"],
    ["2018", "150,50", "1", "1", "nenhum encontrado"],
    ["2019", "sem contrato novo", "0", "0", "nenhum encontrado"],
    ["2020", "sem contrato novo", "0", "1", "nenhum encontrado"],
    ["2021 a 2022", "sem contrato novo", "0", "0", "nenhum encontrado"],
    ["2023", "sem contrato novo", "0", "0", "−5,25"],
    ["2024 a 2025", "sem contrato novo", "0", "0", "nenhum encontrado"],
    ["2026", "sem contrato novo", "0", "0", "nenhum encontrado"],
  ]);
});

test("tabela: zero pago continua linha própria e não junta com ano parado", () => {
  const linhas = linhasPorAno([ano(2021), ano(2022, { pago: 0 }), ano(2023)]);
  assert.deepEqual(linhas.map((l) => l.map(semNbsp)), [
    ["2021", "sem contrato novo", "0", "0", "nenhum encontrado"],
    ["2022", "sem contrato novo", "0", "0", "0,00"],
    ["2023", "sem contrato novo", "0", "0", "nenhum encontrado"],
  ]);
});

test("gráfico: sem pagamento desenha só assinado; uma barra só omite gráfico; pago negativo não conta barra", () => {
  // Sem pagamento e com 2 anos assinados: mostra gráfico só do assinado, com traço
  assert.deepEqual(resumoGrafico([
    ano(2020, { contratos: 1, bens_e_servicos: 100 }),
    ano(2021),
    ano(2022, { contratos: 1, bens_e_servicos: 200 }),
  ], true), { mostrar: true, desenharPago: false, temTraco: true, barras: 2 });

  // Uma barra só (assinado em 1 ano, nenhum pagamento): não mostra gráfico
  assert.deepEqual(resumoGrafico([
    ano(2020, { contratos: 1, bens_e_servicos: 100 }),
    ano(2021),
    ano(2022),
  ], true), { mostrar: false, desenharPago: false, temTraco: true, barras: 1 });

  // Uma barra de assinado e um pago negativo (sem barra): total 1 barra -> não mostra gráfico
  assert.deepEqual(resumoGrafico([
    ano(2020, { contratos: 1, bens_e_servicos: 100 }),
    ano(2021, { pago: -50 }),
  ], true), { mostrar: false, desenharPago: true, temTraco: true, barras: 1 });

  // Uma barra de assinado e uma de pago positivo: 2 barras -> mostra gráfico com pago
  assert.deepEqual(resumoGrafico([
    ano(2020, { contratos: 1, bens_e_servicos: 100, pago: 50 }),
  ], true), { mostrar: true, desenharPago: true, temTraco: false, barras: 2 });
});

test("alterações por ano terminam na soma da conta, também negativa, em um ano só ou só de prazo", () => {
  const linhas = linhasDasAlteracoes({ soma_das_alteracoes: -50.5, alteracoes_por_ano: [
    { ano: 2024, datas_das_alteracoes_de_prazo: ["2024-01-08", "2024-12-02"], valor: 100 },
    { ano: 2025, datas_das_alteracoes_de_prazo: [], valor: -150.5 }] });
  assert.deepEqual(linhas.map((l) => l.map(semNbsp)), [
    ["2024", "08/01 e 02/12", "+ 100,00"], ["2025", "nenhuma", "− 150,50"], ["Total", "", "− 50,50"]]);

  const soPrazo = linhasDasAlteracoes({ soma_das_alteracoes: 0, alteracoes_por_ano: [
    { ano: 2023, datas_das_alteracoes_de_prazo: ["2023-05-10"], valor: 0 }] });
  assert.deepEqual(soPrazo.map((l) => l.map(semNbsp)), [
    ["2023", "10/05", "0,00"], ["Total", "", "0,00"]]);
});
