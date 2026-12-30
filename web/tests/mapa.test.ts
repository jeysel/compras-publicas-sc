import assert from "node:assert/strict";
import { test } from "node:test";
import { larguraCortada, montarMapa, type Retangulo } from "../src/mapa.ts";

const area = (r: Retangulo): number => (r.largura * r.altura) / 100;
const perto = (a: number, b: number, msg: string): void => assert.ok(Math.abs(a - b) < 1e-6, `${msg}: ${a} e ${b}`);

const casos: [string, number[], number[]][] = [
  ["dados parecidos com os reais", Array.from({ length: 77 }, (_, i) => 223 / (1 + i * 0.25) + 10), [1647, 422, 68]],
  ["um contrato só", [50], [10, 5, 1]],
  ["nenhum contrato grande", [], [10, 5, 1]],
  ["sem faixas", [30, 20, 10], [0, 0, 0]],
  ["um valor domina", [100_000, 10, 10, 10], [1, 1, 1]],
];

for (const [nome, grandes, faixas] of casos) {
  for (const [forma, l, a, emPe] of [["computador", 716, 470, false], ["celular", 350, 560, true]] as const) {
    test(`${nome}, no ${forma}: áreas somam 100% e nada sai da borda`, () => {
      const m = montarMapa(grandes, faixas, l, a, emPe);
      const todos = [...m.blocos, ...m.faixas];
      const total = [...grandes, ...faixas].reduce((x, y) => x + y, 0);
      perto(todos.reduce((s, r) => s + area(r), 0), 100, "soma das áreas");
      [...grandes, ...faixas].forEach((v, i) => perto(area(todos[i]!), (v / total) * 100, `área do item ${i}`));
      for (const r of todos) {
        assert.ok(r.x >= -1e-9 && r.y >= -1e-9 && r.largura >= -1e-9 && r.altura >= -1e-9);
        assert.ok(r.x + r.largura <= 100 + 1e-6 && r.y + r.altura <= 100 + 1e-6);
      }
      for (let i = 0; i < todos.length; i++) {
        for (let j = i + 1; j < todos.length; j++) {
          const [p, q] = [todos[i]!, todos[j]!];
          const x = Math.min(p.x + p.largura, q.x + q.largura) - Math.max(p.x, q.x);
          const y = Math.min(p.y + p.altura, q.y + q.altura) - Math.max(p.y, q.y);
          assert.ok(x < 1e-6 || y < 1e-6, `itens ${i} e ${j} se sobrepõem`);
        }
      }
    });
  }
}

test("sem valor nenhum, não desenha", () => {
  assert.deepEqual(montarMapa([], [], 100, 100, false), { blocos: [], faixas: [] });
});

test("nome cortado: a largura acaba nas reticências, sem sobra nem espaço antes delas", () => {
  const texto = "Secretaria de Estado";
  const larguras = Array.from(texto, (_, k) => (k + 1) * 10);
  assert.equal(larguraCortada(texto, larguras, 12, 129), 112, "Secretaria, sem a sobra");
  assert.equal(larguraCortada(texto, larguras, 12, 125), 112, "o espaço depois de Secretaria não conta");
  assert.equal(larguraCortada(texto, larguras, 12, 152), 142, "Secretaria de, sem o espaço seguinte");
  assert.equal(larguraCortada(texto, larguras, 12, 15), 12, "não cabe nem uma letra");
});
