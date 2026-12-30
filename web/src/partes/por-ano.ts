// Assinado e pago por ano, na página da empresa e do órgão (specs 059 e 060).
import { h, link, type Filho } from "../dom.ts";
import { contar, data, escala, numero, reais, reaisExatos } from "../formato.ts";
import { anoIncompleto, duasDatas, periodoDoAno, nomeDoAno } from "../frases.ts";
import type { AssinadoPagoAno, Corte, Pago } from "../tipos.ts";
import { quadro } from "./tabela.ts";

export const SEM_CONTRATO = "sem contrato novo";
export const SEM_PAGAMENTO = "nenhum encontrado";
export const LEGENDA_TRACO = "– sem contrato novo ou sem pagamento encontrado";

const assinado = (a: AssinadoPagoAno): number => a.bens_e_servicos + a.obras;

const lista = new Intl.ListFormat("pt-BR");

/** Anos sem contrato novo em que havia contrato em vigência; junta 3 ou mais seguidos (spec 060). */
export function fraseSemContratoNovo(anos: readonly AssinadoPagoAno[], corte: Pick<Corte, "ano">): string {
  const sem = anos.filter((a) => a.contratos === 0 && a.em_vigencia > 0);
  if (sem.length === 0) return "";
  const nome = (a: AssinadoPagoAno): string => nomeDoAno(a.ano, corte);
  const grupos: AssinadoPagoAno[][] = [];
  for (const a of sem) {
    const ultimo = grupos.at(-1);
    if (ultimo && ultimo.at(-1)!.ano + 1 === a.ano) ultimo.push(a);
    else grupos.push([a]);
  }
  const temIntervalo = grupos.some((g) => g.length >= 3);
  const inicio = !temIntervalo
    ? `Em ${lista.format(sem.map(nome))}`
    : (() => {
      const partes = grupos.flatMap((g) => (g.length >= 3
        ? [`de ${nome(g[0]!)} a ${nome(g.at(-1)!)}`]
        : g.map((a) => `em ${nome(a)}`)));
      const texto = lista.format(partes);
      return `${texto.slice(0, 1).toUpperCase()}${texto.slice(1)}`;
    })();
  return `${inicio} não houve contrato novo, mas havia contratos em vigência. Prorrogação sem número próprio não conta como contrato novo.`;
}

/**
 * As datas do ano em curso: o assinado e o pago param em dias diferentes. Na virada, o ano
 * novo também está incompleto, e cada um tem a sua frase.
 */
export function fraseDoAnoIncompleto(anos: readonly AssinadoPagoAno[], corte: Pick<Corte, "ano" | "data" | "sigef" | "sicop">, pagoAte: string | undefined, comGrafico = true): string {
  const frases = anos.filter((a) => a.incompleto).map((a) => {
    const temBarra = comGrafico && (assinado(a) > 0 || (a.pago ?? 0) > 0);
    const inicio = `${a.ano} está incompleto${temBarra ? ", e por isso tracejado" : ""}`;
    return duasDatas(corte)
      ? `${inicio}. Assinado: ${periodoDoAno(corte, a.ano)}.`
      : `${inicio}: o assinado vai até ${data(corte.data)}${pagoAte === undefined ? "" : `, e o pago, até ${data(pagoAte)}`}.`;
  });
  if (frases.length === 0) return "";
  if (duasDatas(corte) && pagoAte !== undefined) frases.push(`Pago: até ${data(pagoAte)}.`);
  return `${frases.join(" ")} Contratos podem entrar no sistema meses depois da assinatura.`;
}

/** Sem o R$: a legenda da tabela já diz "em reais", e cabe no celular. */
const semCifrao = (v: number): string => reaisExatos(v).replace("R$\u00a0", "");

const parado = (a: AssinadoPagoAno): boolean =>
  !a.incompleto && a.contratos === 0 && a.em_vigencia === 0 && a.pago === null;

interface LinhaTabela {
  rotulo: string;
  ano: AssinadoPagoAno;
  agrupado: boolean;
}

function agruparTabela(anos: readonly AssinadoPagoAno[]): LinhaTabela[] {
  const out: LinhaTabela[] = [];
  let i = 0;
  while (i < anos.length) {
    const a = anos[i]!;
    if (!parado(a)) {
      out.push({ rotulo: String(a.ano), ano: a, agrupado: false });
      i++;
      continue;
    }
    let j = i;
    while (j + 1 < anos.length && parado(anos[j + 1]!)) j++;
    out.push({
      rotulo: j > i ? `${a.ano} a ${anos[j]!.ano}` : String(a.ano),
      ano: a,
      agrupado: j > i,
    });
    i = j + 1;
  }
  return out;
}

/** Linhas da tabela: junta anos seguidos parados (sem contrato novo, vigência ou pagamento);
 * nunca junta o ano em curso nem anos com vigência ou pagamento (spec 060). */
export function linhasPorAno(anos: readonly AssinadoPagoAno[]): string[][] {
  return agruparTabela(anos).map(({ rotulo, ano: a }) => [
    rotulo,
    a.contratos === 0 ? SEM_CONTRATO : semCifrao(assinado(a)),
    numero(a.contratos),
    numero(a.em_vigencia),
    a.pago === null ? SEM_PAGAMENTO : semCifrao(a.pago),
  ]);
}

export interface ResumoGrafico {
  mostrar: boolean;
  desenharPago: boolean;
  temTraco: boolean;
  barras: number;
}

/** Decide o que entra no gráfico: sem pagamento, desenha só o assinado; com até 1 barra,
 * omite o gráfico porque a tabela basta (spec 060). */
export function resumoGrafico(anos: readonly AssinadoPagoAno[], comPago: boolean): ResumoGrafico {
  const desenharPago = comPago && anos.some((a) => a.pago !== null);
  const barras = anos.reduce((n, a) =>
    n + (a.contratos > 0 && assinado(a) > 0 ? 1 : 0) + (desenharPago && (a.pago ?? 0) > 0 ? 1 : 0), 0);
  const temTraco = anos.some((a) => a.contratos === 0 || (desenharPago && a.pago === null));
  return { mostrar: barras > 1, desenharPago, temTraco, barras };
}

/** Duas colunas por ano (ou só o assinado, se não houver pagamento), com traço "–" na base
 * quando falta barra (spec 060). */
function grafico(anos: readonly AssinadoPagoAno[], resumo: ResumoGrafico): Filho {
  if (!resumo.mostrar) return null;
  const { desenharPago, temTraco } = resumo;
  const maior = Math.max(...anos.flatMap((a) => [assinado(a), desenharPago ? a.pago ?? 0 : 0]), 1);
  const e = escala(maior);
  const comObras = anos.some((a) => a.obras > 0);
  const comBens = anos.some((a) => a.bens_e_servicos > 0);
  const barra = (classe: string, nome: string, a: AssinadoPagoAno, v: number): Filho =>
    v > 0 && h("i", { class: classe, style: `height:${((v / maior) * 227).toFixed(1)}px`, title: `${nome} em ${a.ano}: ${reaisExatos(v)}` });
  const rotulo = (v: number): HTMLElement => h("b", {}, v < 0 ? reais(v) : e.escrever(v));
  const traco = (): HTMLElement => h("span", { class: "traco", "aria-hidden": "true" }, "–");
  const legenda = (classe: string, nome: string): HTMLElement => h("span", {}, h("i", { class: classe, "aria-hidden": "true" }), nome);
  const descricao = desenharPago
    ? `Duas barras por ano, assinado e pago, de ${anos[0]?.ano} a ${anos.at(-1)?.ano}. Os valores estão na tabela abaixo.`
    : `Valor assinado por ano, de ${anos[0]?.ano} a ${anos.at(-1)?.ano}. Os valores estão na tabela abaixo.`;
  return h("div", { class: "grafico por-ano" },
    h("div", { class: "legenda" },
      comBens && legenda("cor-bens", comObras ? "Assinado, bens e serviços" : "Assinado em bens e serviços"),
      comObras && legenda("cor-obras", comBens ? "Assinado, obras" : "Assinado em obras"),
      desenharPago && legenda("cor-pago", "Pago"),
      temTraco && h("span", {}, LEGENDA_TRACO)),
    h("p", { class: "nota" }, `Em ${e.unidade}`),
    h("div", { role: "img", "aria-label": descricao },
      h("div", { class: "barras" }, ...anos.map((a) =>
        h("div", { class: `par-ano${a.incompleto ? " incompleto" : ""}` },
          h("div", { class: "barra-ano" }, ...(a.contratos === 0 ? [traco()] : [
            rotulo(assinado(a)),
            barra("cor-obras", "Assinado em obras", a, a.obras),
            barra("cor-bens", "Assinado em bens e serviços", a, a.bens_e_servicos)])),
          desenharPago && h("div", { class: "barra-ano" }, ...(a.pago === null ? [traco()] : [
            rotulo(a.pago),
            barra("cor-pago", "Pago", a, a.pago)]))))),
      h("div", { class: "anos" }, ...anos.map((a) =>
        h("span", {}, h("span", { class: "sec" }, String(a.ano).slice(0, 2)), String(a.ano).slice(2))))));
}

/** Gráfico e tabela em uma seção só. `limite` diz o que o pago não cobre. */
export function secaoPorAno(
  publicados: readonly AssinadoPagoAno[],
  pago: Pago | undefined,
  corte: Corte,
  limite: string,
  avisoPagamento?: string,
): Filho {
  if (publicados.length === 0) return null;
  // A tabela só marca o ano da página inicial; na virada, o ano novo também está incompleto.
  const anos = publicados.map((a) => ({ ...a, incompleto: a.incompleto || anoIncompleto(a.ano, corte) }));
  const comPago = pago !== undefined;
  const resumo = resumoGrafico(anos, comPago);
  const semNovo = fraseSemContratoNovo(anos, corte);
  const incompleto = fraseDoAnoIncompleto(anos, corte, pago?.ate, resumo.mostrar);
  const forte = (s: string): HTMLElement => h("strong", {}, s);
  const recortar = (linha: Filho[]): Filho[] => (comPago ? linha : linha.slice(0, 4));
  const algumPago = anos.some((a) => a.pago !== null);
  // No celular, a quantidade de contratos novos vai para baixo do valor assinado.
  const grupos = agruparTabela(anos);
  const textos = linhasPorAno(anos);
  const linhas: Filho[][] = grupos.map(({ ano: a }, i) => {
    const [ano = "", valor = "", ...resto] = textos[i] ?? [];
    return recortar([
      a.incompleto ? h("span", {}, ano, h("span", { class: "sub" }, "incompleto")) : ano,
      a.contratos > 0 ? h("span", {}, valor, h("span", { class: "sub so-estreito" }, contar(a.contratos, "contrato novo", "contratos novos"))) : valor,
      ...resto]);
  });
  linhas.push(recortar([forte("Total"), forte(semCifrao(anos.reduce((s, a) => s + Math.round(assinado(a) * 100), 0) / 100)), "", "",
    forte(algumPago && pago ? semCifrao(pago.total) : SEM_PAGAMENTO)]));
  const tabela = quadro("Valores em reais. Um contrato em vigência aparece em cada ano em que vigora, por isso essa coluna não tem total.",
    recortar(["Ano", "Assinado", "Contratos novos", "Contratos em vigência", "Pago"]) as string[], linhas);
  tabela.classList.add("tabela-por-ano");
  return h("section", { class: "bloco-pagina" },
    h("h2", {}, "Assinado e pago por ano"),
    h("p", {}, "Assinado é o valor dos contratos novos, no ano da assinatura. Pago é o que saiu em cada ano, também de contratos assinados antes. ",
      link("/metodologia#por-ano", "Como calculamos")),
    semNovo !== "" && h("p", { class: "observacao" }, semNovo),
    avisoPagamento !== undefined && avisoPagamento !== "" && h("p", { class: "observacao" }, avisoPagamento),
    grafico(anos, resumo),
    incompleto !== "" && h("p", { class: "nota" }, incompleto),
    tabela,
    pago && h("p", {}, ...algumPago
      ? [forte(`Pago nesses contratos até ${data(pago.ate)}: ${reais(pago.total)}. `), limite]
      : [`Nenhum pagamento encontrado nesses contratos até ${data(pago.ate)}. Isso não quer dizer que nada foi pago.`]));
}
