import assert from "node:assert/strict";
import { test } from "node:test";
import { linhasDasAlteracoes } from "../src/partes/assinatura.ts";

const semNbsp = (s: string): string => s.replaceAll("\u00a0", " ");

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
