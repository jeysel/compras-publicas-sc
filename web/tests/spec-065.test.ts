import assert from "node:assert/strict";
import { test } from "node:test";
import { recadastroAbsorveLeitura, rotuloValorPrincipal, vigencia } from "../src/frases.ts";
import { montarLinhasExecucao } from "../src/partes/execucao.ts";

test("tabela de execução mostra traço em anos futuros e traço na parcela após prazo original", () => {
  const { comEmpenhado, temParcelas, linhas } = montarLinhasExecucao(
    {
      ate: "2026-12-27",
      anos: [
        { ano: 2025, empenhado_no_ano: 500, pago_no_ano: 400 },
        { ano: 2026, empenhado_no_ano: 600, pago_no_ano: 550 },
      ],
    },
    [
      { ano: 2025, parcela: 450 },
      { ano: 2026, parcela: 450 },
      { ano: 2027, parcela: 450 },
    ],
  );
  assert.equal(comEmpenhado, true);
  assert.equal(temParcelas, true);
  assert.equal(linhas.length, 3);
  assert.deepEqual(linhas[2], {
    ano: 2027,
    rotulo: "2027",
    empenhado: "–",
    pago: "–",
    parcela: "450,00",
  });

  // Ano depois do prazo original mostra traço na parcela.
  const prorrogado = montarLinhasExecucao(
    {
      ate: "2026-12-27",
      anos: [
        { ano: 2024, empenhado_no_ano: 100, pago_no_ano: 100 },
        { ano: 2025, empenhado_no_ano: 100, pago_no_ano: 100 },
        { ano: 2026, empenhado_no_ano: 100, pago_no_ano: 100 },
      ],
    },
    [
      { ano: 2024, parcela: 100 },
      { ano: 2025, parcela: 100 },
    ],
  );
  assert.equal(prorrogado.linhas[2]?.parcela, "–");
});

test("contrato sem nenhum pagamento ainda monta a tabela com parcelas e traço em empenhado/pago", () => {
  const { comEmpenhado, temParcelas, linhas } = montarLinhasExecucao(
    { ate: "2026-12-27", anos: [] },
    [
      { ano: 2026, parcela: 6046002.19 },
      { ano: 2027, parcela: 11993428.26 },
    ],
  );
  assert.equal(comEmpenhado, true);
  assert.equal(temParcelas, true);
  assert.equal(linhas.length, 2);
  assert.equal(linhas[0]?.empenhado, "–");
  assert.equal(linhas[0]?.pago, "–");
  assert.equal(linhas[0]?.parcela, "6.046.002,19");
  assert.equal(linhas[1]?.empenhado, "–");
  assert.equal(linhas[1]?.pago, "–");
  assert.equal(linhas[1]?.parcela, "11.993.428,26");
});

test("recadastro com original alterado usa Valor na assinatura e unifica o aviso", () => {
  const recad = {
    recadastrado: true,
    origem_valor_cadeia: "primeiro_cadastro" as const,
    origem_unidade: { numero: "2020CT004883", orgao: "SEJURI", href: "/contratos/sejuri/2020ct004883" },
    leitura: { tipo: "original_alterado" as const, texto: "O valor original publicado já inclui alterações", fonte: "Portal", data: "2026-12-28" },
    conta_da_assinatura: undefined,
  };
  assert.equal(rotuloValorPrincipal(recad), "Valor na assinatura");
  assert.equal(recadastroAbsorveLeitura(recad), true);

  // Contrato comum ou maior_cadastro com original_alterado mantém "Valor original publicado".
  assert.equal(
    rotuloValorPrincipal({ recadastrado: false, origem_valor_cadeia: "maior_cadastro", leitura: recad.leitura }),
    "Valor original publicado",
  );
  assert.equal(
    recadastroAbsorveLeitura({ recadastrado: false, origem_unidade: recad.origem_unidade, leitura: recad.leitura }),
    false,
  );
});

test("renovação com valor total usa Valor do período novo e vigência do período novo", () => {
  const renov = {
    origem_valor_cadeia: "renovacao_periodo_novo" as const,
    inicio: "2023-07-10",
    fim_na_assinatura: "2027-07-09",
    inicio_periodo_novo: "2026-07-10",
    fim_periodo_novo: "2027-07-09",
    recadastrado: false,
    leitura: undefined,
  };
  assert.equal(rotuloValorPrincipal(renov), "Valor do período novo");
  assert.equal(vigencia(renov), "1 ano, de 10/07/2026 a 09/07/2027");
});
