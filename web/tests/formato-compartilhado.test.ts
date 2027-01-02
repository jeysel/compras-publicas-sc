// Specs 070 e 072: as páginas de empresa, órgão, ramo e ano são escritas em Go, e as outras, aqui. Os dois lados leem os mesmos casos.
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { after, test } from "node:test";
import { contar, data, diaMes, escala, numero, porcento, raizCNPJ, reais, reaisExatos, reaisPorExtenso } from "../src/formato.ts";
import { comparacao, comPeriodo, nomeDoAno, periodoPorExtenso, tituloAnual, avisoSistemaFaltando } from "../src/frases.ts";
import { dinheiro } from "../src/partes/contratos.ts";

const casos = JSON.parse(readFileSync(new URL("../../api/internal/webpages/testdata/formato.json", import.meta.url), "utf8"));
const igual = (veio: string, quero: string, caso: unknown): void => assert.equal(veio.replaceAll("\u00a0", " "), quero, JSON.stringify(caso));

const fuso = process.env.TZ;
after(() => { if (fuso === undefined) delete process.env.TZ; else process.env.TZ = fuso; });

for (const tz of ["America/Sao_Paulo", "UTC", "Pacific/Kiritimati"]) {
  test(`números, dinheiro e datas iguais aos do servidor, em ${tz}`, () => {
    process.env.TZ = tz;
    const simples: Record<string, (v: never) => string> = {
      numero, reais, reais_exatos: reaisExatos, reais_por_extenso: reaisPorExtenso, dinheiro, data, dia_mes: diaMes, raiz_cnpj: raizCNPJ,
      contar: (n: number) => contar(n, "contrato", "contratos"),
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
    for (const [parte, todo, sai] of casos.porcento) igual(porcento(parte, todo), sai, [parte, todo]);
    for (const [corte, ano, extenso, nome, aviso] of casos.ano_do_corte) {
      const c = casos.cortes[corte];
      assert.deepEqual([periodoPorExtenso(c, ano), nomeDoAno(ano, c), avisoSistemaFaltando(c, ano)], [extenso, nome, aviso], `${corte} ${ano}`);
    }
    for (const [anos, sai] of casos.titulo_anual) {
      igual(tituloAnual(anos.map(([ano, bens_e_servicos, obras, incompleto]: never[]) => ({ ano, bens_e_servicos, obras, contratos: 1, incompleto }))), sai, anos);
    }
  });
}
