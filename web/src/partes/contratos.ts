import { h, link, type Filho } from "../dom.ts";
import { comSinal, contar, data, raizCNPJ, reais } from "../formato.ts";
import type { Contrato, FornecedorValor } from "../tipos.ts";
import { montarBusca, type Estado } from "../url.ts";
import { lista, type Coluna } from "./tabela.ts";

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
  repetido: "Repetidos entre SIGEF e SICOP",
  em_conferencia: "Valores em conferência",
  teste: "Cadastros de teste",
  inativo: "Registros inativos",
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

/** O valor que entrou na soma, quando não é o original publicado. */
export const naSoma = (c: Contrato): number | null =>
  c.fora_das_somas === undefined && c.valor_na_soma !== c.valor_original ? c.valor_na_soma : null;

/** O original publicado, salvo quando a ficha oficial mostrou outro valor na assinatura. */
export const naAssinatura = (c: Pick<Contrato, "origem_valor" | "valor_na_soma" | "valor_original">): number | null =>
  c.origem_valor === "assinatura" ? c.valor_na_soma : c.valor_original;

export function nomeFornecedor(nome: string, raiz: string | undefined): Filho {
  return raiz ? link(`/fornecedores/${raiz}`, nome) : nome;
}

export type Visao = "todos" | "aumentos" | "reducoes" | "atas" | "fora-da-soma";

const TITULO_DO_VALOR: Partial<Record<Visao, string>> = { atas: "Limite da ata", "fora-da-soma": "Valor publicado" };

export function tabelaContratos(legenda: string, itens: readonly Contrato[], visao: Visao, mostrar: { orgao?: boolean; fornecedor?: boolean } = {}): HTMLElement {
  const comOrgao = mostrar.orgao ?? true;
  const comFornecedor = mostrar.fornecedor ?? true;
  const mudou = visao === "aumentos" || visao === "reducoes";
  const colunas: (Coluna<Contrato> | false)[] = [
    {
      titulo: "Contrato",
      papel: "principal",
      celula: (c) => [
        link(c.href, c.objeto || c.numero),
        h("span", { class: "sub" }, comOrgao ? `${c.numero}, ` : c.numero, comOrgao && link(`/orgaos/${c.orgao_slug}`, c.orgao)),
        h("span", { class: "sub so-estreito" }, [comFornecedor ? c.fornecedor : "", data(c.assinatura)].filter(Boolean).join(", ")),
        motivo(c),
      ],
    },
    comFornecedor && { titulo: "Fornecedor", celula: (c) => nomeFornecedor(c.fornecedor, c.raiz_cnpj) },
    { titulo: "Assinatura", celula: (c) => data(c.assinatura) },
    mudou && { titulo: "Na assinatura", papel: "valor-apoio", celula: (c) => dinheiro(naAssinatura(c)) },
    mudou && { titulo: "Valor atual", papel: "valor-apoio", celula: (c) => dinheiro(c.valor_atual) },
    {
      titulo: mudou ? "Diferença" : TITULO_DO_VALOR[visao] ?? "Valor na assinatura",
      papel: "valor",
      celula: (c) => mudou
        ? [h("strong", {}, c.diferenca === null ? "" : comSinal(c.diferenca)),
          h("span", { class: "sub so-estreito" }, `de ${dinheiro(naAssinatura(c))}`),
          h("span", { class: "sub so-estreito" }, `para ${dinheiro(c.valor_atual)}`)]
        : [dinheiro(c.tipo === "ata" ? c.limite_ata : c.valor_original),
          naSoma(c) !== null && h("span", { class: "sub" }, `na soma, ${reais(naSoma(c) ?? 0)}`)],
    },
  ];
  return lista(legenda, colunas.filter((c) => c !== false), itens);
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
