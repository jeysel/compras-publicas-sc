// Números, datas e dinheiro em português. Funções puras, cobertas em tests/.

const NBSP = "\u00a0";

const inteiro = new Intl.NumberFormat("pt-BR", { maximumFractionDigits: 0 });
const umaCasa = new Intl.NumberFormat("pt-BR", { minimumFractionDigits: 1, maximumFractionDigits: 1 });
const ateUmaCasa = new Intl.NumberFormat("pt-BR", { maximumFractionDigits: 1 });
const centavos = new Intl.NumberFormat("pt-BR", { minimumFractionDigits: 2, maximumFractionDigits: 2 });

export const numero = (n: number): string => inteiro.format(n);

export const contar = (n: number, um: string, varios: string): string => `${numero(n)} ${n === 1 ? um : varios}`;

function menos(n: number): string {
  return n < 0 ? "−" : "";
}

/** R$ 223,1 mi, R$ 5 bi, R$ 47,6 mil. */
export function reais(n: number): string {
  const v = Math.abs(n);
  const s = `${menos(n)}R$${NBSP}`;
  if (v >= 999_950_000) return `${s}${ateUmaCasa.format(v / 1e9)}${NBSP}bi`;
  if (v >= 999_950) return `${s}${ateUmaCasa.format(v / 1e6)}${NBSP}mi`;
  if (v >= 10_000) return `${s}${ateUmaCasa.format(v / 1e3)}${NBSP}mil`;
  return `${s}${centavos.format(v)}`;
}

/** R$ 5 bilhões, R$ 1,6 bilhão, R$ 422,2 milhões. */
export function reaisPorExtenso(n: number): string {
  const v = Math.abs(n);
  const escreve = (x: number, um: string, varios: string): string => {
    const r = Math.round(x * 10) / 10;
    return `${menos(n)}R$${NBSP}${ateUmaCasa.format(r)}${NBSP}${r < 2 ? um : varios}`;
  };
  if (v >= 999_950_000) return escreve(v / 1e9, "bilhão", "bilhões");
  if (v >= 999_950) return escreve(v / 1e6, "milhão", "milhões");
  return reais(n);
}

/** Verdadeiro quando o número por extenso pede verbo no plural ("R$ 2,1 bilhões vêm"; "R$ 1,4 bilhão vem"). */
export function valorPlural(n: number): boolean {
  const v = Math.abs(n);
  if (v >= 999_950_000) return Math.round((v / 1e9) * 10) / 10 >= 2;
  if (v >= 999_950) return Math.round((v / 1e6) * 10) / 10 >= 2;
  return v >= 2;
}

/** Valor inteiro, com centavos, para a ficha do contrato. */
export const reaisExatos = (n: number): string => `${menos(n)}R$${NBSP}${centavos.format(Math.abs(n))}`;

/** 1.496 mi: milhões sem casa decimal e com a unidade sempre escrita. */
export const milhoes = (n: number): string => `${inteiro.format(n / 1e6)}${NBSP}mi`;

/** R$ 223 mi, para o bloco do mapa. */
export const reaisCurto = (n: number): string => `R$${NBSP}${inteiro.format(n / 1e6)}${NBSP}mi`;

export const comSinal = (n: number): string => (n > 0 ? `+${NBSP}${reais(n)}` : reais(n));

export function porcento(parte: number, todo: number): string {
  if (todo === 0) return "0%";
  const p = (parte / todo) * 100;
  return `${p !== 0 && Math.abs(p) < 10 ? ateUmaCasa.format(p) : inteiro.format(p)}%`;
}

export interface Escala {
  divisor: number;
  unidade: string;
  escrever: (n: number) => string;
}

/** Zero é "0"; o que não chega a uma casa é "<0,1", para não parecer zero. */
const naEscala = (n: number): string => (n === 0 ? "0" : n > 0 && n < 0.05 ? "<0,1" : umaCasa.format(n));

/** Uma unidade só por gráfico, escolhida pelo maior valor. */
export function escala(maior: number): Escala {
  if (maior >= 1e9) return { divisor: 1e9, unidade: "R$ bilhões", escrever: (n) => naEscala(n / 1e9) };
  if (maior >= 1e6) return { divisor: 1e6, unidade: "R$ milhões", escrever: (n) => naEscala(n / 1e6) };
  return { divisor: 1e3, unidade: "R$ mil", escrever: (n) => naEscala(n / 1e3) };
}

const MESES = [
  "janeiro", "fevereiro", "março", "abril", "maio", "junho",
  "julho", "agosto", "setembro", "outubro", "novembro", "dezembro",
];

/** AAAA-MM-DD para DD/MM/AAAA, sem passar por fuso horário. */
export function data(iso: string): string {
  const [a, m, d] = iso.split("-");
  return a && m && d ? `${d}/${m}/${a}` : "";
}

/** 6 de dezembro. */
export function diaMes(iso: string): string {
  const [, m, d] = iso.split("-");
  const dia = Number(d);
  return `${dia === 1 ? "1º" : dia} de ${MESES[Number(m) - 1] ?? ""}`;
}

export function raizCNPJ(raiz: string): string {
  return raiz.replace(/^(\d{2})(\d{3})(\d{3})$/, "$1.$2.$3");
}
