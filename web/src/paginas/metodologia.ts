import { pedir } from "../api.ts";
import { achar, h, link, type Filho } from "../dom.ts";
import { data, numero, reais } from "../formato.ts";
import { falha, limpar } from "../partes/estados.ts";
import { lista, quadro } from "../partes/tabela.ts";
import type { Metodologia } from "../tipos.ts";

const REGRAS: Record<string, string> = {
  ata: "Atas de registro de preço",
  inativo: "Registros inativos",
  repetido: "Repetidos entre SIGEF e SICOP",
  recadastro: "Recadastros do mesmo contrato",
  em_conferencia: "Valores em conferência",
};

const VALORES: Record<string, string> = {
  conferido: "Lidos um a um, na tabela abaixo",
  cem_vezes: "Valor original e valor atual diferem mais de 100 vezes",
  negativo: "Valor negativo",
  zerado: "Valor original acima de R$ 100 milhões com valor atual zerado",
  muito_alto: "Valor atual acima de R$ 500 milhões que não combina com o original",
  outra: "Atas com limite fora das mesmas regras",
};

const DESTAQUES = {
  maior_contrato: "Maior contrato do ano",
  maior_fornecedor: "Maior fornecedor do ano",
  maior_aumento: "Maior aumento desde 2016",
} as const;

export function iniciar(): void {
  const estado = achar("estado");
  const abrir = async (): Promise<void> => {
    try {
      const m = await pedir<Metodologia>("/api/v1/metodologia/resumo");
      limpar(estado);
      achar("datas").textContent = `Carga do SIGEF: ${data(m.corte.sigef)}. Carga do SICOP: ${data(m.corte.sicop)}. A data de corte das somas é a menor das duas: ${data(m.corte.data)}.`;
      achar("textos-omitidos").textContent = numero(m.textos_omitidos);
      const linhas: Filho[][] = [
        ...m.regras.map((r) => [REGRAS[r.codigo] ?? r.codigo, numero(r.registros)]),
        ["Assinados depois da data de corte", numero(m.depois_do_corte)],
        [h("strong", {}, "Entram nas somas"), h("strong", {}, numero(m.na_soma))],
        ["Total de registros desde 2016", numero(m.registros)],
      ];
      achar("tabela-regras").replaceChildren(quadro("Registros por regra, na carga atual", ["Situação", "Registros"], linhas));
      achar("tabela-valores").replaceChildren(quadro("Todos os registros com valor em conferência", ["Motivo", "Registros"],
        m.regras_de_valor.map((r) => [VALORES[r.codigo] ?? r.codigo, numero(r.registros)])));
      achar("tabela-conferidos").replaceChildren(lista("Motivo, fonte e data de cada conferência", [
        { titulo: "Contrato", papel: "principal", celula: (c) => [link(c.href, c.numero), h("span", { class: "sub" }, c.orgao), h("span", { class: "sub so-estreito" }, `${c.motivo}. ${c.fonte}, em ${data(c.data)}.`)] },
        { titulo: "Motivo", celula: (c) => c.motivo },
        { titulo: "Fonte", celula: (c) => h("a", { href: c.link_oficial }, c.fonte) },
        { titulo: "Conferido em", celula: (c) => data(c.data) },
      ], m.em_conferencia));
      achar("tabela-destaques").replaceChildren(lista("Destaques conferidos", [
        { titulo: "Destaque", papel: "principal", celula: (d) => [link(d.href, d.nome), h("span", { class: "sub" }, `${DESTAQUES[d.tipo]}: ${reais(d.valor)}`), d.texto !== "" && h("span", { class: "sub" }, d.texto), h("span", { class: "sub so-estreito" }, `${d.fonte}, em ${data(d.conferido_em)}`)] },
        { titulo: "Fonte da conferência", celula: (d) => (d.url_fonte ? h("a", { href: d.url_fonte }, d.fonte) : d.fonte) },
        { titulo: "Conferido em", celula: (d) => data(d.conferido_em) },
      ], m.destaques));
      // O conteúdo chegou depois do salto para a âncora: volta para o lugar certo.
      if (window.location.hash.length > 1) document.getElementById(window.location.hash.slice(1))?.scrollIntoView();
    } catch (e) {
      falha(estado, e, () => void abrir());
    }
  };
  void abrir();
}
