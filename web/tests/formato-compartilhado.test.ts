// Spec 070: a página da empresa é escrita em Go e as outras, aqui. Os dois lados leem os mesmos casos.
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { after, test } from "node:test";
import { contar, data, diaMes, escala, numero, raizCNPJ, reais, reaisExatos } from "../src/formato.ts";
import { comparacao, comPeriodo, semPrazo } from "../src/frases.ts";
import { dinheiro } from "../src/partes/contratos.ts";
import { fraseDoAnoIncompleto, fraseSemContratoNovo, linhasPorAno, resumoGrafico } from "../src/partes/por-ano.ts";

const casos = JSON.parse(readFileSync(new URL("../../api/internal/webpages/testdata/formato.json", import.meta.url), "utf8"));
const igual = (veio: string, quero: string, caso: unknown): void => assert.equal(veio.replaceAll("\u00a0", " "), quero, JSON.stringify(caso));

const fuso = process.env.TZ;
after(() => { if (fuso === undefined) delete process.env.TZ; else process.env.TZ = fuso; });

for (const tz of ["America/Sao_Paulo", "UTC", "Pacific/Kiritimati"]) {
  test(`números, dinheiro e datas iguais aos do servidor, em ${tz}`, () => {
    process.env.TZ = tz;
    const simples: Record<string, (v: never) => string> = {
      numero, reais, reais_exatos: reaisExatos, dinheiro, data, dia_mes: diaMes, raiz_cnpj: raizCNPJ,
      contar: (n: number) => contar(n, "contrato", "contratos"), sem_prazo: (n: number) => semPrazo({ prazo_nao_confirmado: n }),
    };
    for (const [nome, f] of Object.entries(simples)) {
      assert.ok(casos[nome].length > 0, nome);
      for (const [entra, sai] of casos[nome]) igual(f(entra as never), sai, [nome, entra]);
    }
    for (const [maior, v, unidade, sai] of casos.escala) {
      assert.equal(escala(maior).unidade, unidade);
      igual(escala(maior).escrever(v), sai, [maior, v]);
    }
    for (const [valor, antes, sai] of casos.comparacao) {
      igual(comparacao({ valor, valor_anterior: antes, contratos: 1, contratos_anterior: 1 }, 2026), sai, [valor, antes]);
    }
    for (const [corte, ano, sai] of casos.com_periodo) igual(comPeriodo("", casos.cortes[corte], ano).trim(), sai, [corte, ano]);
  });
}

test("por ano: linhas, frases e barras iguais às do servidor", () => {
  for (const c of casos.por_ano) {
    const anos = c.anos.map(([ano, bens_e_servicos, obras, contratos, em_vigencia, pago, incompleto]: never[]) =>
      ({ ano, bens_e_servicos, obras, contratos, em_vigencia, pago, incompleto }));
    const corte = casos.cortes[c.corte];
    const g = resumoGrafico(anos, c.pago_ate !== null);
    assert.deepEqual(linhasPorAno(anos), c.linhas, c.nome);
    assert.equal(g.barras, c.barras, c.nome);
    assert.equal(fraseSemContratoNovo(anos, corte), c.sem_novo, c.nome);
    assert.equal(fraseDoAnoIncompleto(anos, corte, c.pago_ate ?? undefined, g.mostrar), c.incompleto, c.nome);
  }
});
