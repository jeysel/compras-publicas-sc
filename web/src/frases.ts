// Títulos que afirmam algo, gerados dos dados. Cada função devolve um texto
// neutro quando a afirmação não vale. Funções puras, cobertas em tests/.

import { contar, data, diaMes, numero, porcento, reaisExatos, reaisPorExtenso, valorPlural } from "./formato.ts";
import type { Ano, AnoResumo, BensServicos, Corte, Ficha, Home, OrgaoHome, Periodo } from "./tipos.ts";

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

type Datas = Pick<Corte, "ano" | "data" | "sigef" | "sicop">;

const anoDe = (iso: string): number => Number(iso.slice(0, 4));

/** Os dois sistemas têm data, e elas são diferentes. */
export const duasDatas = (corte: Pick<Corte, "sigef" | "sicop">): boolean =>
  corte.sigef !== "" && corte.sicop !== "" && corte.sigef !== corte.sicop;

/** O ano em curso e, na virada, o ano novo que ainda não chegou à página inicial. */
export const anoIncompleto = (ano: number, corte: Pick<Corte, "ano">): boolean => ano >= corte.ano;

/** "2026 (incompleto)": seletores e tabelas, onde duas datas não cabem. */
export const nomeDoAno = (ano: number, corte: Pick<Corte, "ano">): string =>
  `${ano}${anoIncompleto(ano, corte) ? " (incompleto)" : ""}`;

/** Até quando um sistema tem dados de um ano; vazio quando ainda não tem nenhum. */
function alcance(iso: string, ano: number): string {
  if (anoDe(iso) > ano) return "do ano inteiro";
  return anoDe(iso) === ano ? `até ${diaMes(iso)}` : "";
}

function juntarSistemas(corte: Datas, ano: number, bens: string, obras: string): string {
  const sistemas = [
    { rotulo: bens, nome: "bens e serviços", ate: alcance(corte.sigef, ano) },
    { rotulo: obras, nome: "obras", ate: alcance(corte.sicop, ano) },
  ];
  const com = sistemas.filter((s) => s.ate !== "");
  const sem = sistemas.filter((s) => s.ate === "").map((s) => `${s.nome} ainda sem dados de ${ano}`);
  return [com.map((s) => `${s.rotulo} ${s.ate}`).join(" e "), ...sem].filter((p) => p !== "").join("; ");
}

/**
 * Até quando vão os dados de um ano, com a data de cada sistema: "até 27 de dezembro" ou
 * "bens e serviços até 27 de dezembro e obras até 6 de dezembro". É a única função que
 * escreve esse período: as telas não montam a frase por conta própria.
 */
export function periodoDoAno(corte: Datas, ano = corte.ano): string {
  if (duasDatas(corte)) return juntarSistemas(corte, ano, "bens e serviços", "obras");
  return alcance(corte.data, ano) || `ainda sem dados de ${ano}`;
}

/** Liga um texto ao período: "8 contratos até..." ou "8 contratos: bens e serviços até...". */
export const comPeriodo = (texto: string, corte: Datas, ano = corte.ano): string =>
  `${texto}${duasDatas(corte) ? ":" : ""} ${periodoDoAno(corte, ano)}`;

/** O ano só entra no fim quando a frase ainda não diz de que ano fala. */
const comAno = (frase: string, ano: number): string => (frase.endsWith(`de ${ano}`) ? frase : `${frase} de ${ano}`);

/** O mesmo período, com o ano escrito. */
export function periodoPorExtenso(corte: Datas, ano = corte.ano): string {
  if (duasDatas(corte)) return comAno(periodoDoAno(corte, ano), ano);
  return `1º de janeiro a ${diaMes(corte.data)} de ${ano}`;
}

/** Abertura da página de um ano incompleto. */
export function assinadosNoAno(corte: Datas, ano = corte.ano): string {
  const frase = duasDatas(corte)
    ? inicial(comAno(juntarSistemas(corte, ano, "bens e serviços assinados", anoDe(corte.sigef) < ano ? "obras assinadas" : "obras"), ano)).replace(/(assinad[ao]s) do ano/, "$1 no ano")
    : `Assinados de ${periodoPorExtenso(corte, ano)}`;
  return ano > corte.ano ? `${frase}. O ano está incompleto, e a comparação com ${ano - 1} usa o mesmo período.` : `${frase}.`;
}

/** O período de "todos os anos", nas listas. */
export function periodoTotal(corte: Datas): string {
  if (!duasDatas(corte)) return `De 2016 a ${data(corte.data)}`;
  const ultimo = Math.max(anoDe(corte.sigef), anoDe(corte.sicop));
  return `De 2016 a ${ultimo}: bens e serviços até ${data(corte.sigef)} e obras até ${data(corte.sicop)}`;
}

/** Pergunta que leva à explicação do corte; vazia quando os dois sistemas têm a mesma data. */
export function perguntaDoCorte(corte: Pick<Corte, "data" | "sigef" | "sicop">): string {
  return duasDatas(corte) ? "Por que duas datas?" : "";
}

/** Aviso quando apenas um sistema tem dados no ano exibido (virada de ano R50/R51). */
export function avisoSistemaFaltando(corte: Pick<Corte, "ano" | "sigef" | "sicop" | "sistema_sem_ano">, anoExibido?: number): string {
  const ano = anoExibido ?? corte.ano;
  const anoSigef = corte.sigef ? Number(corte.sigef.slice(0, 4)) : 0;
  const anoSicop = corte.sicop ? Number(corte.sicop.slice(0, 4)) : 0;
  if ((corte.sistema_sem_ano === "obras" && ano === corte.ano) || (anoSicop > 0 && anoSicop < ano)) {
    return `Obras (SICOP) ainda não têm dados de ${ano}; os números abaixo incluem apenas bens e serviços (SIGEF).`;
  }
  if ((corte.sistema_sem_ano === "bens_e_servicos" && ano === corte.ano) || (anoSigef > 0 && anoSigef < ano)) {
    return `Bens e serviços (SIGEF) ainda não têm dados de ${ano}; os números abaixo incluem apenas obras (SICOP).`;
  }
  return "";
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

/** Parte do ano que vem de contratos longos de bens e serviços (spec 058). */
export function prazoLongo(h: Pick<Home, "valor_prazo_longo">): string {
  return h.valor_prazo_longo <= 0 ? ""
    : `Desse valor, ${reaisPorExtenso(h.valor_prazo_longo)} ${valorPlural(h.valor_prazo_longo) ? "vêm" : "vem"} de contratos de bens e serviços assinados por mais de um ano, com pagamento previsto ao longo da vigência.`;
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
 * O valor atualizado soma mais de uma vigência? Só quando as datas mostram a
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

const DIA = 86_400_000;

/** "5 anos", "1 ano e 3 meses", "45 dias": o tempo entre duas datas, contando as duas. */
export function duracao(inicio: string, fim: string): string {
  const de = new Date(`${inicio}T00:00:00Z`);
  const ultimo = Date.parse(`${fim}T00:00:00Z`);
  if (Number.isNaN(de.getTime()) || Number.isNaN(ultimo) || ultimo < de.getTime()) return "";
  const medir = (ate: Date): [meses: number, dias: number] => {
    let meses = (ate.getUTCFullYear() - de.getUTCFullYear()) * 12 + ate.getUTCMonth() - de.getUTCMonth();
    if (ate.getUTCDate() < de.getUTCDate()) meses -= 1;
    const inteiro = new Date(de);
    inteiro.setUTCMonth(inteiro.getUTCMonth() + meses);
    return [meses, Math.round((ate.getTime() - inteiro.getTime()) / DIA)];
  };
  // De 06/05 a 06/05 do ano seguinte é um ano, e não um ano e um dia.
  const exato = medir(new Date(ultimo));
  const [meses, sobra] = exato[0] > 0 && exato[1] === 0 ? exato : medir(new Date(ultimo + DIA));
  if (meses === 0) return contar(sobra, "dia", "dias");
  const partes = [
    meses >= 12 && contar(Math.floor(meses / 12), "ano", "anos"),
    meses % 12 > 0 && contar(meses % 12, "mês", "meses"),
    sobra > 0 && contar(sobra, "dia", "dias"),
  ].filter((p) => p !== false);
  return new Intl.ListFormat("pt-BR").format(partes);
}

/** "5 anos, de 01/02/2026 a 31/01/2031"; vazio quando o prazo não foi confirmado. */
export function vigencia(d: Pick<Ficha, "inicio" | "fim_na_assinatura" | "origem_valor_cadeia" | "inicio_periodo_novo" | "fim_periodo_novo">): string {
  const ini = d.origem_valor_cadeia === "renovacao_periodo_novo" && d.inicio_periodo_novo ? d.inicio_periodo_novo : d.inicio;
  const fim = d.origem_valor_cadeia === "renovacao_periodo_novo" && d.fim_periodo_novo ? d.fim_periodo_novo : d.fim_na_assinatura;
  const tempo = ini && fim ? duracao(ini, fim) : "";
  return tempo === "" ? "" : `${tempo}, de ${data(ini)} a ${data(fim)}`;
}

/** Rótulo do card principal de valor na página do contrato (spec 065). */
export function rotuloValorPrincipal(d: Pick<Ficha, "leitura" | "recadastrado" | "origem_valor_cadeia">): string {
  if (d.origem_valor_cadeia === "renovacao_periodo_novo") return "Valor do período novo";
  if (d.recadastrado || d.origem_valor_cadeia === "primeiro_cadastro") return "Valor na assinatura";
  if (d.leitura?.tipo === "original_alterado" || d.leitura?.tipo === "final") return "Valor original publicado";
  return "Valor na assinatura";
}

/** Verdadeiro quando o aviso de recadastro absorve a nota de original alterado da ficha (spec 065). */
export function recadastroAbsorveLeitura(d: Pick<Ficha, "recadastrado" | "origem_unidade" | "leitura" | "conta_da_assinatura">): boolean {
  return Boolean(
    d.recadastrado && d.origem_unidade && d.leitura && !d.conta_da_assinatura
    && (d.leitura.tipo === "original_alterado" || d.leitura.tipo === "assinatura"),
  );
}

export const CONTA_DO_SITE = "É uma conta do site, não um dado oficial nem o gasto de um ano.";

/** Contratos que entram inteiros no equivalente a 12 meses. */
export function semPrazo(b: Pick<BensServicos, "prazo_nao_confirmado">): string {
  const n = b.prazo_nao_confirmado;
  return n === 0 ? "" : `${contar(n, "contrato está", "contratos estão")} com prazo não confirmado e ${n === 1 ? "entra" : "entram"} com o valor inteiro.`;
}

/** O original publicado só aparece nesta frase, para não ser lido como o valor do contrato. */
export function publicadoComAlteracoes(d: Pick<Ficha, "leitura" | "valor_original">): string {
  if (d.leitura?.tipo !== "assinatura" || d.valor_original === null) return "";
  return `O Portal da Transparência publica ${reaisExatos(d.valor_original)} como valor original, mas esse número já inclui alterações feitas depois da assinatura.`;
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
