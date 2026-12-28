// Títulos que afirmam algo, gerados dos dados. Cada função devolve um texto
// neutro quando a afirmação não vale. Funções puras, cobertas em tests/.

import { data, diaMes, numero, porcento, reaisPorExtenso } from "./formato.ts";
import type { Ano, AnoResumo, Corte, Ficha, Home, OrgaoHome, Periodo } from "./tipos.ts";

const ESTAVEL = 0.02;

export type Rumo = "alta" | "queda" | "estavel" | "sem-base";

export function rumo(p: Periodo): Rumo {
  if (p.valor_anterior <= 0) return "sem-base";
  const v = p.valor / p.valor_anterior - 1;
  if (Math.abs(v) < ESTAVEL) return "estavel";
  return v > 0 ? "alta" : "queda";
}

/** "39% a mais que em 2025", "o dobro"... sempre em relação ao mesmo período. */
export function comparacao(p: Periodo, ano: number): string {
  const variacao = Math.round(Math.abs(p.valor / p.valor_anterior - 1) * 100);
  switch (rumo(p)) {
    case "alta":
      return variacao >= 1000 ? `mais de dez vezes o valor de ${ano - 1}` : `${numero(variacao)}% a mais que em ${ano - 1}`;
    case "queda":
      return `${numero(variacao)}% a menos que em ${ano - 1}`;
    case "estavel":
      return `quase o mesmo que em ${ano - 1}`;
    case "sem-base":
      return "";
  }
}

export function manchete(h: Home): string {
  const c = comparacao(h.total, h.corte.ano);
  return `O Estado contratou ${reaisPorExtenso(h.total.valor)}${c === "" ? "" : `, ${c}`}`;
}

export function periodoPorExtenso(corte: { ano: number; data: string }): string {
  return `1º de janeiro a ${diaMes(corte.data)} de ${corte.ano}`;
}

/** Pergunta que leva à explicação do corte; vazia quando os dois sistemas têm a mesma data. */
export function perguntaDoCorte(corte: Pick<Corte, "data" | "sigef" | "sicop">): string {
  return corte.sigef === "" || corte.sicop === "" || corte.sigef === corte.sicop ? "" : `Por que até ${diaMes(corte.data)}?`;
}

/** Quando os destaques foram conferidos; com datas diferentes, diz a mais recente. */
export function conferidos(datas: string[]): string {
  const ultima = datas.reduce((a, b) => (b > a ? b : a), "");
  return `Conferidos na fonte indicada${datas.every((d) => d === ultima) ? "" : ", o último"} em ${data(ultima)}.`;
}

/** Que parte da mudança veio de obras; vazio quando não dá para afirmar. */
export function parteDasObras(total: Periodo, obras: Periodo): string {
  const r = rumo(total);
  if (r !== "alta" && r !== "queda") return "";
  const parte = (obras.valor - obras.valor_anterior) / (total.valor - total.valor_anterior);
  const oque = r === "alta" ? "do aumento" : "da queda";
  const todo = r === "alta" ? "todo o aumento" : "toda a queda";
  if (parte > 1 || parte < 0.5) return "";
  if (parte >= 0.9) return `Quase ${todo} veio de obras.`;
  if (parte >= 2 / 3) return `Mais de dois terços ${oque} vieram de obras.`;
  if (parte >= 0.6) return `Quase dois terços ${oque} vieram de obras.`;
  return `Mais da metade ${oque} veio de obras.`;
}

export function apoio(h: Home): string {
  const t = h.total;
  const ano = h.corte.ano;
  const frases = [`Foram ${numero(t.contratos)} contratos.`];
  if (t.valor_anterior > 0) {
    frases.push(
      `No mesmo período de ${ano - 1}, foram ${numero(t.contratos_anterior)}, somando ${reaisPorExtenso(t.valor_anterior)}.`,
    );
  }
  frases.push(parteDasObras(t, h.obras));
  return frases.filter((f) => f !== "").join(" ");
}

export function tituloMapa(h: Home): string {
  const g = h.faixas.find((f) => f.chave === "a-partir-de-10-milhoes");
  if (!g || g.contratos === 0) return `Os contratos de ${h.corte.ano}, por tamanho`;
  const verbo = g.contratos === 1 ? "contrato concentra" : "contratos concentram";
  return `${numero(g.contratos)} ${verbo} ${porcento(g.valor, h.total.valor)} do valor`;
}

export function tituloAnual(anos: Ano[]): string {
  const soma = (a: Ano): number => a.bens_e_servicos + a.obras;
  const maior = anos.reduce<Ano | undefined>((m, a) => (m === undefined || soma(a) > soma(m) ? a : m), undefined);
  const ultimo = anos.at(-1);
  if (maior === undefined || ultimo === undefined || soma(maior) <= 0 || anos.length < 2) return "Valor contratado por ano";
  const verbo = maior === ultimo ? (maior.incompleto ? "já é" : "é") : "ainda é";
  const obras = maior.obras > soma(maior) / 2 ? "; mais da metade veio de obras" : "";
  return `${maior.ano} ${verbo} o ano de maior valor${obras}`;
}

const inicial = (s: string): string => s.charAt(0).toUpperCase() + s.slice(1);

export function tituloOrgaos(orgaos: OrgaoHome[], ano: number): string {
  const [um, dois] = orgaos;
  const neutro = `Órgãos que mais contratam em ${ano}`;
  if (um === undefined || um.frase === "") return neutro;
  const primeiro = um.posicao_anterior === 1
    ? `${inicial(um.frase)} é quem mais contrata`
    : `${inicial(um.frase)} passou a ser quem mais contrata`;
  if (dois === undefined || dois.frase === "" || dois.posicao_anterior === 1 || dois.posicao_anterior === 2) return primeiro;
  return `${primeiro}; ${dois.frase} subiu para o 2º lugar`;
}

export function aberturaOrgaos(nome: string, frase: string, valor: number, ano: number): string {
  if (nome === "" || valor <= 0) return "Órgãos do Governo do Estado";
  const quando = ano === 0 ? "desde 2016" : `em ${ano}`;
  return frase === "" ? `${nome}: ${reaisPorExtenso(valor)} ${quando}` : `${inicial(frase)} foi quem mais contratou ${quando}`;
}

export function aberturaFornecedores(dez: number, total: number, ano: number): string {
  if (total <= 0 || dez <= 0) return "Empresas que contratam com o Estado";
  const quando = ano === 0 ? "desde 2016" : `em ${ano}`;
  return `As 10 maiores empresas somam ${porcento(dez, total)} do valor contratado ${quando}`;
}

/**
 * As obras chegam em cargas menos frequentes que os pagamentos. No ano em curso,
 * parte do que já foi pago é de obras que ainda não estão na base.
 */
export function avisoDasObras(d: Pick<AnoResumo, "ano" | "pago_ate" | "obras_fora_da_base"> & { corte: Pick<Corte, "ano" | "sicop"> }): string {
  if (!d.obras_fora_da_base || !d.pago_ate || d.ano !== d.corte.ano || d.corte.sicop === "") return "";
  return `Obras com dados até ${data(d.corte.sicop)}. Há pagamentos de obras que ainda não estão na base.`;
}

const dias = (de: string, ate: string): number => (Date.parse(ate) - Date.parse(de)) / 86_400_000;

/**
 * O valor atual soma mais de uma vigência? Só quando as datas mostram a
 * prorrogação e o valor cresceu junto com o prazo. Em obra o prazo maior não
 * repete o serviço, então a frase não vale.
 */
export function somaVariosAnos(d: Pick<Ficha, "tipo" | "inicio" | "fim" | "fim_atual" | "valor_original" | "valor_atual" | "diferenca" | "leitura">): boolean {
  if (d.tipo === "obra" || d.tipo === "ata" || d.leitura?.tipo === "alteracao_unica" || d.leitura?.tipo === "original_alterado") return false;
  if (!d.inicio || !d.fim || !d.fim_atual || !d.valor_original || !d.valor_atual || (d.diferenca ?? 0) <= 0) return false;
  const antes = dias(d.inicio, d.fim);
  const agora = dias(d.inicio, d.fim_atual);
  if (antes <= 0 || agora - antes < 180 || agora < 700) return false;
  return d.valor_atual / d.valor_original - 1 >= (agora / antes - 1) / 2;
}

/** De onde veio o ramo de um contrato (spec 056). */
export function origemDoRamo(d: Pick<Ficha, "ramo_origem" | "classificacao">): string {
  const oficial = `Classificação do Estado: ${d.classificacao?.nome ?? ""}`;
  switch (d.ramo_origem) {
    case "oficial": return oficial;
    case "oficial_e_texto": return `${oficial}. O texto do contrato também foi usado para definir o ramo`;
    case "obra": return "Registro do sistema de obras do Estado";
    case "texto": return "Classificação automática pelo texto do contrato";
  }
}
