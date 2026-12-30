import { h, link, type Filho } from "../dom.ts";
import { comSinal, contar, data, raizCNPJ, reais } from "../formato.ts";
import { duasDatas } from "../frases.ts";
import type { Contrato, Corte, FornecedorValor } from "../tipos.ts";
import { montarBusca, type Estado } from "../url.ts";
import { lista, type Coluna } from "./tabela.ts";

export const DEPOIS_DO_CORTE_CURTO = "ainda fora da soma";

export const temDepoisDoCorte = (itens: readonly Pick<Contrato, "fora_das_somas">[]): boolean =>
  itens.some((c) => c.fora_das_somas?.codigo === "depois_do_corte");

export const textoDepoisDoCorte = (corte: Pick<Corte, "data" | "sigef" | "sicop">): string =>
  "Contratos assinados depois da data dos dados do seu sistema ainda não entram na soma. Os dados vão até " +
  (duasDatas(corte) ? `${data(corte.sigef)} em bens e serviços e até ${data(corte.sicop)} em obras.` : `${data(corte.data)}.`);

export const TIPOS: Record<Contrato["tipo"], string> = {
  contrato: "Contrato",
  autorizacao: "Autorização de fornecimento",
  obra: "Obra",
  ata: "Ata de registro de preço",
};

/** Nome de cada regra que tira um registro da soma, no filtro da aba e na Metodologia. */
export const MOTIVOS: Record<string, string> = {
  em_edicao: "Ainda em edição na fonte",
  sem_execucao: "Encerrados sem execução",
  em_dobro: "Mesmo contrato registrado duas vezes",
  mudou_unidade: "Continuaram em outra unidade",
  outro_numero: "Continuaram em outro número",
  repetido: "Repetidos entre SIGEF e SICOP",
  em_conferencia: "Valores em conferência",
  teste: "Cadastros de teste",
  inativo: "Registros inativos",
};

/** Faixas do valor que conta, com as chaves da API, da menor para a maior. */
export const FAIXAS: Record<string, string> = {
  "ate-100-mil": "Até R$\u00a0100\u00a0mil",
  "de-100-mil-a-1-milhao": "De R$\u00a0100\u00a0mil a R$\u00a01\u00a0milhão",
  "de-1-a-10-milhoes": "De R$\u00a01\u00a0milhão a R$\u00a010\u00a0milhões",
  "a-partir-de-10-milhoes": "R$\u00a010\u00a0milhões ou mais",
};

/** Endereço da aba "Fora da soma", já com os filtros. */
export const foraDaSoma = (filtros: Estado = {}): string => `/contratos${montarBusca({ aba: "fora-da-soma", ...filtros })}`;

export const dinheiro = (v: number | null): string => (v === null ? "Não informado" : reais(v));

/** Por que o registro fica fora das somas, em uma frase, com o outro registro. */
export function motivo(c: Contrato): Filho {
  const f = c.fora_das_somas;
  if (f === undefined || f.codigo === "ata") return null;
  const frase: Filho[] = f.href && f.numero ? [f.texto.replace(f.numero, ""), link(f.href, f.numero)] : [f.texto];
  if (f.codigo === "em_conferencia") {
    if (f.detalhe) frase.push(`: ${f.detalhe.charAt(0).toLowerCase()}${f.detalhe.slice(1).replace(/\.$/, "")}.`);
    frase.push(" ", h("a", { href: c.link_oficial }, "Ver na fonte"));
  }
  return h("span", { class: "fora" }, ...frase);
}

/** O valor que entrou na soma, quando não é o da assinatura. */
export const naSoma = (c: Contrato): number | null =>
  c.fora_das_somas === undefined && c.valor_na_soma !== c.valor_na_assinatura ? c.valor_na_soma : null;

export function nomeFornecedor(nome: string, raiz: string | undefined): Filho {
  return raiz ? link(`/fornecedores/${raiz}`, nome) : nome;
}

export type Visao = "todos" | "aumentos" | "reducoes" | "terminam-em-breve" | "atas" | "fora-da-soma";

const TITULO_DO_VALOR: Partial<Record<Visao, string>> = { atas: "Limite da ata", "fora-da-soma": "Valor publicado" };

export function tabelaContratos(
  legenda: string,
  itens: readonly Contrato[],
  visao: Visao,
  mostrar: { orgao?: boolean; fornecedor?: boolean; corte?: Pick<Corte, "data" | "sigef" | "sicop"> } = {},
): HTMLElement {
  const comOrgao = mostrar.orgao ?? true;
  const comFornecedor = mostrar.fornecedor ?? true;
  const mudou = visao === "aumentos" || visao === "reducoes";
  const terminam = visao === "terminam-em-breve";
  const colunas: (Coluna<Contrato> | false)[] = [
    {
      titulo: "Contrato",
      papel: "principal",
      celula: (c) => [
        link(c.href, c.objeto || c.numero),
        h("span", { class: "sub" }, comOrgao ? `${c.numero}, ` : c.numero, comOrgao && link(`/orgaos/${c.orgao_slug}`, c.orgao)),
        h("span", { class: "sub so-estreito" }, [
          comFornecedor ? c.fornecedor : "",
          terminam ? (c.fim_efetivo ? `fim ${data(c.fim_efetivo)}` : "") : data(c.assinatura),
        ].filter(Boolean).join(", ")),
        mudou && c.prorrogado && h("span", { class: "sub" }, "Contrato prorrogado"),
        c.fora_das_somas?.codigo === "depois_do_corte" ? h("span", { class: "sub" }, DEPOIS_DO_CORTE_CURTO) : motivo(c),
      ],
    },
    comFornecedor && { titulo: "Fornecedor", celula: (c) => nomeFornecedor(c.fornecedor, c.raiz_cnpj) },
    terminam
      ? { titulo: "Data de fim", celula: (c) => (c.fim_efetivo ? data(c.fim_efetivo) : "—") }
      : { titulo: "Assinatura", celula: (c) => data(c.assinatura) },
    mudou && { titulo: "Na assinatura", papel: "valor-apoio", celula: (c) => dinheiro(c.valor_na_assinatura) },
    mudou && { titulo: "Valor atualizado", papel: "valor-apoio", celula: (c) => dinheiro(c.valor_atual) },
    terminam && { titulo: "Valor na assinatura", papel: "valor-apoio", celula: (c) => dinheiro(c.valor_na_assinatura) },
    terminam
      ? {
        titulo: "Pago",
        papel: "valor",
        celula: (c) => [
          c.valor_pago != null ? reais(c.valor_pago) : "—",
          h("span", { class: "sub so-estreito" }, `assinatura ${dinheiro(c.valor_na_assinatura)}`),
        ],
      }
      : {
        titulo: mudou ? "Diferença" : TITULO_DO_VALOR[visao] ?? "Valor na assinatura",
        papel: "valor",
        celula: (c) => mudou
          ? [h("strong", {}, c.diferenca === null ? "" : comSinal(c.diferenca)),
            h("span", { class: "sub so-estreito" }, `de ${dinheiro(c.valor_na_assinatura)}`),
            h("span", { class: "sub so-estreito" }, `para ${dinheiro(c.valor_atual)}`)]
          : [dinheiro(c.tipo === "ata" ? c.limite_ata : visao === "fora-da-soma" ? c.valor_original : c.valor_na_assinatura),
            naSoma(c) !== null && h("span", { class: "sub" }, `na soma, ${reais(naSoma(c) ?? 0)}`)],
      },
  ];
  const tabela = lista(legenda, colunas.filter((c) => c !== false), itens);
  if (mostrar.corte && temDepoisDoCorte(itens)) {
    return h("div", {}, h("p", { class: "observacao" }, textoDepoisDoCorte(mostrar.corte)), tabela);
  }
  return tabela;
}

export function tabelaFornecedores(legenda: string, itens: readonly FornecedorValor[]): HTMLElement {
  return lista(legenda, [
    {
      titulo: "Empresa",
      papel: "principal",
      celula: (f) => [nomeFornecedor(f.nome, f.raiz_cnpj), h("span", { class: "sub so-estreito" }, contar(f.contratos, "contrato", "contratos"))],
    },
    { titulo: "CNPJ (raiz)", celula: (f) => (f.raiz_cnpj ? raizCNPJ(f.raiz_cnpj) : "") },
    { titulo: "Contratos", papel: "valor-apoio", celula: (f) => String(f.contratos) },
    { titulo: "Valor na assinatura", papel: "valor", celula: (f) => reais(f.valor) },
  ], itens);
}
