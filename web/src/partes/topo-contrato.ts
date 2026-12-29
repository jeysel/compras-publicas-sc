// Topo da página do contrato: fornecedor, órgão e objeto em até duas linhas (spec 061).
import { h, link, type Filho } from "../dom.ts";
import type { Ficha } from "../tipos.ts";

export const LIMITE_OBJETO = 140;

export interface ObjetoCortado {
  resumo: string;
  completo: string;
  cortado: boolean;
}

/** Corta o objeto no fim de uma palavra quando passa do limite, com "…". */
export function cortarObjeto(texto: string, limite = LIMITE_OBJETO): ObjetoCortado {
  const completo = texto.trim();
  if (completo === "" || completo.length <= limite) {
    return { resumo: completo, completo, cortado: false };
  }
  let corte = completo.slice(0, limite);
  const espaco = corte.lastIndexOf(" ");
  if (espaco > 0) corte = corte.slice(0, espaco);
  const resumo = `${corte.replace(/[ ,.;:\-–]+$/, "")}…`;
  return { resumo, completo, cortado: true };
}

export interface DadosTopoContrato {
  fornecedor: string;
  fornecedorHref?: string;
  orgao: string;
  orgaoHref: string;
  objeto: ObjetoCortado;
}

type EntradaTopo = Pick<
  Ficha,
  "tipo" | "fornecedor" | "raiz_cnpj" | "pessoa_fisica" | "orgao" | "orgao_slug" | "objeto" | "objeto_completo" | "texto_omitido"
>;

/** Monta os dados do topo do contrato preservando a proteção de pessoa física e texto omitido. */
export function dadosTopoContrato(d: EntradaTopo): DadosTopoContrato {
  const pessoa = d.pessoa_fisica || !d.raiz_cnpj;
  const fornecedor = d.pessoa_fisica ? "Pessoa física" : d.fornecedor;
  const fornecedorHref = pessoa ? undefined : `/fornecedores/${d.raiz_cnpj}`;
  return {
    fornecedor,
    fornecedorHref,
    orgao: d.orgao,
    orgaoHref: `/orgaos/${d.orgao_slug}`,
    objeto: cortarObjeto(d.objeto_completo || d.objeto),
  };
}

/** Fornecedor, órgão e objeto para o topo da página do contrato. */
export function topoContrato(d: EntradaTopo): Filho[] {
  const dados = dadosTopoContrato(d);
  const partes: Filho[] = [
    h("p", { class: "contrato-fornecedor" }, dados.fornecedorHref ? link(dados.fornecedorHref, dados.fornecedor) : dados.fornecedor),
    h("p", { class: "contrato-orgao" }, "Contratado por: ", link(dados.orgaoHref, dados.orgao)),
  ];
  if (dados.objeto.completo !== "") {
    const texto = h("span", {}, dados.objeto.resumo);
    const paragrafo = h("p", { class: "contrato-objeto" }, texto);
    if (dados.objeto.cortado) {
      let expandido = false;
      const botao = h("button", {
        type: "button",
        class: "botao-texto",
        "aria-expanded": "false",
        click: () => {
          expandido = !expandido;
          texto.textContent = expandido ? dados.objeto.completo : dados.objeto.resumo;
          botao.textContent = expandido ? "Mostrar menos" : "Ver o objeto completo";
          botao.setAttribute("aria-expanded", String(expandido));
          botao.focus();
        },
      }, "Ver o objeto completo");
      paragrafo.append(" ", botao);
    }
    partes.push(paragrafo);
  }
  return partes;
}
