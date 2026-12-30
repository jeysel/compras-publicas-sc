import { h } from "../dom.ts";
import { contar, escala, numero, reaisPorExtenso } from "../formato.ts";
import { comPeriodo, duasDatas, periodoDoAno, nomeDoAno } from "../frases.ts";
import type { Ano, Corte } from "../tipos.ts";
import { dadosEmTabela, quadro } from "./tabela.ts";

export const legenda = (): HTMLElement =>
  h("div", { class: "legenda" },
    h("span", {}, h("i", { class: "cor-bens", "aria-hidden": "true" }), "Bens e serviços"),
    h("span", {}, h("i", { class: "cor-obras", "aria-hidden": "true" }), "Obras"));

const total = (a: Ano): number => a.bens_e_servicos + a.obras;

/** Preenche os anos sem contrato, para o eixo não pular nenhum. */
export function completarAnos(anos: readonly Ano[], corte: Corte): Ano[] {
  const primeiro = anos[0]?.ano ?? corte.ano;
  return Array.from({ length: corte.ano - primeiro + 1 }, (_, i) => {
    const ano = primeiro + i;
    return anos.find((a) => a.ano === ano) ?? { ano, bens_e_servicos: 0, obras: 0, contratos: 0, incompleto: ano === corte.ano };
  });
}

/** O período do ano em curso, para o leitor de tela e para a legenda da tabela. */
export const rotuloIncompleto = (corte: Corte): string => comPeriodo(`${corte.ano}, incompleto`, corte);

/** Por que a barra do ano em curso é tracejada. */
export const notaDoTracejado = (corte: Corte): string =>
  `${corte.ano} está tracejado porque ${duasDatas(corte) ? "ainda está incompleto: " : "vai só "}${periodoDoAno(corte)}. ` +
  "Contratos podem entrar no sistema meses depois da assinatura, então o total ainda deve subir.";

/** Barras por ano, obras sobre bens e serviços; ano incompleto tracejado. */
export function graficoAnual(titulo: string, dados: readonly Ano[], corte: Corte): HTMLElement {
  const anos = completarAnos(dados, corte);
  const maior = Math.max(...anos.map(total), 1);
  const e = escala(maior);
  const pico = anos.find((a) => total(a) === maior);
  const ultimo = anos.at(-1);
  const altura = (v: number): string => `height:${((v / maior) * 227).toFixed(1)}px`;
  const realce = (a: Ano): string => (a === pico || a === ultimo ? " realce" : "");
  const resumo = `Barras por ano, de ${anos[0]?.ano} a ${ultimo?.ano}, em ${e.unidade}.` +
    (pico ? ` O maior é ${pico.ano}, com ${e.escrever(total(pico))}.` : "") +
    (ultimo?.incompleto ? ` ${rotuloIncompleto(corte)}. Soma ${e.escrever(total(ultimo))}.` : "");

  return h("div", { class: "grafico" },
    h("h2", {}, titulo),
    h("p", { class: "nota" }, `Valor na assinatura, em ${e.unidade}, por ano. `, h("a", { href: "/metodologia#valores" }, "Como calculamos")),
    legenda(),
    h("div", { class: "barras-anos", role: "group", "aria-label": resumo }, ...anos.map((a) => {
      const soma = total(a);
      const rotulo = `${a.incompleto ? `${rotuloIncompleto(corte)}. Soma` : `${a.ano}:`} ${reaisPorExtenso(soma)} em ${contar(a.contratos, "contrato", "contratos")}. Ver contratado e pago`;
      return h("a", {
        href: `/anos/${a.ano}`,
        class: `coluna-ano${realce(a)}${a.incompleto ? " incompleto" : ""}`,
        "aria-label": rotulo,
      },
      h("span", { class: `barra-ano${realce(a)}${a.incompleto ? " incompleto" : ""}`, "aria-hidden": "true" },
        h("b", {}, e.escrever(soma)),
        a.obras > 0 && h("i", { class: "cor-obras", style: altura(a.obras) }),
        a.bens_e_servicos > 0 && h("i", { class: "cor-bens", style: altura(a.bens_e_servicos) })),
      h("span", { class: "ano-rotulo", "aria-hidden": "true" }, h("span", { class: "sec" }, String(a.ano).slice(0, 2)), String(a.ano).slice(2)));
    })),
    h("p", { class: "nota" }, "Mostra contratos novos, no ano da assinatura. Prorrogação sem número próprio não aparece aqui."),
    h("p", { class: "nota" }, h("a", { href: `/anos/${corte.ano}` }, "Ver contratado e pago por ano de assinatura")),
    ultimo?.incompleto === true && h("p", { class: "nota" },
      notaDoTracejado(corte)),
    dadosEmTabela(quadro(`Valor na assinatura, em ${e.unidade}. ${rotuloIncompleto(corte)}.`,
      ["Ano", "Bens e serviços", "Obras", "Total", "Contratos"],
      anos.map((a) => [nomeDoAno(a.ano, corte),
        e.escrever(a.bens_e_servicos), e.escrever(a.obras), e.escrever(total(a)), numero(a.contratos)]))));
}
